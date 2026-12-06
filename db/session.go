package db

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"
)

// sessionTimeout is how long a session lasts after its last request. The UI's idle limit
// (ui/src/utils/session.js) must match it.
const sessionTimeout = 15 * time.Minute

// sessionTokenBytes gives each session token 256 bits of randomness.
const sessionTokenBytes = 32

// Session is a login session. SessionID is the bearer token the client sends.
type Session struct {
	ID        int64  `db:"id"`
	SessionID string `db:"session_id"`
	ExpiresAt int64  `db:"expires_at"`
	IsValid   bool   `db:"is_valid"`
	UserID    int64  `db:"user_id"`
}

func newToken() (string, error) {
	b := make([]byte, sessionTokenBytes)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate session token: %w", err)
	}
	return hex.EncodeToString(b), nil
}

// CreateSession starts a session for userID.
func CreateSession(ctx context.Context, userID int64) (Session, error) {
	token, err := newToken()
	if err != nil {
		return Session{}, err
	}
	s := Session{
		SessionID: token,
		ExpiresAt: time.Now().Add(sessionTimeout).Unix(),
		IsValid:   true,
		UserID:    userID,
	}
	_, err = DB.ExecContext(ctx,
		`INSERT INTO sessions (session_id, expires_at, is_valid, user_id) VALUES ($1, $2, $3, $4)`,
		s.SessionID, s.ExpiresAt, s.IsValid, s.UserID,
	)
	return s, translateError("create session", err)
}

func getSessionByToken(ctx context.Context, token string) (Session, error) {
	var s Session
	err := DB.QueryRowContext(ctx,
		`SELECT id, session_id, expires_at, is_valid, user_id FROM sessions WHERE session_id = $1`,
		token,
	).Scan(&s.ID, &s.SessionID, &s.ExpiresAt, &s.IsValid, &s.UserID)
	if err != nil {
		return Session{}, translateError("get session", err)
	}
	return s, nil
}

// IsValidSession reports whether token belongs to a valid, unexpired session. An unknown
// token is not an error. Other database failures are returned, so an outage is not
// mistaken for a bad token.
func IsValidSession(ctx context.Context, token string) (Session, bool, error) {
	s, err := getSessionByToken(ctx, token)
	if errors.Is(err, ErrNotFound) {
		return Session{}, false, nil
	}
	if err != nil {
		return Session{}, false, err
	}
	return s, s.IsValid && s.ExpiresAt >= time.Now().Unix(), nil
}

// ExtendSession pushes the session with the given row ID out by sessionTimeout.
func ExtendSession(ctx context.Context, id int64) error {
	_, err := DB.ExecContext(ctx,
		`UPDATE sessions SET expires_at = $2 WHERE id = $1`,
		id, time.Now().Add(sessionTimeout).Unix(),
	)
	return translateError("extend session", err)
}

// DeleteSession ends the session with the given token.
func DeleteSession(ctx context.Context, token string) error {
	_, err := DB.ExecContext(ctx, `DELETE FROM sessions WHERE session_id = $1`, token)
	return translateError("delete session", err)
}

// DeleteUserSessions ends every session for the user.
func DeleteUserSessions(ctx context.Context, userID int64) error {
	_, err := DB.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = $1`, userID)
	return translateError("delete user sessions", err)
}

// DeleteOtherSessions ends every session for the user except keepToken.
func DeleteOtherSessions(ctx context.Context, userID int64, keepToken string) error {
	_, err := DB.ExecContext(ctx, `DELETE FROM sessions WHERE user_id = $1 AND session_id <> $2`, userID, keepToken)
	return translateError("delete other sessions", err)
}
