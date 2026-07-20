package handler

import (
	"net/http"

	"github.com/Vitorio-Pereira/restask/internal/service"
)

type CreateTaskRequest struct {
	Title string `json:"title"`
}

type taskHandler struct {
	svc service.TaskService
}

func NewTaskHandler(svc service.TaskService) *taskHandler {
	return &taskHandler{
		svc: svc,
	}
}

func (h *taskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	r
}
