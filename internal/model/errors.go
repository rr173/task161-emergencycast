package model

import (
	"errors"
	"fmt"
)

// Sentinel errors shared across the emergency broadcast routing drill service.
// Every store and service layer returns one of these so the HTTP layer can map
// them onto stable status codes without leaking SQL or internal details.
var (
	ErrNotFound       = errors.New("resource not found")
	ErrConflict       = errors.New("state conflict")
	ErrInvalidInput   = errors.New("invalid input")
	ErrDuplicate      = errors.New("duplicate resource")
	ErrForbiddenState = errors.New("forbidden state transition")
	ErrSealed         = errors.New("record is sealed and cannot be modified")
	ErrTerminalOffline = errors.New("terminal is offline")
	ErrPolicyViolation = errors.New("policy violation")
)

// Error wraps a sentinel error with an operation context and an optional
// machine readable code. It is the single error type returned by services.
type Error struct {
	Op  string
	Err error
	Code string
}

func (e *Error) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("%s: [%s] %v", e.Op, e.Code, e.Err)
	}
	return fmt.Sprintf("%s: %v", e.Op, e.Err)
}

func (e *Error) Unwrap() error { return e.Err }

// NewError builds an Error with operation context.
func NewError(op string, err error) *Error {
	return &Error{Op: op, Err: err}
}

// NewErrorCode builds an Error with a stable machine readable code.
func NewErrorCode(op, code string, err error) *Error {
	return &Error{Op: op, Err: err, Code: code}
}

// IsNotFound reports whether err is (or wraps) ErrNotFound.
func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

// IsConflict reports whether err is (or wraps) ErrConflict.
func IsConflict(err error) bool { return errors.Is(err, ErrConflict) }

// IsInvalid reports whether err is (or wraps) ErrInvalidInput.
func IsInvalid(err error) bool { return errors.Is(err, ErrInvalidInput) }

// IsDuplicate reports whether err is (or wraps) ErrDuplicate.
func IsDuplicate(err error) bool { return errors.Is(err, ErrDuplicate) }

// IsSealed reports whether err is (or wraps) ErrSealed.
func IsSealed(err error) bool { return errors.Is(err, ErrSealed) }
