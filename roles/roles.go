package roles

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/binary141/rest-template/db"
	"github.com/binary141/rest-template/httperror"
	"github.com/gin-gonic/gin"
)

// GET /roles
func GetRoles(c *gin.Context) {
	roles, err := db.GetRoles()
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, roles)
}

type roleRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// POST /roles
func CreateRole(c *gin.Context) {
	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.HandleError(c, "unable to parse request", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httperror.HandleError(c, "name is required", http.StatusBadRequest)
		return
	}

	role, err := db.CreateRole(req.Name, req.Description)
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusCreated, role)
}

// PATCH /roles/:roleId
func UpdateRole(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("roleId"), 10, 64)
	if err != nil {
		httperror.HandleError(c, "invalid role id", http.StatusBadRequest)
		return
	}

	var req roleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.HandleError(c, "unable to parse request", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httperror.HandleError(c, "name is required", http.StatusBadRequest)
		return
	}

	role, err := db.UpdateRole(id, req.Name, req.Description)
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, role)
}

// DELETE /roles/:roleId
func DeleteRole(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("roleId"), 10, 64)
	if err != nil {
		httperror.HandleError(c, "invalid role id", http.StatusBadRequest)
		return
	}

	if err := db.DeleteRole(id); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusNoContent)
}

// GET /users/:userId/roles
func GetUserRoles(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil {
		httperror.HandleError(c, "invalid user id", http.StatusBadRequest)
		return
	}

	userRoles, err := db.GetUserRoles(userID)
	if err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.JSON(http.StatusOK, userRoles)
}

type assignRoleRequest struct {
	RoleID int64 `json:"roleId"`
}

// POST /users/:userId/roles
func AssignRole(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil {
		httperror.HandleError(c, "invalid user id", http.StatusBadRequest)
		return
	}

	var req assignRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		httperror.HandleError(c, "unable to parse request", http.StatusBadRequest)
		return
	}

	if err := db.AssignRole(userID, req.RoleID); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusNoContent)
}

// DELETE /users/:userId/roles/:roleId
func RemoveRole(c *gin.Context) {
	userID, err := strconv.ParseInt(c.Param("userId"), 10, 64)
	if err != nil {
		httperror.HandleError(c, "invalid user id", http.StatusBadRequest)
		return
	}
	roleID, err := strconv.ParseInt(c.Param("roleId"), 10, 64)
	if err != nil {
		httperror.HandleError(c, "invalid role id", http.StatusBadRequest)
		return
	}

	if err := db.RemoveRole(userID, roleID); err != nil {
		httperror.HandleError(c, err.Error(), http.StatusInternalServerError)
		return
	}
	c.Status(http.StatusNoContent)
}
