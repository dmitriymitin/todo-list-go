package core_postgres_pool

import (
	"context"
	"time"
)

type Executor interface {
	Exec(ctx context.Context, query string, args ...any) (CommandTag, error)
	Query(ctx context.Context, query string, args ...any) (Rows, error)
	QueryRow(ctx context.Context, query string, args ...any) Row
}

type Pool interface {
	Executor

	BeginTx(ctx context.Context, txOptions TxOptions) (Tx, error)
	Close()
	GetOptTimeout() time.Duration
}

type Row interface {
	Scan(dest ...any) error
}

type CollectableRow interface {
	Row
	Columns() []string
}

type Rows interface {
	CollectableRow

	Close()
	Err() error
	Next() bool
	Scan(dest ...any) error
}

type CommandTag interface {
	RowsAffected() int64
}
