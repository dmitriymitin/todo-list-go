package domain

import (
	"fmt"
	"regexp"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
)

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

func NewUserUnset(fullName string, phoneNumber *string) User {
	return NewUser(UnsetID, UnsetRowVersion, fullName, phoneNumber)
}

func (u *User) Validate() error {
	fullNameLength := len([]rune(u.FullName))
	if fullNameLength < 3 || fullNameLength > 100 {
		return fmt.Errorf("invalid `FullName` len: %d %w", fullNameLength, core_errors.ErrInvalidArgument)
	}

	if u.PhoneNumber != nil {
		phoneNumber := *u.PhoneNumber

		phoneNumberLength := len([]rune(phoneNumber))
		if phoneNumberLength < 1 || phoneNumberLength > 14 {
			return fmt.Errorf("invalid `PhoneNumber` len: %d %w", phoneNumberLength, core_errors.ErrInvalidArgument)
		}

		re := regexp.MustCompile("^\\+[1-9][0-9]{1,14}$")
		if !re.MatchString(phoneNumber) {
			return fmt.Errorf("invalid `PhoneNumber` format: %s %w", phoneNumber, core_errors.ErrInvalidArgument)
		}
	}

	return nil
}
