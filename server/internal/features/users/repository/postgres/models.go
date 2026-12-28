package users_postgres_repository

import (
	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
	core_postgres_pool "github.com/dmitriymitin/todo-list-go/internal/core/repository/postgres/pool"
)

type userModel struct {
	ID          int64   `db:"id"`
	RowVersion  int64   `db:"row_version"`
	FullName    string  `db:"full_name"`
	PhoneNumber *string `db:"phone_number"`
}

func (u userModel) toDomain() domain_user.User {
	return domain_user.User{
		ID:          u.ID,
		RowVersion:  u.RowVersion,
		FullName:    u.FullName,
		PhoneNumber: u.PhoneNumber,
	}
}

func scanUserModel(rows core_postgres_pool.Rows) (userModel, error) {
	var model userModel

	err := rows.Scan(
		&model.ID,
		&model.RowVersion,
		&model.FullName,
		&model.PhoneNumber,
	)

	return model, err
}
