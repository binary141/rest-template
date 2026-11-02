package users

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/binary141/rest-template/db"
	"github.com/binary141/rest-template/httperror"
	"github.com/binary141/rest-template/ratelimit"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// loginLimiter allows each client IP 10 login attempts per 5 minutes.
// A successful login clears that IP's bucket.
var loginLimiter = ratelimit.New(10, 5*time.Minute)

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
	if req.Email == "" || req.Password == "" {
		httperror.HandleError(c, "email and password are required", http.StatusBadRequest)
		return
	}

	user, err := db.GetUserByEmail(req.Email)
	if err != nil {
		httperror.HandleError(c, "invalid credentials", http.StatusUnauthorized)
		return
	}
	if !user.CanLogin {
		httperror.HandleError(c, "account is disabled", http.StatusUnauthorized)
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		httperror.HandleError(c, "invalid credentials", http.StatusUnauthorized)
		return
	}

	session, err := db.CreateSession(user.Id)
	if err != nil {
		httperror.HandleError(c, "could not create session", http.StatusInternalServerError)
		return
	}

	loginLimiter.Reset(ip)
	c.JSON(http.StatusOK, gin.H{"token": session.SessionID, "user": user})
}

func Logout(c *gin.Context) {
	token, _ := c.Get("sessionToken")
	if err := db.DeleteSession(token.(string)); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "OK"})
}

type createUserRequest struct {
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
}

func CreateUser(c *gin.Context) {
	var req createUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.HandleError(c, "unable to parse request", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Email) == "" || req.Password == "" {
		httperror.HandleError(c, "email and password are required", http.StatusBadRequest)
		return
	}

	if err := db.CreateUser(req.Email, req.DisplayName, req.Password); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusCreated)
}

type updateUserRequest struct {
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
}

func UpdateUser(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil {
		httperror.HandleError(c, "invalid user id", http.StatusBadRequest)
		return
	}
	// Ownership is enforced by the route (middleware.RequireSelfOr), not here.

	var req updateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.HandleError(c, "unable to parse request", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Email) == "" {
		httperror.HandleError(c, "email is required", http.StatusBadRequest)
		return
	}

	if err := db.UpdateUser(id, req.Email, req.DisplayName); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusNoContent)
}
