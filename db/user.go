package db

import (
	"crypto/rand"
	"fmt"
	"os"
	"time"

	"github.com/binary141/rest-template/logger"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	Id          int64     `json:"id" db:"id"`
	Email       string    `json:"email" db:"email"`
	DisplayName string    `json:"displayName" db:"display_name"`
	Password    string    `json:"-" db:"password"`
	CanLogin    bool      `json:"canLogin" db:"can_login"`
	IsAdmin     bool      `json:"isAdmin" db:"is_admin"`
	CreatedAt   time.Time `json:"createdAt" db:"created_at"`
}

func GetUserByEmail(email string) (User, error) {
	var u User
	err := DB.QueryRow(
		`SELECT id, email, COALESCE(display_name, ''), password, can_login, is_admin, created_at FROM users WHERE email = $1 AND deleted_at IS NULL`,
		email,
	).Scan(&u.Id, &u.Email, &u.DisplayName, &u.Password, &u.CanLogin, &u.IsAdmin, &u.CreatedAt)
	return u, err
}

func GetUserByID(id int64) (User, error) {
	var u User
	err := DB.QueryRow(
		`SELECT id, email, COALESCE(display_name, ''), password, can_login, is_admin, created_at FROM users WHERE id = $1 AND deleted_at IS NULL`,
		id,
	).Scan(&u.Id, &u.Email, &u.DisplayName, &u.Password, &u.CanLogin, &u.IsAdmin, &u.CreatedAt)
	return u, err
}

// UpdatePassword hashes plaintext and stores it as the user's password.
func UpdatePassword(id int64, plaintext string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plaintext), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = DB.Exec(
		`UPDATE users SET password = $2, updated_at = now() WHERE id = $1`,
		id, string(hashed),
	)
	return err
}

func CreateUser(email, displayName, password string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = DB.Exec(
		`INSERT INTO users (email, display_name, password, created_at, updated_at) VALUES ($1, NULLIF($2, ''), $3, now(), now())`,
		email, displayName, string(hashed),
	)
	return err
}

func UpdateUser(id int64, email, displayName string) error {
	_, err := DB.Exec(
		`UPDATE users SET email = $2, display_name = NULLIF($3, ''), updated_at = now() WHERE id = $1`,
		id, email, displayName,
	)
	return err
}

// UpsertRootUser creates the admin account from env vars if it doesn't already exist.
func UpsertRootUser() error {
	email := getEnv("ROOT_USER_EMAIL", "admin@example.com")

	var count int
	if err := DB.QueryRow(`SELECT COUNT(*) FROM users WHERE email = $1`, email).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	password := os.Getenv("ROOT_USER_PASSWORD")
	generated := password == ""
	if generated {
		gen, err := generatePassword(20)
		if err != nil {
			return fmt.Errorf("generate root password: %w", err)
		}
		password = gen
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = DB.Exec(
		`INSERT INTO users 
		(email, password, can_login, is_admin, created_at, updated_at) 
		VALUES 
		($1, $2, true, true, now(), now())`,
		email, string(hashed),
	)
	if err != nil {
		return err
	}

	if generated {
		// Shown once, when the root account is first created.
		logger.Warnf("ROOT_USER_PASSWORD is not set; generated root password for %s: %s", email, password)
	}
	return nil
}

const passwordAlphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"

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
