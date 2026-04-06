package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gorilla/mux"

	taskdomain "example.com/taskservice/internal/domain/task"
	taskusecase "example.com/taskservice/internal/usecase/task"
)

type usecaseMock struct {
	createFn  func(ctx context.Context, input taskusecase.CreateInput) (*taskdomain.Task, error)
	getByIDFn func(ctx context.Context, id int64) (*taskdomain.Task, error)
	updateFn  func(ctx context.Context, id int64, input taskusecase.UpdateInput) (*taskdomain.Task, error)
	deleteFn  func(ctx context.Context, id int64) error
	listFn    func(ctx context.Context) ([]taskdomain.Task, error)
}

func (m *usecaseMock) Create(ctx context.Context, input taskusecase.CreateInput) (*taskdomain.Task, error) {
	if m.createFn != nil {
		return m.createFn(ctx, input)
	}
	return nil, nil
}

func (m *usecaseMock) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, nil
}

func (m *usecaseMock) Update(ctx context.Context, id int64, input taskusecase.UpdateInput) (*taskdomain.Task, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, id, input)
	}
	return nil, nil
}

func (m *usecaseMock) Delete(ctx context.Context, id int64) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

func (m *usecaseMock) List(ctx context.Context) ([]taskdomain.Task, error) {
	if m.listFn != nil {
		return m.listFn(ctx)
	}
	return nil, nil
}

func TestTaskHandlerCreate_Success(t *testing.T) {
	mockUC := &usecaseMock{
		createFn: func(ctx context.Context, input taskusecase.CreateInput) (*taskdomain.Task, error) {
			if input.Title != "Daily calls" {
				t.Fatalf("unexpected title: %q", input.Title)
			}
			if input.Recurrence == nil {
				t.Fatal("expected recurrence, got nil")
			}
			if input.Recurrence.Type != taskdomain.RecurrenceDaily {
				t.Fatalf("unexpected recurrence type: %q", input.Recurrence.Type)
			}
			if input.Recurrence.EveryNDays == nil || *input.Recurrence.EveryNDays != 2 {
				t.Fatal("expected every_n_days = 2")
			}

			return &taskdomain.Task{
				ID:          1,
				Title:       input.Title,
				Description: input.Description,
				Status:      input.Status,
				Recurrence:  input.Recurrence,
				CreatedAt:   time.Date(2026, 4, 6, 12, 0, 0, 0, time.UTC),
				UpdatedAt:   time.Date(2026, 4, 6, 12, 0, 0, 0, time.UTC),
			}, nil
		},
	}

	handler := NewTaskHandler(mockUC)

	body := []byte(`{
		"title":"Daily calls",
		"description":"Call patients",
		"status":"new",
		"recurrence":{
			"type":"daily",
			"every_n_days":2
		}
	}`)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusCreated, rec.Code, rec.Body.String())
	}

	var resp map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp["title"] != "Daily calls" {
		t.Fatalf("unexpected title in response: %v", resp["title"])
	}
}

func TestTaskHandlerCreate_InvalidJSON(t *testing.T) {
	handler := NewTaskHandler(&usecaseMock{})

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewBufferString(`{"title":`))
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestTaskHandlerCreate_InvalidRecurrenceDate(t *testing.T) {
	handler := NewTaskHandler(&usecaseMock{})

	body := []byte(`{
		"title":"Inventory",
		"description":"Check equipment",
		"status":"new",
		"recurrence":{
			"type":"specific_dates",
			"dates":["2026-04-10","bad-date"]
		}
	}`)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusBadRequest, rec.Code, rec.Body.String())
	}
}

func TestTaskHandlerGetByID_NotFound(t *testing.T) {
	mockUC := &usecaseMock{
		getByIDFn: func(ctx context.Context, id int64) (*taskdomain.Task, error) {
			return nil, taskdomain.ErrNotFound
		},
	}

	handler := NewTaskHandler(mockUC)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/tasks/10", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "10"})
	rec := httptest.NewRecorder()

	handler.GetByID(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestTaskHandlerUpdate_Success(t *testing.T) {
	mockUC := &usecaseMock{
		updateFn: func(ctx context.Context, id int64, input taskusecase.UpdateInput) (*taskdomain.Task, error) {
			if id != 7 {
				t.Fatalf("unexpected id: %d", id)
			}
			if input.Recurrence == nil {
				t.Fatal("expected recurrence, got nil")
			}
			if input.Recurrence.Type != taskdomain.RecurrenceMonthly {
				t.Fatalf("unexpected recurrence type: %q", input.Recurrence.Type)
			}
			if input.Recurrence.DayOfMonth == nil || *input.Recurrence.DayOfMonth != 10 {
				t.Fatal("expected day_of_month = 10")
			}

			return &taskdomain.Task{
				ID:          id,
				Title:       input.Title,
				Description: input.Description,
				Status:      input.Status,
				Recurrence:  input.Recurrence,
				CreatedAt:   time.Date(2026, 4, 1, 10, 0, 0, 0, time.UTC),
				UpdatedAt:   time.Date(2026, 4, 6, 10, 0, 0, 0, time.UTC),
			}, nil
		},
	}

	handler := NewTaskHandler(mockUC)

	body := []byte(`{
		"title":"Monthly report",
		"description":"Prepare monthly docs",
		"status":"in_progress",
		"recurrence":{
			"type":"monthly",
			"day_of_month":10
		}
	}`)

	req := httptest.NewRequest(http.MethodPut, "/api/v1/tasks/7", bytes.NewReader(body))
	req = mux.SetURLVars(req, map[string]string{"id": "7"})
	rec := httptest.NewRecorder()

	handler.Update(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d, body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
}

func TestTaskHandlerDelete_NotFound(t *testing.T) {
	mockUC := &usecaseMock{
		deleteFn: func(ctx context.Context, id int64) error {
			return taskdomain.ErrNotFound
		},
	}

	handler := NewTaskHandler(mockUC)

	req := httptest.NewRequest(http.MethodDelete, "/api/v1/tasks/99", nil)
	req = mux.SetURLVars(req, map[string]string{"id": "99"})
	rec := httptest.NewRecorder()

	handler.Delete(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestTaskHandlerCreate_InvalidUsecaseInput(t *testing.T) {
	mockUC := &usecaseMock{
		createFn: func(ctx context.Context, input taskusecase.CreateInput) (*taskdomain.Task, error) {
			return nil, taskusecase.ErrInvalidInput
		},
	}

	handler := NewTaskHandler(mockUC)

	body := []byte(`{
		"title":"Bad task",
		"description":"desc",
		"status":"new"
	}`)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
}

func TestTaskHandlerWriteUsecaseError_Default500(t *testing.T) {
	mockUC := &usecaseMock{
		createFn: func(ctx context.Context, input taskusecase.CreateInput) (*taskdomain.Task, error) {
			return nil, errors.New("db is down")
		},
	}

	handler := NewTaskHandler(mockUC)

	body := []byte(`{
		"title":"Task",
		"description":"desc",
		"status":"new"
	}`)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewReader(body))
	rec := httptest.NewRecorder()

	handler.Create(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
}
