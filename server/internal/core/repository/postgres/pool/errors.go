package core_postgres_pool

import "errors"

var (
	ErrNoRows              = errors.New("no rows in result set")
	ErrTooManyRows         = errors.New("too many rows in result set")
	ErrForeignKeyViolation = errors.New("foreign key violation")
)
