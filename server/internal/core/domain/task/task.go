package domain_task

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
}

type TaskAuthor struct {
	ID       int64
	FullName string
}
