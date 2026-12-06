package db

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"time"

	"github.com/binary141/rest-template/logger"
	"golang.org/x/crypto/bcrypt"
)

const (
	defaultRootUserEmail    = "admin@example.com"
	generatedPasswordLength = 20
	passwordAlphabet        = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
)

// User is an account. Password holds the bcrypt hash and is never serialized.
type User struct {
	Id          int64     `json:"id" db:"id"`
	Email       string    `json:"email" db:"email"`
	DisplayName string    `json:"displayName" db:"display_name"`
	Password    string    `json:"-" db:"password"`
	CanLogin    bool      `json:"canLogin" db:"can_login"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
}

// GetUserByEmail returns the active (not soft-deleted) user with the given email.
// It returns ErrNotFound if there is no such user.
func GetUserByEmail(ctx context.Context, email string) (User, error) {
	var u User
	err := DB.QueryRowContext(ctx,
		`SELECT id, email, COALESCE(display_name, ''), password, can_login, created_at FROM users WHERE email = $1 AND deleted_at IS NULL`,
		email,
	).Scan(&u.Id, &u.Email, &u.DisplayName, &u.Password, &u.CanLogin, &u.CreatedAt)
	if err != nil {
		return User{}, translateError("get user by email", err)
	}
	return u, nil
}

// GetUserByID returns the active (not soft-deleted) user with the given ID.
// It returns ErrNotFound if there is no such user.
func GetUserByID(ctx context.Context, id int64) (User, error) {
	var u User
	err := DB.QueryRowContext(ctx,
		`SELECT id, email, COALESCE(display_name, ''), password, can_login, created_at FROM users WHERE id = $1 AND deleted_at IS NULL`,
		id,
	).Scan(&u.Id, &u.Email, &u.DisplayName, &u.Password, &u.CanLogin, &u.CreatedAt)
	if err != nil {
		return User{}, translateError("get user by id", err)
	}
	return u, nil
}

// UpdatePassword hashes plaintext and stores it as the user's password.
func UpdatePassword(ctx context.Context, id int64, plaintext string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	res, err := DB.ExecContext(ctx,
		`UPDATE users SET password = $2, updated_at = now() WHERE id = $1`,
		id, string(hashed),
	)
	if err != nil {
		return translateError("update password", err)
	}
	return requireRow(res, "update password")
}

// CreateUser stores a new user with a bcrypt hash of password. It returns ErrConflict if
// the email is taken.
func CreateUser(ctx context.Context, email, displayName, password string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}
	_, err = DB.ExecContext(ctx,
		`INSERT INTO users (email, display_name, password, created_at, updated_at) VALUES ($1, NULLIF($2, ''), $3, now(), now())`,
		email, displayName, string(hashed),
	)
	return translateError("create user", err)
}

// UpdateUser sets a user's email and display name. It returns ErrNotFound if the user
// does not exist, and ErrConflict if the email belongs to another user.
func UpdateUser(ctx context.Context, id int64, email, displayName string) error {
	res, err := DB.ExecContext(ctx,
		`UPDATE users SET email = $2, display_name = NULLIF($3, ''), updated_at = now() WHERE id = $1`,
		id, email, displayName,
	)
	if err != nil {
		return translateError("update user", err)
	}
	return requireRow(res, "update user")
}

// UpsertRootUser creates the root admin account from env vars. It does nothing if the
// account already exists. ON CONFLICT keeps this safe when several instances start together.
func UpsertRootUser(ctx context.Context) error {
	email := rootUserEmail()
	password := os.Getenv("ROOT_USER_PASSWORD")
	generated := password == ""
	if generated {
		gen, err := generatePassword(generatedPasswordLength)
		if err != nil {
			return fmt.Errorf("generate root password: %w", err)
		}
		password = gen
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash root password: %w", err)
	}

	// Admin rights come from the admin role. SeedAdminRole grants it on startup.
	res, err := DB.ExecContext(ctx,
		`INSERT INTO users (email, password, can_login, created_at, updated_at) VALUES ($1, $2, true, now(), now()) ON CONFLICT (email) DO NOTHING`,
		email, string(hashed),
	)
	if err != nil {
		return translateError("insert root user", err)
	}
	inserted, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("insert root user: rows affected: %w", err)
	}
	if inserted == 0 {
		return nil
	}

	if generated {
		// Shown once, when the root account is first created.
		logger.Warnf("ROOT_USER_PASSWORD is not set; generated root password for %s: %s", email, password)
	}
	return nil
}

func rootUserEmail() string {
	return getEnv("ROOT_USER_EMAIL", defaultRootUserEmail)
}

// generatePassword returns n random alphanumeric characters from crypto/rand.
// Bytes at or above 248 (the largest multiple of 62 below 256) are rejected so
// every character is equally likely.
func generatePassword(n int) (string, error) {
	out := make([]byte, 0, n)
	buf := make([]byte, 1)
	for len(out) < n {
		if _, err := rand.Read(buf); err != nil {
			return "", err
		}
		if buf[0] < 248 {
			out = append(out, passwordAlphabet[int(buf[0])%len(passwordAlphabet)])
		}
	}
	return string(out), nil
}
