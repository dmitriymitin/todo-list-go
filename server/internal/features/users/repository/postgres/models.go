package users_postgres_repository

import (
	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
)

type userModel struct {
	ID          int64   `db:"id"`
	RowVersion  int64   `db:"row_version"`
	FullName    string  `db:"full_name"`
	PhoneNumber *string `db:"phone_number"`
}

func (m userModel) toDomain() domain_user.User {
	return domain_user.User{
		ID:          m.ID,
		RowVersion:  m.RowVersion,
		FullName:    m.FullName,
		PhoneNumber: m.PhoneNumber,
	}
}
