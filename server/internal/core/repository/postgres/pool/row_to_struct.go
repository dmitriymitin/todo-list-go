package core_postgres_pool

import (
	"fmt"
	"reflect"
)

func RowToStructByName[T any](row CollectableRow) (T, error) {
	var model T

	value := reflect.ValueOf(&model).Elem()
	typ := value.Type()

	if value.Kind() != reflect.Struct {
		return model, fmt.Errorf("expected struct, got %s", typ)
	}

	fields := make(map[string]int)

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)

		if !field.IsExported() {
			continue
		}

		name := field.Tag.Get("db")

		if name == "-" {
			continue
		}

		if name == "" {
			name = field.Name
		}

		if _, exists := fields[name]; exists {
			return model, fmt.Errorf("duplicate field name: %q", name)
		}

		fields[name] = i
	}

	columns := row.Columns()

	if len(columns) != len(fields) {
		return model, fmt.Errorf(
			"column count mismatch: got %d, expected %d",
			len(columns),
			len(fields),
		)
	}

	destinations := make([]any, len(columns))

	for i, column := range columns {
		fieldIndex, ok := fields[column]
		if !ok {
			return model, fmt.Errorf(
				"unknown or duplicate column: %q", column,
			)
		}

		destinations[i] = value.Field(fieldIndex).Addr().Interface()

		delete(fields, column)
	}

	if err := row.Scan(destinations...); err != nil {
		return model, err
	}

	return model, nil
}
