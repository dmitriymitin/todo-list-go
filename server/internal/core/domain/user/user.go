package domain_user

import "github.com/dmitriymitin/todo-list-go/internal/core/domain"

type User struct {
	ID         int64
	RowVersion int64

	FullName    string
	PhoneNumber *string
}

func NewUser(id int64, rowVersion int64, fullName string, phoneNumber *string) User {
	return User{
		ID:          id,
		RowVersion:  rowVersion,
		FullName:    fullName,
		PhoneNumber: phoneNumber,
	}
}

type UserPatch struct {
	FullName    domain.Optional[string]
	PhoneNumber domain.Optional[string]
}

func NewUserPatch(fullName domain.Optional[string], phoneNumber domain.Optional[string]) UserPatch {
	return UserPatch{
		FullName:    fullName,
		PhoneNumber: phoneNumber,
	}
}
