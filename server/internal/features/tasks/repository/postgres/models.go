package tasks_postgres_repository

import domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"

type taskModel struct {
	ID             int64  `db:"id"`
	Title          string `db:"title"`
	Description    string `db:"description"`
	AuthorID       int64  `db:"author_id"`
	AuthorFullName string `db:"author_full_name"`
}

func (m taskModel) toDomain() domain_task.Task {
	return domain_task.Task{
		ID:          m.ID,
		Title:       m.Title,
		Description: m.Description,
		Author: domain_task.TaskAuthor{
			ID:       m.AuthorID,
			FullName: m.AuthorFullName,
		},
	}
}
