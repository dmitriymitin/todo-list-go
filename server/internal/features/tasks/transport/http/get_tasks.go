package tasks_transport_http

import (
	"net/http"
	"time"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

type getTasksQueryParams struct {
	Limit    *int64 `form:"limit"`
	Offset   *int64 `form:"offset"`
	AuthorID *int64 `form:"authorId"`
}

type getTasksResponseItemAuthor struct {
	ID       int64  `json:"id"`
	FullName string `json:"fullName"`
}

type getTasksResponseItem struct {
	ID          int64                      `json:"id"`
	Title       string                     `json:"title"`
	Description string                     `json:"description"`
	Author      getTasksResponseItemAuthor `json:"author"`
	CreatedAt   time.Time                  `json:"createdAt"`
	CompletedAt *time.Time                 `json:"completedAt"`
}

func (h *TasksHTTPHandler) getTasks(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	handler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke GetTasks handler")

	var queryParams getTasksQueryParams
	if err := core_http_request.DecodeAndValidateQueryParams(r, &queryParams); err != nil {
		handler.ErrorResponse(err, "failed to decode and validate get tasks query params")
		return
	}

	domains, totalCount, err := h.tasksService.GetTasks(ctx, queryParams.Limit, queryParams.Offset, queryParams.AuthorID)
	if err != nil {
		handler.ErrorResponse(err, "failed to get tasks")
		return
	}

	response := core_http_response.PaginatedResponse[getTasksResponseItem]{
		Items:      getTasksDTOFromDomains(domains),
		TotalCount: totalCount,
	}

	handler.JsonResponse(response, http.StatusOK)
}

func getTasksDTOFromDomains(taskDomains []domain_task.Task) []getTasksResponseItem {
	taskDto := make([]getTasksResponseItem, 0, len(taskDomains))

	for _, taskDomain := range taskDomains {
		taskDto = append(taskDto, getTasksResponseItem{
			ID:          taskDomain.ID,
			Title:       taskDomain.Title,
			Description: taskDomain.Description,
			Author: getTasksResponseItemAuthor{
				ID:       taskDomain.Author.ID,
				FullName: taskDomain.Author.FullName,
			},
			CreatedAt:   taskDomain.CreatedAt,
			CompletedAt: taskDomain.CompletedAt,
		})
	}

	return taskDto
}
