package users

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/binary141/rest-template/db"
	"github.com/binary141/rest-template/httperror"
	"github.com/binary141/rest-template/logger"
	"github.com/binary141/rest-template/middleware"
	"github.com/binary141/rest-template/ratelimit"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

const (
	// attemptLimit and attemptWindow apply to login and to password changes, per key.
	attemptLimit  = 10
	attemptWindow = 5 * time.Minute

	// maxPasswordBytes is bcrypt's input limit. bcrypt.GenerateFromPassword rejects longer
	// input, so such passwords get a 400 up front. The limit counts bytes, not characters.
	maxPasswordBytes = 72
)

// loginLimiter limits login attempts per client IP. A successful login clears that IP's bucket.
var loginLimiter = ratelimit.New(attemptLimit, attemptWindow)

// dummyHash is compared against when no account matches the email. Each unknown email
// then costs the same bcrypt work as a wrong password, so timing does not reveal which
// emails exist.
var dummyHash = newDummyHash()

func newDummyHash() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte("unused"), bcrypt.DefaultCost)
	if err != nil {
		logger.Errorf("generate dummy password hash: %v", err)
	}
	return h
}

// userPath binds the {userId} path parameter.
type userPath struct {
	UserID int64 `uri:"userId" binding:"gt=0"`
}

type loginRequest struct {
	Email    string `json:"email" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// Login checks an email and password and starts a session.
func Login(c *gin.Context) {
	ip := c.ClientIP()
	if ok, retryAfter := loginLimiter.Allow(ip); !ok {
		c.Header("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(retryAfter)))
		httperror.HandleError(c, "too many login attempts, try again later", http.StatusTooManyRequests)
		return
	}

	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.HandleError(c, "unable to parse request", http.StatusBadRequest)
		return
	}

	user, err := db.GetUserByEmail(c.Request.Context(), req.Email)
	if err != nil && !errors.Is(err, db.ErrNotFound) {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}

	hash := dummyHash
	if err == nil {
		hash = []byte(user.Password)
	}
	passwordErr := bcrypt.CompareHashAndPassword(hash, []byte(req.Password))
	if err != nil || passwordErr != nil {
		httperror.HandleError(c, "invalid credentials", http.StatusUnauthorized)
		return
	}

	// Checked after the password, so only someone who knows the password learns the account is disabled.
	if !user.CanLogin {
		httperror.HandleError(c, "account is disabled", http.StatusUnauthorized)
		return
	}

	session, err := db.CreateSession(c.Request.Context(), user.Id)
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}

	loginLimiter.Reset(ip)
	c.JSON(http.StatusOK, gin.H{"token": session.SessionID, "user": user})
}

// Logout ends the current session.
func Logout(c *gin.Context) {
	token, ok := middleware.SessionToken(c)
	if !ok {
		httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := db.DeleteSession(c.Request.Context(), token); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "OK"})
}

type createUserRequest struct {
	Email       string `json:"email" binding:"required,email,max=255"`
	DisplayName string `json:"displayName" binding:"max=255"`
	Password    string `json:"password" binding:"required"`
}

// CreateUser creates an account. Only admins reach it, because the route requires the admin role.
func CreateUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.HandleError(c, "unable to parse request", http.StatusBadRequest)
		return
	}
	if len(req.Password) > maxPasswordBytes {
		httperror.HandleError(c, "password must be at most 72 bytes", http.StatusBadRequest)
		return
	}

	err := db.CreateUser(c.Request.Context(), req.Email, req.DisplayName, req.Password)
	if errors.Is(err, db.ErrConflict) {
		httperror.HandleError(c, "email is already in use", http.StatusConflict)
		return
	}
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusCreated)
}

type updateUserRequest struct {
	Email       string `json:"email" binding:"required,email,max=255"`
	DisplayName string `json:"displayName" binding:"max=255"`
}

// UpdateUser changes a user's email and display name. The route checks that the caller is that user or an admin.
func UpdateUser(c *gin.Context) {
	var path userPath
	if err := c.ShouldBindUri(&path); err != nil {
		httperror.HandleError(c, "invalid user id", http.StatusBadRequest)
		return
	}

	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.HandleError(c, "unable to parse request", http.StatusBadRequest)
		return
	}

	err := db.UpdateUser(c.Request.Context(), path.UserID, req.Email, req.DisplayName)
	if errors.Is(err, db.ErrNotFound) {
		httperror.HandleError(c, "user not found", http.StatusNotFound)
		return
	}
	if errors.Is(err, db.ErrConflict) {
		httperror.HandleError(c, "email is already in use", http.StatusConflict)
		return
	}
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusNoContent)
}
