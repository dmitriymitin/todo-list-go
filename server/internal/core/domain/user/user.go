package domain_user

import "github.com/dmitriymitin/todo-list-go/internal/core/domain"

type User struct {
	ID          int64
	RowVersion  int64
	FullName    string
	PhoneNumber *string
}

type UserCreate struct {
	FullName    string
	PhoneNumber *string
}

type UserPatch struct {
	RowVersion  int64
	FullName    domain.Optional[string]
	PhoneNumber domain.Optional[string]
}
