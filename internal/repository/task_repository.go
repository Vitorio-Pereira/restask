package repository

import (
	"github.com/Vitorio-Pereira/restask/internal/model"
	"github.com/google/uuid"
)

type UpdateTaskParams struct {
	Title  *string
	Status *model.TaskStatus
}

type TaskRepository interface {
	Create(task model.Task) (model.Task, error)
	List() ([]model.Task, error)
	GetByID(id uuid.UUID) (model.Task, error)
	GetByTitle(title string) ([]model.Task, error)
	Update(id uuid.UUID, params UpdateTaskParams) (model.Task, error)
	Delete(id uuid.UUID) error
}
