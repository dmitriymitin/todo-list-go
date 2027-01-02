package domain_task

import (
	"fmt"
	"strings"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
)

func (t *TaskCreate) Validate() error {
	if err := validateTitle(t.Title); err != nil {
		return err
	}

	if t.Description != nil {
		if err := validateDescription(*t.Description); err != nil {
			return err
		}
	}

	return nil
}

func (t *TaskPatch) Validate() error {
	if t.Title.Present {
		if t.Title.Value == nil {
			return fmt.Errorf(
				"`Title` required %w",
				core_errors.ErrInvalidArgument,
			)
		}

		if err := validateTitle(*t.Title.Value); err != nil {
			return err
		}
	}

	if t.Description.Present && t.Description.Value != nil {
		if err := validateDescription(*t.Description.Value); err != nil {
			return err
		}
	}

	if t.AuthorID.Present {
		if t.AuthorID.Value == nil {
			return fmt.Errorf(
				"`AuthorId` required %w",
				core_errors.ErrInvalidArgument,
			)
		}
	}

	return nil
}

func validateTitle(title string) error {
	if strings.TrimSpace(title) != title {
		return fmt.Errorf("title must not contain leading or trailing whitespace: %w", core_errors.ErrInvalidArgument)
	}

	titleLen := len([]rune(title))
	if titleLen == 0 || titleLen > 100 {
		return fmt.Errorf("invalid `Tittle` len: %d %w", titleLen, core_errors.ErrInvalidArgument)
	}

	return nil
}

func validateDescription(description string) error {
	descriptionLen := len([]rune(description))
	if descriptionLen > 1000 {
		return fmt.Errorf("invalid `Description` len: %d %w", descriptionLen, core_errors.ErrInvalidArgument)
	}

	return nil
}
