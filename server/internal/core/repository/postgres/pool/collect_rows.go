package core_postgres_pool

type RowToFunc[T any] func(CollectableRow) (T, error)

func CollectRows[T any](
	rows Rows,
	scan RowToFunc[T],
) ([]T, error) {
	defer rows.Close()

	models := make([]T, 0)

	for rows.Next() {
		model, err := scan(rows)
		if err != nil {
			return nil, err
		}

		models = append(models, model)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return models, nil
}

func CollectExactlyOneRow[T any](
	rows Rows,
	scan RowToFunc[T],
) (T, error) {
	defer rows.Close()

	var zero T

	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return zero, err
		}

		return zero, ErrNoRows
	}

	model, err := scan(rows)
	if err != nil {
		return zero, err
	}

	if rows.Next() {
		return zero, ErrTooManyRows
	}

	if err := rows.Err(); err != nil {
		return zero, err
	}

	return model, nil
}
