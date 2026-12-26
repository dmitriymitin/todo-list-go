package domain_user

import (
	"fmt"
	"regexp"
	"strings"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
)

func fullNameValidate(fullName string) error {
	if fullName != strings.TrimSpace(fullName) {
		return fmt.Errorf("fullName must not contain leading or trailing whitespace: %w", core_errors.ErrInvalidArgument)
	}
	fullNameLength := len([]rune(fullName))
	if fullNameLength < 2 || fullNameLength > 100 {
		return fmt.Errorf("invalid `FullName` len: %d %w", fullNameLength, core_errors.ErrInvalidArgument)
	}

	return nil
}

var phoneNumberPattern = regexp.MustCompile(`^\+[1-9][0-9]{1,14}$`)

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
		if u.FullName.Value == nil {
			return fmt.Errorf("`FullName` required %w", core_errors.ErrInvalidArgument)
		}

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
