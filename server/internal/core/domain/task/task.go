package domain_task

import "time"

type TaskCreate struct {
	AuthorID    int64
	Title       string
	Description *string
}

type Task struct {
	ID          int64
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
