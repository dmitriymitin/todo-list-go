package core_http_types

import (
	"encoding/json"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
)

type Optional[T any] struct {
	domain.Optional[T]
}

func (o *Optional[T]) UnmarshalJSON(data []byte) error {
	var value *T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	o.Present = true
	o.Value = value

	return nil
}

func (o *Optional[T]) ToDomain() domain.Optional[T] {
	return domain.Optional[T]{
		Present: o.Present,
		Value:   o.Value,
	}
}
