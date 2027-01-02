package tasks_transport_http

import (
	"fmt"
	"net/http"
	"strconv"

	domain_task "github.com/dmitriymitin/todo-list-go/internal/core/domain/task"
	core_errors "github.com/dmitriymitin/todo-list-go/internal/core/errors"
	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
	core_http_types "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/types"
)

type patchUserQueryParams struct {
	RowVersion int64 `form:"rowVersion" validate:"required"`
}

type patchTaskRequest struct {
	AuthorID    core_http_types.Optional[int64]  `json:"authorId"`
	Title       core_http_types.Optional[string] `json:"title"`
	Description core_http_types.Optional[string] `json:"description"`
}

func (h *TasksHTTPHandler) patchTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke PatchTask handler")

	taskId, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		responseHandler.ErrorResponse(
			fmt.Errorf("parse task id: %v %w", err, core_errors.ErrInvalidArgument),
			"invalid task id",
		)
		return
	}

	var queryParams patchUserQueryParams
	if err := core_http_request.DecodeAndValidateQueryParams(r, &queryParams); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate patch task query params")
		return
	}

	var request patchTaskRequest
	if err := core_http_request.DecodeAndValidateRequest(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate patch task request")
		return
	}

	dto := domainFromTaskPatchDTO(request)
	if err := h.tasksService.PatchTask(ctx, taskId, queryParams.RowVersion, dto); err != nil {
		responseHandler.ErrorResponse(err, fmt.Sprintf("failed to patch task"))
		return
	}

	responseHandler.NoContentResponse()
}

func domainFromTaskPatchDTO(dto patchTaskRequest) domain_task.TaskPatch {
	return domain_task.TaskPatch{
		AuthorID:    dto.AuthorID.ToDomain(),
		Title:       dto.Title.ToDomain(),
		Description: dto.Description.ToDomain(),
	}
}
