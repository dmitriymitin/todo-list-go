package tasks_transport_http

import (
	"net/http"

	core_logger "github.com/dmitriymitin/todo-list-go/internal/core/logger"
	core_http_request "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/request"
	core_http_response "github.com/dmitriymitin/todo-list-go/internal/core/transport/http/response"
)

type getTaskResponse struct {
	taskDtoCommonResponse
	RowVersion int64 `json:"rowVersion"`
}

func (h *TasksHTTPHandler) getTask(rw http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHandler(log, rw)

	log.Debug("invoke GetTask handler")

	taskId, err := core_http_request.ParsePathID(r, "id")
	if err != nil {
		responseHandler.ErrorResponse(err, "invalid task id")
		return
	}

	domain, err := h.tasksService.GetTask(ctx, taskId)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to get task")
		return
	}

	dto := getTaskResponse{
		taskDtoCommonResponse: getTaskDTOCommonFromDomain(domain),
		RowVersion:            domain.RowVersion,
	}
	responseHandler.JsonResponse(dto, http.StatusOK)
}
