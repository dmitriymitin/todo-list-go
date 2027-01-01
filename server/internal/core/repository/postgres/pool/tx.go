package core_postgres_pool

import "context"

type Tx interface {
	Executor
	
	Commit(ctx context.Context) error
	Rollback(ctx context.Context) error
}

type TxIsoLevel string

const (
	Serializable    TxIsoLevel = "serializable"
	RepeatableRead  TxIsoLevel = "repeatable read"
	ReadCommitted   TxIsoLevel = "read committed"
	ReadUncommitted TxIsoLevel = "read uncommitted"
)

type TxAccessMode string

const (
	ReadWrite TxAccessMode = "read write"
	ReadOnly  TxAccessMode = "read only"
)

type TxOptions struct {
	IsoLevel   TxIsoLevel
	AccessMode TxAccessMode
}
