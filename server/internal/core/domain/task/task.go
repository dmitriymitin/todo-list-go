package domain_task

import (
	"time"

	"github.com/dmitriymitin/todo-list-go/internal/core/domain"
)

type Task struct {
	ID          int64
	RowVersion  int64
	Title       string
	Description string
	Author      TaskAuthor
	CreatedAt   time.Time
	CompletedAt *time.Time
}

type TaskAuthor struct {
	ID       int64
	FullName string
}

type TaskCreate struct {
	AuthorID    int64
	Title       string
	Description *string
}

type TaskPatch struct {
	AuthorID    domain.Optional[int64]
	Title       domain.Optional[string]
	Description domain.Optional[string]
	CompletedAt domain.Optional[time.Time]
}
