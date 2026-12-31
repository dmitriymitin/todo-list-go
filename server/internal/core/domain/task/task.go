package domain_task

type TaskCreate struct {
	AuthorID    int64
	Title       string
	Description *string
}
