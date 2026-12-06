package db

import (
	"database/sql"
	"errors"
	"fmt"

	"github.com/lib/pq"
)

var (
	// ErrNotFound means a query matched no row, or a write touched no row.
	ErrNotFound = errors.New("not found")
	// ErrConflict means a write violated a unique constraint.
	ErrConflict = errors.New("conflict")
	// ErrInvalidReference means a write points at a row that does not exist.
	ErrInvalidReference = errors.New("invalid reference")
)

// Postgres SQLSTATE codes for the constraint violations the handlers map to HTTP statuses.
const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

// translateError maps driver errors onto the sentinels above so handlers can choose an
// HTTP status without knowing about SQL. The original error stays in the chain, and op
// names the query in logs. A nil error stays nil.
func translateError(op string, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("%s: %w: %w", op, ErrNotFound, err)
	}
	var pqErr *pq.Error
	if errors.As(err, &pqErr) {
		switch pqErr.Code {
		case pgUniqueViolation:
			return fmt.Errorf("%s: %w: %w", op, ErrConflict, err)
		case pgForeignKeyViolation:
			return fmt.Errorf("%s: %w: %w", op, ErrInvalidReference, err)
		}
	}
	return fmt.Errorf("%s: %w", op, err)
}

// requireRow returns ErrNotFound when a write affected no rows, for example an UPDATE
// or DELETE aimed at an ID that does not exist.
func requireRow(res sql.Result, op string) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: rows affected: %w", op, err)
	}
	if n == 0 {
		return fmt.Errorf("%s: %w", op, ErrNotFound)
	}
	return nil
}
