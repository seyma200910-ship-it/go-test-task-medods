package task

import (
	"context"
	"errors"
	"testing"
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type repoMock struct {
	createFn  func(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	getByIDFn func(ctx context.Context, id int64) (*taskdomain.Task, error)
	updateFn  func(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error)
	deleteFn  func(ctx context.Context, id int64) error
	listFn    func(ctx context.Context) ([]taskdomain.Task, error)
}

func (m *repoMock) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	if m.createFn != nil {
		return m.createFn(ctx, task)
	}
	return nil, nil
}

func (m *repoMock) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if m.getByIDFn != nil {
		return m.getByIDFn(ctx, id)
	}
	return nil, nil
}

func (m *repoMock) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, task)
	}
	return nil, nil
}

func (m *repoMock) Delete(ctx context.Context, id int64) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, id)
	}
	return nil
}

func (m *repoMock) List(ctx context.Context) ([]taskdomain.Task, error) {
	if m.listFn != nil {
		return m.listFn(ctx)
	}
	return nil, nil
}

func intPtr(v int) *int {
	return &v
}

func mustDate(t *testing.T, raw string) time.Time {
	t.Helper()

	d, err := time.Parse("2006-01-02", raw)
	if err != nil {
		t.Fatalf("failed to parse date %q: %v", raw, err)
	}

	return d
}

func TestServiceCreate_Success(t *testing.T) {
	fixedNow := time.Date(2026, 4, 6, 12, 0, 0, 0, time.UTC)

	repo := &repoMock{
		createFn: func(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
			if task.Title != "Daily calls" {
				t.Fatalf("unexpected title: %q", task.Title)
			}
			if task.Description != "Call patients" {
				t.Fatalf("unexpected description: %q", task.Description)
			}
			if task.Status != taskdomain.StatusNew {
				t.Fatalf("unexpected status: %q", task.Status)
			}
			if task.Recurrence == nil {
				t.Fatal("expected recurrence, got nil")
			}
			if task.Recurrence.Type != taskdomain.RecurrenceDaily {
				t.Fatalf("unexpected recurrence type: %q", task.Recurrence.Type)
			}
			if task.Recurrence.EveryNDays == nil || *task.Recurrence.EveryNDays != 2 {
				t.Fatal("expected every_n_days = 2")
			}
			if !task.CreatedAt.Equal(fixedNow) {
				t.Fatalf("unexpected created_at: %v", task.CreatedAt)
			}
			if !task.UpdatedAt.Equal(fixedNow) {
				t.Fatalf("unexpected updated_at: %v", task.UpdatedAt)
			}

			return &taskdomain.Task{
				ID:          1,
				Title:       task.Title,
				Description: task.Description,
				Status:      task.Status,
				Recurrence:  task.Recurrence,
				CreatedAt:   task.CreatedAt,
				UpdatedAt:   task.UpdatedAt,
			}, nil
		},
	}

	svc := NewService(repo)
	svc.now = func() time.Time { return fixedNow }

	got, err := svc.Create(context.Background(), CreateInput{
		Title:       "  Daily calls  ",
		Description: "  Call patients  ",
		Status:      taskdomain.StatusNew,
		Recurrence: &taskdomain.Recurrence{
			Type:       taskdomain.RecurrenceDaily,
			EveryNDays: intPtr(2),
		},
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	if got == nil {
		t.Fatal("expected task, got nil")
	}
	if got.ID != 1 {
		t.Fatalf("unexpected id: %d", got.ID)
	}
}

func TestServiceCreate_DefaultStatusNew(t *testing.T) {
	repo := &repoMock{
		createFn: func(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
			if task.Status != taskdomain.StatusNew {
				t.Fatalf("expected default status new, got %q", task.Status)
			}
			return task, nil
		},
	}

	svc := NewService(repo)

	_, err := svc.Create(context.Background(), CreateInput{
		Title:       "Task without status",
		Description: "desc",
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
}

func TestServiceCreate_EmptyTitle(t *testing.T) {
	svc := NewService(&repoMock{})

	_, err := svc.Create(context.Background(), CreateInput{
		Title: "",
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestServiceCreate_InvalidStatus(t *testing.T) {
	svc := NewService(&repoMock{})

	_, err := svc.Create(context.Background(), CreateInput{
		Title:  "Task",
		Status: taskdomain.Status("bad_status"),
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestServiceCreate_InvalidRecurrence(t *testing.T) {
	svc := NewService(&repoMock{})

	_, err := svc.Create(context.Background(), CreateInput{
		Title: "Task",
		Recurrence: &taskdomain.Recurrence{
			Type: taskdomain.RecurrenceMonthly,
		},
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestServiceUpdate_Success(t *testing.T) {
	fixedNow := time.Date(2026, 4, 6, 15, 0, 0, 0, time.UTC)

	repo := &repoMock{
		updateFn: func(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
			if task.ID != 42 {
				t.Fatalf("unexpected id: %d", task.ID)
			}
			if task.Title != "Monthly report" {
				t.Fatalf("unexpected title: %q", task.Title)
			}
			if task.Recurrence == nil {
				t.Fatal("expected recurrence, got nil")
			}
			if task.Recurrence.Type != taskdomain.RecurrenceMonthly {
				t.Fatalf("unexpected recurrence type: %q", task.Recurrence.Type)
			}
			if task.Recurrence.DayOfMonth == nil || *task.Recurrence.DayOfMonth != 10 {
				t.Fatal("expected day_of_month = 10")
			}
			if !task.UpdatedAt.Equal(fixedNow) {
				t.Fatalf("unexpected updated_at: %v", task.UpdatedAt)
			}

			return &taskdomain.Task{
				ID:          task.ID,
				Title:       task.Title,
				Description: task.Description,
				Status:      task.Status,
				Recurrence:  task.Recurrence,
				CreatedAt:   fixedNow.Add(-time.Hour),
				UpdatedAt:   task.UpdatedAt,
			}, nil
		},
	}

	svc := NewService(repo)
	svc.now = func() time.Time { return fixedNow }

	got, err := svc.Update(context.Background(), 42, UpdateInput{
		Title:       "  Monthly report  ",
		Description: "  Prepare docs  ",
		Status:      taskdomain.StatusInProgress,
		Recurrence: &taskdomain.Recurrence{
			Type:       taskdomain.RecurrenceMonthly,
			DayOfMonth: intPtr(10),
		},
	})
	if err != nil {
		t.Fatalf("Update returned error: %v", err)
	}

	if got == nil {
		t.Fatal("expected task, got nil")
	}
	if got.ID != 42 {
		t.Fatalf("unexpected id: %d", got.ID)
	}
}

func TestServiceUpdate_InvalidID(t *testing.T) {
	svc := NewService(&repoMock{})

	_, err := svc.Update(context.Background(), 0, UpdateInput{
		Title:  "Task",
		Status: taskdomain.StatusNew,
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestServiceUpdate_InvalidRecurrence(t *testing.T) {
	svc := NewService(&repoMock{})

	_, err := svc.Update(context.Background(), 1, UpdateInput{
		Title:  "Task",
		Status: taskdomain.StatusNew,
		Recurrence: &taskdomain.Recurrence{
			Type:       taskdomain.RecurrenceSpecificDates,
			EveryNDays: intPtr(2),
			Dates: []time.Time{
				mustDate(t, "2026-04-10"),
			},
		},
	})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestServiceGetByID_InvalidID(t *testing.T) {
	svc := NewService(&repoMock{})

	_, err := svc.GetByID(context.Background(), -1)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}

func TestServiceDelete_InvalidID(t *testing.T) {
	svc := NewService(&repoMock{})

	err := svc.Delete(context.Background(), -1)
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if !errors.Is(err, ErrInvalidInput) {
		t.Fatalf("expected ErrInvalidInput, got %v", err)
	}
}
