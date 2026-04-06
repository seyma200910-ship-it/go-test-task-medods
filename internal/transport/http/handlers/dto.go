package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
}

type taskDTO struct {
	ID          int64             `json:"id"`
	Title       string            `json:"title"`
	Description string            `json:"description"`
	Status      taskdomain.Status `json:"status"`
	Recurrence  *recurrenceDTO    `json:"recurrence,omitempty"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	return taskDTO{
		ID:          task.ID,
		Title:       task.Title,
		Description: task.Description,
		Status:      task.Status,
		Recurrence:  mapRecurrenceToDTO(task.Recurrence),
		CreatedAt:   task.CreatedAt,
		UpdatedAt:   task.UpdatedAt,
	}
}

type recurrenceDTO struct {
	Type       string   `json:"type"`
	EveryNDays *int     `json:"every_n_days,omitempty"`
	DayOfMonth *int     `json:"day_of_month,omitempty"`
	Dates      []string `json:"dates,omitempty"`
}

func mapRecurrenceToDTO(r *taskdomain.Recurrence) *recurrenceDTO {
	if r == nil {
		return nil
	}

	var dates []string
	for _, d := range r.Dates {
		dates = append(dates, d.Format("2006-01-02"))
	}

	return &recurrenceDTO{
		Type:       string(r.Type),
		EveryNDays: r.EveryNDays,
		DayOfMonth: r.DayOfMonth,
		Dates:      dates,
	}
}

func mapRecurrenceToDomain(dto *recurrenceDTO) (*taskdomain.Recurrence, error) {
	if dto == nil {
		return nil, nil
	}

	var dates []time.Time
	for _, d := range dto.Dates {
		parsed, err := time.Parse("2006-01-02", d)
		if err != nil {
			return nil, err
		}
		dates = append(dates, parsed)
	}

	return &taskdomain.Recurrence{
		Type:       taskdomain.RecurrenceType(dto.Type),
		EveryNDays: dto.EveryNDays,
		DayOfMonth: dto.DayOfMonth,
		Dates:      dates,
	}, nil
}
