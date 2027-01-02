package core_postgres_pgx_pool

import (
	"errors"
	"fmt"

	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func normalizeError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, pgx.ErrNoRows) {
		return core_postgres_pool.ErrNoRows
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		case pgerrcode.RestrictViolation:
			return fmt.Errorf("%w: %w", core_postgres_pool.ErrRestrictViolation, err)

		case pgerrcode.CheckViolation:
			err := fmt.Errorf("%w: %w", core_postgres_pool.ErrCheckViolation, err)

			if pgErr.ConstraintName == "chk_tasks_completed_at" {
				return fmt.Errorf("%w: %w", core_postgres_pool.ErrTasksCompletedAtCheckViolation, err)
			}

			return err

		case pgerrcode.ForeignKeyViolation:
			err := fmt.Errorf("%w: %w", core_postgres_pool.ErrForeignKeyViolation, err)

			if pgErr.ConstraintName == "fk_tasks_author_id" {
				return fmt.Errorf("%w: %w", core_postgres_pool.ErrTasksAuthorForeignKeyViolation, err)
			}

			return err
		}
	}

	return err
}
