package roles

import (
	"errors"
	"net/http"
	"strings"

	"github.com/binary141/rest-template/db"
	"github.com/binary141/rest-template/httperror"
	"github.com/gin-gonic/gin"
)

// rolePath binds the {roleId} path parameter.
type rolePath struct {
	RoleID int64 `uri:"roleId" binding:"gt=0"`
}

// userPath binds the {userId} path parameter.
type userPath struct {
	UserID int64 `uri:"userId" binding:"gt=0"`
}

// roleRequest is the body for creating or updating a role.
type roleRequest struct {
	Name        string `json:"name" binding:"max=255"`
	Description string `json:"description"`
}

// validateRoleName rejects names that are empty or whitespace only. The validator has no
// rule for this, so it is checked by hand.
func validateRoleName(name string) bool {
	return strings.TrimSpace(name) != ""
}

// GET /roles
func GetRoles(c *gin.Context) {
	roles, err := db.GetRoles(c.Request.Context())
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, roles)
}

// POST /roles
func CreateRole(c *gin.Context) {
	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.HandleError(c, "unable to parse request", http.StatusBadRequest)
		return
	}
	if !validateRoleName(req.Name) {
		httperror.HandleError(c, "name is required", http.StatusBadRequest)
		return
	}

	role, err := db.CreateRole(c.Request.Context(), req.Name, req.Description)
	if errors.Is(err, db.ErrConflict) {
		httperror.HandleError(c, "role name is already in use", http.StatusConflict)
		return
	}
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusCreated, role)
}

// PATCH /roles/:roleId
func UpdateRole(c *gin.Context) {
	var path rolePath
	if err := c.ShouldBindUri(&path); err != nil {
		httperror.HandleError(c, "invalid role id", http.StatusBadRequest)
		return
	}

	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.HandleError(c, "unable to parse request", http.StatusBadRequest)
		return
	}
	if !validateRoleName(req.Name) {
		httperror.HandleError(c, "name is required", http.StatusBadRequest)
		return
	}

	role, err := db.UpdateRole(c.Request.Context(), path.RoleID, req.Name, req.Description)
	if errors.Is(err, db.ErrNotFound) {
		httperror.HandleError(c, "role not found", http.StatusNotFound)
		return
	}
	if errors.Is(err, db.ErrConflict) {
		httperror.HandleError(c, "role name is already in use", http.StatusConflict)
		return
	}
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, role)
}

// DELETE /roles/:roleId
func DeleteRole(c *gin.Context) {
	var path rolePath
	if err := c.ShouldBindUri(&path); err != nil {
		httperror.HandleError(c, "invalid role id", http.StatusBadRequest)
		return
	}

	err := db.DeleteRole(c.Request.Context(), path.RoleID)
	if errors.Is(err, db.ErrNotFound) {
		httperror.HandleError(c, "role not found", http.StatusNotFound)
		return
	}
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusNoContent)
}

// GET /users/:userId/roles
func GetUserRoles(c *gin.Context) {
	var path userPath
	if err := c.ShouldBindUri(&path); err != nil {
		httperror.HandleError(c, "invalid user id", http.StatusBadRequest)
		return
	}

	userRoles, err := db.GetUserRoles(c.Request.Context(), path.UserID)
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, userRoles)
}

type assignRoleRequest struct {
	RoleID int64 `json:"roleId" binding:"gt=0"`
}

// POST /users/:userId/roles
func AssignRole(c *gin.Context) {
	var path userPath
	if err := c.ShouldBindUri(&path); err != nil {
		httperror.HandleError(c, "invalid user id", http.StatusBadRequest)
		return
	}

	var req assignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.HandleError(c, "unable to parse request", http.StatusBadRequest)
		return
	}

	err := db.AssignRole(c.Request.Context(), path.UserID, req.RoleID)
	// The request is well formed, but the user or role it names does not exist.
	if errors.Is(err, db.ErrInvalidReference) {
		httperror.HandleError(c, "user or role does not exist", http.StatusUnprocessableEntity)
		return
	}
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /users/:userId/roles/:roleId
// Removing a role the user does not have still returns 204, so the call is safe to repeat.
func RemoveRole(c *gin.Context) {
	var user userPath
	if err := c.ShouldBindUri(&user); err != nil {
		httperror.HandleError(c, "invalid user id", http.StatusBadRequest)
		return
	}
	var role rolePath
	if err := c.ShouldBindUri(&role); err != nil {
		httperror.HandleError(c, "invalid role id", http.StatusBadRequest)
		return
	}

	if err := db.RemoveRole(c.Request.Context(), user.UserID, role.RoleID); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusNoContent)
}
