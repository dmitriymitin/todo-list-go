package tasks_postgres_repository

import (
	"time"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
)

type taskModel struct {
	ID             int64      `db:"id"`
	RowVersion     int64      `db:"row_version"`
	Title          string     `db:"title"`
	Description    string     `db:"description"`
	AuthorID       int64      `db:"author_id"`
	AuthorFullName string     `db:"author_full_name"`
	CreatedAt      time.Time  `db:"created_at"`
	CompletedAt    *time.Time `db:"completed_at"`
}

func (m taskModel) toDomain() domain_task.Task {
	return domain_task.Task{
		ID:          m.ID,
		RowVersion:  m.RowVersion,
		Title:       m.Title,
		Description: m.Description,
		Author: domain_task.TaskAuthor{
			ID:       m.AuthorID,
			FullName: m.AuthorFullName,
		},
		CreatedAt:   m.CreatedAt,
		CompletedAt: m.CompletedAt,
	}
}
