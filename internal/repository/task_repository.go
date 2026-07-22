package repository

import (
	"database/sql"
	"fmt"
	"math"
	"sync"
	"time"

	"backend/internal/domain"

	"github.com/google/uuid"
)

type TaskRepository interface {
	Create(payload domain.CreateTaskPayload) (*domain.Task, error)
	GetAll(status string, page, limit int, search string) (*domain.TaskListResponse, error)
	GetByID(id string) (*domain.Task, error)
	Update(id string, payload domain.UpdateTaskPayload) (*domain.Task, error)
	Delete(id string) (bool, error)
}

type taskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) TaskRepository {
	return &taskRepository{db: db}
}

// 1. Create Task ke PostgreSQL
func (r *taskRepository) Create(payload domain.CreateTaskPayload) (*domain.Task, error) {
	task := domain.Task{
		ID:          uuid.New().String(),
		Title:       payload.Title,
		Description: payload.Description,
		Status:      payload.Status,
		DueDate:     payload.DueDate,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	query := `
		INSERT INTO tasks (id, title, description, status, due_date, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`

	_, err := r.db.Exec(query, task.ID, task.Title, task.Description, task.Status, task.DueDate, task.CreatedAt, task.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &task, nil
}

// 2. Get All Tasks dengan Concurrent Execution (Goroutines & sync.WaitGroup)
func (r *taskRepository) GetAll(status string, page, limit int, search string) (*domain.TaskListResponse, error) {
	offset := (page - 1) * limit

	var wg sync.WaitGroup
	wg.Add(2)

	var totalTasks int
	var tasks []domain.Task
	var errCount, errTasks error

	// Goroutine 1: Hitung total data (Count) secara paralel
	go func() {
		defer wg.Done()
		countQuery := "SELECT COUNT(*) FROM tasks WHERE 1=1"
		args := []interface{}{}
		argIdx := 1

		if status != "" {
			countQuery += fmt.Sprintf(" AND status = $%d", argIdx)
			args = append(args, status)
			argIdx++
		}

		if search != "" {
			countQuery += fmt.Sprintf(" AND (title ILIKE $%d OR description ILIKE $%d)", argIdx, argIdx)
			args = append(args, "%"+search+"%")
			argIdx++
		}

		errCount = r.db.QueryRow(countQuery, args...).Scan(&totalTasks)
	}()

	// Goroutine 2: Ambil baris data (List items) secara paralel
	go func() {
		defer wg.Done()
		query := "SELECT id, title, COALESCE(description, ''), status, due_date FROM tasks WHERE 1=1"
		args := []interface{}{}
		argIdx := 1

		if status != "" {
			query += fmt.Sprintf(" AND status = $%d", argIdx)
			args = append(args, status)
			argIdx++
		}

		if search != "" {
			query += fmt.Sprintf(" AND (title ILIKE $%d OR description ILIKE $%d)", argIdx, argIdx)
			args = append(args, "%"+search+"%")
			argIdx++
		}

		query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIdx, argIdx+1)
		args = append(args, limit, offset)

		rows, err := r.db.Query(query, args...)
		if err != nil {
			errTasks = err
			return
		}
		defer rows.Close()

		for rows.Next() {
			var t domain.Task
			var dueDate time.Time
			if err := rows.Scan(&t.ID, &t.Title, &t.Description, &t.Status, &dueDate); err != nil {
				errTasks = err
				return
			}
			t.DueDate = dueDate.Format("2006-01-02")
			tasks = append(tasks, t)
		}
	}()

	// Tunggu kedua Goroutine selesai bersamaan
	wg.Wait()

	if errCount != nil {
		return nil, fmt.Errorf("gagal menghitung total tasks: %w", errCount)
	}
	if errTasks != nil {
		return nil, fmt.Errorf("gagal mengambil data tasks: %w", errTasks)
	}

	totalPages := 0
	if totalTasks > 0 {
		totalPages = int(math.Ceil(float64(totalTasks) / float64(limit)))
	}

	if tasks == nil {
		tasks = []domain.Task{}
	}

	return &domain.TaskListResponse{
		Tasks: tasks,
		Pagination: domain.Pagination{
			CurrentPage: page,
			TotalPages:  totalPages,
			TotalTasks:  totalTasks,
		},
	}, nil
}

// 3. Get Task By ID dari PostgreSQL
func (r *taskRepository) GetByID(id string) (*domain.Task, error) {
	query := `SELECT id, title, COALESCE(description, ''), status, due_date FROM tasks WHERE id = $1`
	var t domain.Task
	var dueDate time.Time

	err := r.db.QueryRow(query, id).Scan(&t.ID, &t.Title, &t.Description, &t.Status, &dueDate)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	t.DueDate = dueDate.Format("2006-01-02")
	return &t, nil
}

// 4. Update Task di PostgreSQL
func (r *taskRepository) Update(id string, payload domain.UpdateTaskPayload) (*domain.Task, error) {
	query := `
		UPDATE tasks 
		SET title = $1, description = $2, status = $3, due_date = $4, updated_at = $5 
		WHERE id = $6 
		RETURNING id, title, COALESCE(description, ''), status, due_date`

	var t domain.Task
	var dueDate time.Time

	err := r.db.QueryRow(query, payload.Title, payload.Description, payload.Status, payload.DueDate, time.Now(), id).
		Scan(&t.ID, &t.Title, &t.Description, &t.Status, &dueDate)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	t.DueDate = dueDate.Format("2006-01-02")
	return &t, nil
}

// 5. Delete Task dari PostgreSQL
func (r *taskRepository) Delete(id string) (bool, error) {
	query := `DELETE FROM tasks WHERE id = $1`
	res, err := r.db.Exec(query, id)
	if err != nil {
		return false, err
	}

	rowsAffected, _ := res.RowsAffected()
	return rowsAffected > 0, nil
}