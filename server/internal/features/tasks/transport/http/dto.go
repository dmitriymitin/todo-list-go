package tasks_transport_http

import (
	"time"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
)

type taskDtoCommonResponseAuthor struct {
	ID       int64  `json:"id"`
	FullName string `json:"fullName"`
}

type taskDtoCommonResponse struct {
	ID          int64                       `json:"id"`
	Title       string                      `json:"title"`
	Description string                      `json:"description"`
	Author      taskDtoCommonResponseAuthor `json:"author"`
	CreatedAt   time.Time                   `json:"createdAt"`
	CompletedAt *time.Time                  `json:"completedAt"`
}

func getTaskDTOCommonFromDomain(domain domain_task.Task) taskDtoCommonResponse {
	return taskDtoCommonResponse{
		ID:          domain.ID,
		Title:       domain.Title,
		Description: domain.Description,
		Author: taskDtoCommonResponseAuthor{
			ID:       domain.Author.ID,
			FullName: domain.Author.FullName,
		},
		CreatedAt:   domain.CreatedAt,
		CompletedAt: domain.CompletedAt,
	}
}
