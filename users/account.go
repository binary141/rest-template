package users

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/binary141/rest-template/db"
	"github.com/binary141/rest-template/httperror"
	"github.com/binary141/rest-template/middleware"
	"github.com/binary141/rest-template/ratelimit"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// minPasswordLength is the shortest password a user may set.
const minPasswordLength = 8

// changePasswordLimiter caps password change attempts per user, so a stolen
// session cannot be used to guess the current password without limit.
var changePasswordLimiter = ratelimit.New(attemptLimit, attemptWindow)

// GET /me
func Me(c *gin.Context) {
	userID, ok := middleware.CallerID(c)
	if !ok {
		httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
		return
	}

	user, err := db.GetUserByID(c.Request.Context(), userID)
	if errors.Is(err, db.ErrNotFound) {
		// The account was deleted after the session was created.
		httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}

	roles, err := db.GetUserRoles(c.Request.Context(), userID)
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}

	c.JSON(http.StatusOK, gin.H{"user": user, "roles": roles})
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required"`
}

// POST /me/password
// Ends every other session for the user. The current session stays signed in.
func ChangePassword(c *gin.Context) {
	userID, ok := middleware.CallerID(c)
	if !ok {
		httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
		return
	}

	if allowed, retryAfter := changePasswordLimiter.Allow(strconv.FormatInt(userID, 10)); !allowed {
		c.Header("Retry-After", strconv.Itoa(ratelimit.RetryAfterSeconds(retryAfter)))
		httperror.HandleError(c, "too many password change attempts, try again later", http.StatusTooManyRequests)
		return
	}

	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.HandleError(c, "unable to parse request", http.StatusBadRequest)
		return
	}
	if len(req.NewPassword) < minPasswordLength {
		httperror.HandleError(c, fmt.Sprintf("new password must be at least %d characters", minPasswordLength), http.StatusBadRequest)
		return
	}
	if len(req.NewPassword) > maxPasswordBytes {
		httperror.HandleError(c, fmt.Sprintf("new password must be at most %d bytes", maxPasswordBytes), http.StatusBadRequest)
		return
	}

	user, err := db.GetUserByID(c.Request.Context(), userID)
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	// 403, not 401: the UI treats 401 as an expired session and signs the user out.
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.CurrentPassword)); err != nil {
		httperror.HandleError(c, "current password is incorrect", http.StatusForbidden)
		return
	}

	if err := db.UpdatePassword(c.Request.Context(), userID, req.NewPassword); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}

	token, ok := middleware.SessionToken(c)
	if !ok {
		httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
		return
	}
	if err := db.DeleteOtherSessions(c.Request.Context(), userID, token); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}

	c.Status(http.StatusNoContent)
}

// POST /logout/all
// Ends every session for the user, including the current one.
func LogoutAll(c *gin.Context) {
	userID, ok := middleware.CallerID(c)
	if !ok {
		httperror.HandleError(c, "unauthorized", http.StatusUnauthorized)
		return
	}

	if err := db.DeleteUserSessions(c.Request.Context(), userID); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "OK"})
}
