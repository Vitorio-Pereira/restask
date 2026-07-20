package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Vitorio-Pereira/restask/internal/model"
	"github.com/Vitorio-Pereira/restask/internal/repository"
	"github.com/google/uuid"
)

var ErrEmptyTitle = errors.New("title cannot be empty")

type UpdateTaskParams struct {
	Title  *string
	Status *model.TaskStatus
}

type TaskService interface {
	Create(ctx context.Context, title string) (model.Task, error)
	List(ctx context.Context) ([]model.Task, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Task, error)
	GetByTitle(ctx context.Context, title string) ([]model.Task, error)
	Update(ctx context.Context, id uuid.UUID, params UpdateTaskParams) (model.Task, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type taskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{
		repo: repo,
	}
}

func (s *taskService) Create(ctx context.Context, title string) (model.Task, error) {
	titleFormat := strings.TrimSpace(title)

	if titleFormat == "" {
		return model.Task{}, ErrEmptyTitle
	}
	id, err := uuid.NewV7()

	if err != nil {
		return model.Task{}, err
	}

	task := model.Task{
		ID:        id,
		Title:     titleFormat,
		Status:    model.StatusPending,
		UpdatedAt: time.Now(),
	}
	return s.repo.Create(ctx, task)
}

func (s *taskService) List(ctx context.Context) ([]model.Task, error) {
	return s.repo.List(ctx)
}

func (s *taskService) GetByID(ctx context.Context, id uuid.UUID) (model.Task, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *taskService) GetByTitle(ctx context.Context, title string) ([]model.Task, error) {
	return s.repo.GetByTitle(ctx, title)
}

func (s *taskService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

func (s *taskService) Update(ctx context.Context, id uuid.UUID, params UpdateTaskParams) (model.Task, error) {
	var repoParams repository.UpdateTaskParams
	if params.Title != nil {
		titleFormt := strings.TrimSpace(*params.Title)
		if titleFormt == "" {
			return model.Task{}, ErrEmptyTitle
		}
		repoParams.Title = &titleFormt
	}
	if params.Status != nil {
		repoParams.Status = params.Status
	}

	return s.repo.Update(ctx, id, repoParams)
}
