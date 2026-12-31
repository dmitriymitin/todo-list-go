package core_errors

import (
	"errors"
)

var (
	ErrNotFound                = errors.New("not found")
	ErrInvalidArgument         = errors.New("invalid argument")
	ErrConflict                = errors.New("conflict")
	ErrCodeInternalServerError = errors.New("internal server error")
)
