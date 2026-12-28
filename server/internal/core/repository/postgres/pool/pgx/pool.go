package core_postgres_pgx_pool

import (
	"context"
	"fmt"
	"net/url"
	"time"

	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Pool struct {
	pool       *pgxpool.Pool
	optTimeout time.Duration
}

func NewPool(ctx context.Context, config Config) (*Pool, error) {
	connectionString := fmt.Sprintf(
		"postgres://%s@%s:%s/%s?sslmode=disable",
		url.UserPassword(config.User, config.Password),
		config.Host,
		config.Port,
		config.Database,
	)

	pgxconfig, err := pgxpool.ParseConfig(connectionString)
	if err != nil {
		return nil, fmt.Errorf("parse pgxconfig: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(ctx, pgxconfig)
	if err != nil {
		return nil, fmt.Errorf("create pgxpool with config: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping pgxpool: %w", err)
	}

	return &Pool{
		pool:       pool,
		optTimeout: config.Timeout,
	}, nil
}

func (p *Pool) GetOptTimeout() time.Duration {
	return p.optTimeout
}

func (p *Pool) Begin(ctx context.Context) (core_postgres_pool.Tx, error) {
	return p.BeginTx(ctx, core_postgres_pool.TxOptions{})
}

func (p *Pool) Close() {
	p.pool.Close()
}

func convertIsoLevel(level core_postgres_pool.TxIsoLevel) (pgx.TxIsoLevel, error) {
	switch level {
	case "":
		return "", nil
	case core_postgres_pool.Serializable:
		return pgx.Serializable, nil
	case core_postgres_pool.RepeatableRead:
		return pgx.RepeatableRead, nil
	case core_postgres_pool.ReadCommitted:
		return pgx.ReadCommitted, nil
	case core_postgres_pool.ReadUncommitted:
		return pgx.ReadUncommitted, nil
	default:
		return "", fmt.Errorf("unsupported isolation level: %q", level)
	}
}

func convertAccessMode(mode core_postgres_pool.TxAccessMode) (pgx.TxAccessMode, error) {
	switch mode {
	case "":
		return "", nil
	case core_postgres_pool.ReadWrite:
		return pgx.ReadWrite, nil
	case core_postgres_pool.ReadOnly:
		return pgx.ReadOnly, nil
	default:
		return "", fmt.Errorf("unsupported access mode: %q", mode)
	}
}

func (p *Pool) BeginTx(
	ctx context.Context,
	txOptions core_postgres_pool.TxOptions,
) (core_postgres_pool.Tx, error) {
	isoLevel, err := convertIsoLevel(txOptions.IsoLevel)
	if err != nil {
		return nil, err
	}

	accessMode, err := convertAccessMode(txOptions.AccessMode)
	if err != nil {
		return nil, err
	}

	tx, err := p.pool.BeginTx(ctx, pgx.TxOptions{
		IsoLevel:   isoLevel,
		AccessMode: accessMode,
	})
	if err != nil {
		return nil, normalizeError(err)
	}

	return pgxTx{tx}, nil
}

func (p *Pool) Query(
	ctx context.Context,
	sql string,
	args ...any,
) (core_postgres_pool.Rows, error) {
	rows, err := p.pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, normalizeError(err)
	}

	return pgxRows{rows}, nil
}

func (p *Pool) QueryRow(
	ctx context.Context,
	sql string,
	args ...any,
) core_postgres_pool.Row {
	row := p.pool.QueryRow(ctx, sql, args...)

	return pgxRow{row}
}

func (p *Pool) Exec(
	ctx context.Context,
	sql string,
	args ...any,
) (core_postgres_pool.CommandTag, error) {
	cmdTag, err := p.pool.Exec(ctx, sql, args...)
	if err != nil {
		return nil, normalizeError(err)
	}

	return pgxCommandTag{cmdTag}, nil
}
