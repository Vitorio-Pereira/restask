package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Vitorio-Pereira/restask/internal/model"
	"github.com/google/uuid"
)

var ErrTaskNotFound = errors.New("task not found")
var ErrNoFieldsToUpdate = errors.New("no fields to update")

type UpdateTaskParams struct {
	Title  *string
	Status *model.TaskStatus
}

type TaskRepository interface {
	Create(ctx context.Context, task model.Task) (model.Task, error)
	List(ctx context.Context) ([]model.Task, error)
	GetByID(ctx context.Context, id uuid.UUID) (model.Task, error)
	GetByTitle(ctx context.Context, title string) ([]model.Task, error)
	Update(ctx context.Context, id uuid.UUID, params UpdateTaskParams) (model.Task, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type taskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) TaskRepository {
	return &taskRepository{
		db: db,
	}
}

func (r *taskRepository) Create(ctx context.Context, task model.Task) (model.Task, error) {
	query := `
		INSERT INTO tasks (id, title, status, updated_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, title, status, created_at, updated_at
	`
	var result model.Task
	err := r.db.QueryRowContext(ctx, query, task.ID, task.Title, task.Status, task.UpdatedAt).Scan(&result.ID, &result.Title, &result.Status, &result.CreatedAt, &result.UpdatedAt)
	if err != nil {
		return model.Task{}, err
	}

	return result, nil
}

func (r *taskRepository) GetByID(ctx context.Context, id uuid.UUID) (model.Task, error) {

	query := `
		SELECT id, title, status, created_at, updated_at FROM tasks WHERE id = $1
	`
	var result model.Task
	err := r.db.QueryRowContext(ctx, query, id).Scan(&result.ID, &result.Title, &result.Status, &result.CreatedAt, &result.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Task{}, ErrTaskNotFound
		}
		return model.Task{}, err
	}
	return result, nil
}

func (r *taskRepository) GetByTitle(ctx context.Context, title string) ([]model.Task, error) {

	query := `
		SELECT id, title, status, created_at, updated_at FROM tasks WHERE title = $1
	`

	rows, err := r.db.QueryContext(ctx, query, title)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.Task

	for rows.Next() {
		var rt model.Task

		if err := rows.Scan(&rt.ID, &rt.Title, &rt.Status, &rt.CreatedAt, &rt.UpdatedAt); err != nil {

			return nil, err
		}
		result = append(result, rt)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

func (r *taskRepository) List(ctx context.Context) ([]model.Task, error) {
	query := `
	SELECT id, title, status, created_at, updated_at FROM tasks 
	`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.Task

	for rows.Next() {
		var rt model.Task

		if err := rows.Scan(&rt.ID, &rt.Title, &rt.Status, &rt.CreatedAt, &rt.UpdatedAt); err != nil {

			return nil, err
		}
		result = append(result, rt)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil

}

func (r *taskRepository) Delete(ctx context.Context, id uuid.UUID) error {
	query := `
	DELETE FROM tasks WHERE id = $1
	`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrTaskNotFound
	}

	return nil
}

func (r *taskRepository) Update(ctx context.Context, id uuid.UUID, params UpdateTaskParams) (model.Task, error) {
	var setClauses []string
	var args []any
	argPos := 1

	if params.Title != nil {
		setClauses = append(setClauses, fmt.Sprintf("title = $%d", argPos))
		args = append(args, *params.Title)
		argPos++
	}

	if params.Status != nil {
		setClauses = append(setClauses, fmt.Sprintf("status = $%d", argPos))
		args = append(args, *params.Status)
		argPos++
	}
	if len(setClauses) == 0 {
		return model.Task{}, ErrNoFieldsToUpdate
	}

	setClauses = append(setClauses, fmt.Sprintf("updated_at = $%d", argPos))
	args = append(args, time.Now())
	argPos++

	setSQL := strings.Join(setClauses, ", ")

	query := fmt.Sprintf(`
		UPDATE tasks SET %s WHERE id = $%d
		RETURNING id, title, status, created_at, updated_at
	`, setSQL, argPos)

	args = append(args, id) // o último argumento é sempre o id do WHERE

	var result model.Task
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&result.ID, &result.Title, &result.Status, &result.CreatedAt, &result.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Task{}, ErrTaskNotFound
		}
		return model.Task{}, err
	}

	return result, nil
}
