package core_service_pagination

import (
	"fmt"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
)

func NormalizeLimitOffset(limitArg *int64, offsetArg *int64, maxLimit int64, defaultOffset int64) (int64, int64, error) {
	limit := maxLimit
	offset := defaultOffset

	if limitArg != nil {
		limit = *limitArg
	}

	if offsetArg != nil {
		offset = *offsetArg
	}

	if limit <= 0 || limit > maxLimit {
		err := fmt.Errorf("invalid limit %d: %w", limit, core_errors.ErrInvalidArgument)
		return 0, 0, err
	}

	if offset < 0 {
		err := fmt.Errorf("invalid offset %d: %w", offset, core_errors.ErrInvalidArgument)
		return 0, 0, err
	}

	return limit, offset, nil
}
