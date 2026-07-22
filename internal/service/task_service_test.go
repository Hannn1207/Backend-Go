package service

import (
	"testing"

	"backend/internal/domain"
)

type fakeTaskRepository struct {
	created *domain.Task
	err     error
}

func (f *fakeTaskRepository) Create(payload domain.CreateTaskPayload) (*domain.Task, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.created = &domain.Task{ID: "1", Title: payload.Title, Status: payload.Status, DueDate: payload.DueDate}
	return f.created, nil
}

func (f *fakeTaskRepository) GetAll(status string, page, limit int, search string) (*domain.TaskListResponse, error) {
	return &domain.TaskListResponse{}, nil
}

func (f *fakeTaskRepository) GetByID(id string) (*domain.Task, error) {
	return &domain.Task{ID: id}, nil
}

func (f *fakeTaskRepository) Update(id string, payload domain.UpdateTaskPayload) (*domain.Task, error) {
	return &domain.Task{ID: id, Title: payload.Title, Status: payload.Status, DueDate: payload.DueDate}, nil
}

func (f *fakeTaskRepository) Delete(id string) (bool, error) {
	return true, nil
}

func TestTaskService_CreateTask_RejectsPastDueDate(t *testing.T) {
	repo := &fakeTaskRepository{}
	svc := NewTaskService(repo)

	_, err := svc.CreateTask(domain.CreateTaskPayload{
		Title:       "Study",
		Description: "Go test",
		Status:      domain.StatusPending,
		DueDate:     "2000-01-01",
	})

	if err == nil {
		t.Fatal("expected validation error for past due date")
	}
}

func TestTaskService_CreateTask_AllowsValidDueDate(t *testing.T) {
	repo := &fakeTaskRepository{}
	svc := NewTaskService(repo)

	task, err := svc.CreateTask(domain.CreateTaskPayload{
		Title:       "Study",
		Description: "Go test",
		Status:      domain.StatusPending,
		DueDate:     "2099-01-01",
	})
	if err != nil {
		t.Fatalf("expected valid task, got error: %v", err)
	}
	if task == nil || task.Title != "Study" {
		t.Fatalf("expected created task with title Study")
	}
}
