package users_postgres_repository

import (
	"context"
	"fmt"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
	domain_user "github.com/dmitriymitin/todo-list-go/internal/core/domain/user"
)

func (r *UsersRepository) CreateUser(ctx context.Context, user domain_user.UserCreateInput) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, r.pool.GetOptTimeout())
	defer cancel()

	query := `
	INSERT INTO todoapp.users (full_name, phone_number)  
	VALUES ($1, $2)
	RETURNING id;  
	`

	row := r.pool.QueryRow(ctx, query, user.FullName, user.PhoneNumber)

	var userId int64
	err := row.Scan(&userId)
	if err != nil {
		return domain.UnsetID, fmt.Errorf("scan user error: %w", err)
	}

	return userId, nil
}
