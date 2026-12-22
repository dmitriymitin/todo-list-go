package domain_user

import (
	"fmt"
	"regexp"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
)

func fullNameValidate(fullName string) error {
	fullNameLength := len([]rune(fullName))
	if fullNameLength < 3 || fullNameLength > 100 {
		return fmt.Errorf("invalid `FullName` len: %d %w", fullNameLength, core_errors.ErrInvalidArgument)
	}

	return nil
}

var phoneNumberPattern = regexp.MustCompile(`^\+[1-9][0-9]{1,12}$`)

func phoneNumberValidate(phoneNumber string) error {
	if !phoneNumberPattern.MatchString(phoneNumber) {
		return fmt.Errorf("invalid phoneNumber format: %w", core_errors.ErrInvalidArgument)
	}

	return nil
}

func (u *User) Validate() error {
	if err := fullNameValidate(u.FullName); err != nil {
		return err
	}

	if u.PhoneNumber != nil {
		if err := phoneNumberValidate(*u.PhoneNumber); err != nil {
			return err
		}
	}

	return nil
}

func (u *UserCreateInput) Validate() error {
	if err := fullNameValidate(u.FullName); err != nil {
		return err
	}

	if u.PhoneNumber != nil {
		if err := phoneNumberValidate(*u.PhoneNumber); err != nil {
			return err
		}
	}

	return nil
}

func (u *UserPatch) Validate() error {
	if u.FullName.Present {
		if err := fullNameValidate(*u.FullName.Value); err != nil {
			return err
		}
	}

	if u.PhoneNumber.Present && u.PhoneNumber.Value != nil {
		if err := phoneNumberValidate(*u.PhoneNumber.Value); err != nil {
			return err
		}
	}

	return nil
}
