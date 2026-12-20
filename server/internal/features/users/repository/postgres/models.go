package users_postgres_repository

import "github.com/dmitriymitin/todo-list-go/internal/core/domain"

type userModel struct {
	ID          int64   `db:"id"`
	RowVersion  int64   `db:"row_version"`
	FullName    string  `db:"full_name"`
	PhoneNumber *string `db:"phone_number"`
}

func (u userModel) toDomain() domain.User {
	return domain.User{
		ID:          u.ID,
		RowVersion:  u.RowVersion,
		FullName:    u.FullName,
		PhoneNumber: u.PhoneNumber,
	}
}
