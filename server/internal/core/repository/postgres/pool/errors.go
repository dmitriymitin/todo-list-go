package core_postgres_pool

import "errors"

var (
	ErrNoRows              = errors.New("no rows in result set")
	ErrTooManyRows         = errors.New("too many rows in result set")
	ErrCheckViolation      = errors.New("check violation")
	ErrForeignKeyViolation = errors.New("foreign key violation")
	ErrRestrictViolation   = errors.New("restrict violation")

	ErrTasksAuthorForeignKeyViolation = errors.New("tasks author foreign key violation")
	ErrTasksCompletedAtCheckViolation = errors.New("tasks completed at check violation")
)
