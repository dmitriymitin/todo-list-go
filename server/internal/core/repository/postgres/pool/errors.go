package core_postgres_pool

import "errors"

var (
	ErrNoRows                         = errors.New("no rows in result set")
	ErrTooManyRows                    = errors.New("too many rows in result set")
	ErrForeignKeyViolation            = errors.New("foreign key violation")
	ErrRestrictViolation              = errors.New("restrict violation")
	ErrTasksAuthorForeignKeyViolation = errors.New("fk_tasks_author_id")
)
