package users_postgres_repository

import (
	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
)

type UsersRepository struct {
	pool core_postgres_pool.Pool
}

func New(pool core_postgres_pool.Pool) *UsersRepository {
	return &UsersRepository{pool: pool}
}
