package db

import (
	"context"
	"time"
)

// AdminRole is the name of the role that grants administrative access. The migrations seed it.
const AdminRole = "admin"

// Role is a named set of permissions granted to users.
type Role struct {
	Id          int64     `json:"id" db:"id"`
	Name        string    `json:"name" db:"name"`
	Description string    `json:"description" db:"description"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
	UpdatedAt   time.Time `json:"updatedAt" db:"updated_at"`
}

// GetRoles returns every role, sorted by name and then ID.
func GetRoles(ctx context.Context) ([]Role, error) {
	roles := make([]Role, 0)
	err := DB.SelectContext(ctx, &roles, `SELECT id, name, COALESCE(description, '') as description, created_at, updated_at FROM roles ORDER BY name, id`)
	if err != nil {
		return nil, translateError("get roles", err)
	}
	return roles, nil
}

// CreateRole stores a new role. It returns ErrConflict if the name is taken.
func CreateRole(ctx context.Context, name, description string) (Role, error) {
	var role Role
	err := DB.QueryRowContext(ctx,
		`INSERT INTO roles (name, description) VALUES ($1, NULLIF($2, '')) RETURNING id, name, COALESCE(description, '') as description, created_at, updated_at`,
		name, description,
	).Scan(&role.Id, &role.Name, &role.Description, &role.CreatedAt, &role.UpdatedAt)
	if err != nil {
		return Role{}, translateError("create role", err)
	}
	return role, nil
}

// UpdateRole changes a role's name and description. It returns ErrNotFound if the role
// does not exist, and ErrConflict if the name is taken.
func UpdateRole(ctx context.Context, id int64, name, description string) (Role, error) {
	var role Role
	err := DB.QueryRowContext(ctx,
		`UPDATE roles SET name = $2, description = NULLIF($3, ''), updated_at = now() WHERE id = $1 RETURNING id, name, COALESCE(description, '') as description, created_at, updated_at`,
		id, name, description,
	).Scan(&role.Id, &role.Name, &role.Description, &role.CreatedAt, &role.UpdatedAt)
	if err != nil {
		return Role{}, translateError("update role", err)
	}
	return role, nil
}

// DeleteRole removes a role. It returns ErrNotFound if the role does not exist.
func DeleteRole(ctx context.Context, id int64) error {
	res, err := DB.ExecContext(ctx, `DELETE FROM roles WHERE id = $1`, id)
	if err != nil {
		return translateError("delete role", err)
	}
	return requireRow(res, "delete role")
}

// GetUserRoles returns the roles assigned to the user, sorted by name and then ID.
func GetUserRoles(ctx context.Context, userID int64) ([]Role, error) {
	roles := make([]Role, 0)
	err := DB.SelectContext(ctx, &roles, `
		SELECT r.id, r.name, COALESCE(r.description, '') as description, r.created_at, r.updated_at
		FROM roles r
		JOIN user_roles ur ON ur.role_id = r.id
		WHERE ur.user_id = $1
		ORDER BY r.name, r.id
	`, userID)
	if err != nil {
		return nil, translateError("get user roles", err)
	}
	return roles, nil
}

// AssignRole gives the role to the user. Assigning a role the user already has is a no-op.
// It returns ErrInvalidReference if the user or role does not exist.
func AssignRole(ctx context.Context, userID, roleID int64) error {
	_, err := DB.ExecContext(ctx,
		`INSERT INTO user_roles (user_id, role_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		userID, roleID,
	)
	return translateError("assign role", err)
}

// RemoveRole takes the role away from the user. Removing a role the user lacks is a no-op.
func RemoveRole(ctx context.Context, userID, roleID int64) error {
	_, err := DB.ExecContext(ctx, `DELETE FROM user_roles WHERE user_id = $1 AND role_id = $2`, userID, roleID)
	return translateError("remove role", err)
}

// UserHasRole reports whether the user has the role with the given name.
func UserHasRole(ctx context.Context, userID int64, roleName string) (bool, error) {
	var has bool
	err := DB.QueryRowContext(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM user_roles ur
			JOIN roles r ON r.id = ur.role_id
			WHERE ur.user_id = $1 AND r.name = $2
		)
	`, userID, roleName).Scan(&has)
	if err != nil {
		return false, translateError("check user role", err)
	}
	return has, nil
}

// SeedAdminRole assigns the admin role to the root user. Run it on startup, after
// UpsertRootUser.
func SeedAdminRole(ctx context.Context) error {
	var userID int64
	if err := DB.GetContext(ctx, &userID, `SELECT id FROM users WHERE email = $1`, rootUserEmail()); err != nil {
		return translateError("find root user", err)
	}

	_, err := DB.ExecContext(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = $2
		ON CONFLICT DO NOTHING
	`, userID, AdminRole)
	return translateError("seed admin role", err)
}
