package core_http_request

import (
	"fmt"
	"net/http"
	"strconv"

	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
)

func ParsePathID(r *http.Request, name string) (int64, error) {
	id, err := strconv.ParseInt(r.PathValue(name), 10, 64)
	if err != nil {
		return 0, fmt.Errorf(
			"parse path parameter %q: %v: %w",
			name, err, core_errors.ErrInvalidArgument,
		)
	}

	return id, nil
}
