package errors

import "errors"

var (
	ErrNotFound        = errors.New("resource not found")
	ErrUnauthorized    = errors.New("unauthorized")
	ErrForbidden       = errors.New("forbidden")
	ErrInvalidInput    = errors.New("invalid input")
	ErrBudgetExhausted = errors.New("budget exhausted")
	ErrDuplicate       = errors.New("duplicate resource")
)
