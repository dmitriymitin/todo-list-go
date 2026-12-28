package core_postgres_pgx_pool

import (
	"context"

	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type pgxRows struct {
	pgx.Rows
}

func (r pgxRows) Columns() []string {
	fields := r.Rows.FieldDescriptions()

	columns := make([]string, len(fields))

	for i, field := range fields {
		columns[i] = field.Name
	}

	return columns
}

func (r pgxRows) Scan(dest ...any) error {
	return normalizeError(r.Rows.Scan(dest...))
}

func (r pgxRows) Err() error {
	return normalizeError(r.Rows.Err())
}

func (r pgxRow) Scan(dest ...any) error {
	return normalizeError(r.Row.Scan(dest...))
}

type pgxRow struct {
	pgx.Row
}

type pgxCommandTag struct {
	pgconn.CommandTag
}

type pgxTxOptions struct {
	pgx.TxOptions
}

type pgxTx struct {
	pgx.Tx
}

func (tx pgxTx) Begin(ctx context.Context) (core_postgres_pool.Tx, error) {
	nestedTx, err := tx.Tx.Begin(ctx)
	if err != nil {
		return nil, normalizeError(err)
	}

	return pgxTx{nestedTx}, nil
}

func (tx pgxTx) Query(ctx context.Context, sql string, args ...any) (core_postgres_pool.Rows, error) {
	rows, err := tx.Tx.Query(ctx, sql, args...)
	if err != nil {
		return nil, normalizeError(err)
	}

	return pgxRows{rows}, nil
}

func (tx pgxTx) QueryRow(ctx context.Context, sql string, args ...any) core_postgres_pool.Row {
	row := tx.Tx.QueryRow(ctx, sql, args...)

	return pgxRow{row}
}

func (tx pgxTx) Exec(ctx context.Context, sql string, args ...any) (core_postgres_pool.CommandTag, error) {
	cmdTag, err := tx.Tx.Exec(ctx, sql, args...)
	if err != nil {
		return nil, normalizeError(err)
	}

	return pgxCommandTag{cmdTag}, nil
}

func (tx pgxTx) Commit(ctx context.Context) error {
	return normalizeError(tx.Tx.Commit(ctx))
}

func (tx pgxTx) Rollback(ctx context.Context) error {
	return normalizeError(tx.Tx.Rollback(ctx))
}
