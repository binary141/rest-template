package db

import (
	"database/sql"
	"errors"
	"testing"

	"github.com/lib/pq"
)

// fakeResult stands in for sql.Result in tests of requireRow.
type fakeResult struct {
	rows int64
	err  error
}

func (f fakeResult) LastInsertId() (int64, error) { return 0, nil }
func (f fakeResult) RowsAffected() (int64, error) { return f.rows, f.err }

func TestTranslateErrorMapsKnownErrors(t *testing.T) {
	t.Parallel()
	cases := map[string]struct {
		in   error
		want error
	}{
		"no rows":           {sql.ErrNoRows, ErrNotFound},
		"unique violation":  {&pq.Error{Code: pgUniqueViolation}, ErrConflict},
		"foreign key fails": {&pq.Error{Code: pgForeignKeyViolation}, ErrInvalidReference},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got := translateError("op", tc.in)
			if !errors.Is(got, tc.want) {
				t.Fatalf("translateError(%v) = %v, want it to wrap %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestTranslateErrorKeepsUnknownErrors(t *testing.T) {
	t.Parallel()
	cause := errors.New("connection reset")
	got := translateError("get roles", cause)

	if !errors.Is(got, cause) {
		t.Fatalf("translateError lost the original error: %v", got)
	}
	for _, sentinel := range []error{ErrNotFound, ErrConflict, ErrInvalidReference} {
		if errors.Is(got, sentinel) {
			t.Fatalf("unknown error mapped to %v; it must stay a 500", sentinel)
		}
	}
}

func TestTranslateErrorNilStaysNil(t *testing.T) {
	t.Parallel()
	if got := translateError("op", nil); got != nil {
		t.Fatalf("translateError(nil) = %v, want nil", got)
	}
}

func TestRequireRow(t *testing.T) {
	t.Parallel()
	if err := requireRow(fakeResult{rows: 0}, "delete role"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("zero rows: got %v, want ErrNotFound", err)
	}
	if err := requireRow(fakeResult{rows: 1}, "delete role"); err != nil {
		t.Fatalf("one row: got %v, want nil", err)
	}
}
