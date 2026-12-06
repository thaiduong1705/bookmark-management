package domain

import "errors"

var (
	// ErrNotFound is returned when not found.
	ErrNotFound = errors.New("not found")
	// ErrAlreadyExists is returned when a unique constraint rejects a record.
	ErrAlreadyExists = errors.New("already exists")
	// ErrInvalidInput is returned when the database rejects the data as invalid (not null, check constraint, value too long...).
	ErrInvalidInput = errors.New("invalid input")
	// ErrWrongPassword is returned when the password does not match the user's password.
	ErrWrongPassword      = errors.New("wrong password")
	ErrNotAuthorized      = errors.New("not authorized")
	ErrForeignKeyViolated = errors.New("foreign key violation")
)

// DuplicateError reports which field a unique constraint rejected.
type DuplicateError struct {
	Field string
}

func (e *DuplicateError) Error() string { return e.Field + " already exists" }

// Unwrap keeps errors.Is(err, ErrAlreadyExists) true.
func (e *DuplicateError) Unwrap() error { return ErrAlreadyExists }
