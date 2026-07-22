package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"backend/internal/domain"
	"backend/internal/repository"
	redisCache "backend/pkg/redis"
)

type TaskService interface {
	CreateTask(payload domain.CreateTaskPayload) (*domain.Task, error)
	GetTasks(status string, page, limit int, search string) (*domain.TaskListResponse, error)
	GetTaskByID(id string) (*domain.Task, error)
	UpdateTask(id string, payload domain.UpdateTaskPayload) (*domain.Task, error)
	DeleteTask(id string) (bool, error)
}

type taskService struct {
	repo  repository.TaskRepository
	cache redisCache.Cache
}

func NewTaskService(repo repository.TaskRepository) TaskService {
	return &taskService{repo: repo}
}

func NewTaskServiceWithCache(repo repository.TaskRepository, cache redisCache.Cache) TaskService {
	return &taskService{repo: repo, cache: cache}
}

func (s *taskService) CreateTask(payload domain.CreateTaskPayload) (*domain.Task, error) {
	if err := validateCreateTaskPayload(payload); err != nil {
		return nil, err
	}

	task, err := s.repo.Create(payload)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat task: %w", err)
	}

	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), "tasks:all")
	}

	return task, nil
}

func (s *taskService) GetTasks(status string, page, limit int, search string) (*domain.TaskListResponse, error) {
	page = normalizePage(page)
	limit = normalizeLimit(limit)

	if s.cache != nil {
		cacheKey := buildCacheKey(status, page, limit, search)
		if cached, err := s.cache.Get(context.Background(), cacheKey); err == nil && cached != "" {
			var res domain.TaskListResponse
			if err := json.Unmarshal([]byte(cached), &res); err == nil {
				return &res, nil
			}
		}
	}

	res, err := s.repo.GetAll(status, page, limit, search)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil daftar task: %w", err)
	}

	if s.cache != nil {
		if data, err := json.Marshal(res); err == nil {
			_ = s.cache.Set(context.Background(), buildCacheKey(status, page, limit, search), string(data), 5*time.Minute)
		}
	}

	return res, nil
}

func (s *taskService) GetTaskByID(id string) (*domain.Task, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id task tidak boleh kosong")
	}

	task, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil detail task: %w", err)
	}
	return task, nil
}

func (s *taskService) UpdateTask(id string, payload domain.UpdateTaskPayload) (*domain.Task, error) {
	if strings.TrimSpace(id) == "" {
		return nil, errors.New("id task tidak boleh kosong")
	}
	if err := validateUpdateTaskPayload(payload); err != nil {
		return nil, err
	}

	task, err := s.repo.Update(id, payload)
	if err != nil {
		return nil, fmt.Errorf("gagal memperbarui task: %w", err)
	}

	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), "tasks:all")
	}

	return task, nil
}

func (s *taskService) DeleteTask(id string) (bool, error) {
	if strings.TrimSpace(id) == "" {
		return false, errors.New("id task tidak boleh kosong")
	}

	deleted, err := s.repo.Delete(id)
	if err != nil {
		return false, fmt.Errorf("gagal menghapus task: %w", err)
	}

	if s.cache != nil {
		_ = s.cache.Delete(context.Background(), "tasks:all")
	}

	return deleted, nil
}

func validateCreateTaskPayload(payload domain.CreateTaskPayload) error {
	if strings.TrimSpace(payload.Title) == "" {
		return errors.New("title wajib diisi")
	}
	if payload.Status != domain.StatusPending && payload.Status != domain.StatusCompleted {
		return errors.New("status harus pending atau completed")
	}
	if _, err := parseDueDate(payload.DueDate); err != nil {
		return err
	}
	return nil
}

func validateUpdateTaskPayload(payload domain.UpdateTaskPayload) error {
	if strings.TrimSpace(payload.Title) == "" {
		return errors.New("title wajib diisi")
	}
	if payload.Status != domain.StatusPending && payload.Status != domain.StatusCompleted {
		return errors.New("status harus pending atau completed")
	}
	if _, err := parseDueDate(payload.DueDate); err != nil {
		return err
	}
	return nil
}

func parseDueDate(raw string) (time.Time, error) {
	if strings.TrimSpace(raw) == "" {
		return time.Time{}, errors.New("due_date wajib diisi")
	}

	parsed, err := time.Parse("2006-01-02", raw)
	if err != nil {
		return time.Time{}, errors.New("due_date harus format YYYY-MM-DD")
	}

	today := time.Now().UTC().Truncate(24 * time.Hour)
	if parsed.Before(today) {
		return time.Time{}, errors.New("due_date tidak boleh di masa lalu")
	}

	return parsed, nil
}

func normalizePage(page int) int {
	if page < 1 {
		return 1
	}
	return page
}

func normalizeLimit(limit int) int {
	if limit < 1 {
		return 10
	}
	if limit > 100 {
		return 100
	}
	return limit
}

func buildCacheKey(status string, page, limit int, search string) string {
	return fmt.Sprintf("tasks:all:%s:%d:%d:%s", status, page, limit, strings.ToLower(search))
}
