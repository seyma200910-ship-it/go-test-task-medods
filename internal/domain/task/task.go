package task

import (
	"fmt"
	"time"
)

type Status string
type RecurrenceType string

const (
	StatusNew               Status         = "new"
	StatusInProgress        Status         = "in_progress"
	StatusDone              Status         = "done"
	RecurrenceNone          RecurrenceType = "none"
	RecurrenceDaily         RecurrenceType = "daily"
	RecurrenceMonthly       RecurrenceType = "monthly"
	RecurrenceSpecificDates RecurrenceType = "specific_dates"
	RecurrenceEvenDays      RecurrenceType = "even_days"
	RecurrenceOddDays       RecurrenceType = "odd_days"
)

type Task struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Status      Status `json:"status"`
	Recurrence  *Recurrence
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

type Recurrence struct {
	Type       RecurrenceType
	EveryNDays *int
	DayOfMonth *int
	Dates      []time.Time
}

func (r *Recurrence) Validate() error {
	if r == nil {
		return nil
	}

	switch r.Type {
	case RecurrenceNone:
		if r.EveryNDays != nil || r.DayOfMonth != nil || len(r.Dates) > 0 {
			return fmt.Errorf("type none must not contain additional fields")
		}
		return nil

	case RecurrenceDaily:
		if r.EveryNDays == nil {
			return fmt.Errorf("every_n_days is required for daily recurrence")
		}
		if *r.EveryNDays < 1 {
			return fmt.Errorf("every_n_days must be greater than 0")
		}
		if r.DayOfMonth != nil || len(r.Dates) > 0 {
			return fmt.Errorf("daily recurrence must not contain day_of_month or dates")
		}
		return nil

	case RecurrenceMonthly:
		if r.DayOfMonth == nil {
			return fmt.Errorf("day_of_month is required for monthly recurrence")
		}
		if *r.DayOfMonth < 1 || *r.DayOfMonth > 30 {
			return fmt.Errorf("day_of_month must be between 1 and 30")
		}
		if r.EveryNDays != nil || len(r.Dates) > 0 {
			return fmt.Errorf("monthly recurrence must not contain every_n_days or dates")
		}
		return nil

	case RecurrenceSpecificDates:
		if len(r.Dates) == 0 {
			return fmt.Errorf("dates are required for specific_dates recurrence")
		}
		if r.EveryNDays != nil || r.DayOfMonth != nil {
			return fmt.Errorf("specific_dates recurrence must not contain every_n_days or day_of_month")
		}
		return nil

	case RecurrenceEvenDays, RecurrenceOddDays:
		if r.EveryNDays != nil || r.DayOfMonth != nil || len(r.Dates) > 0 {
			return fmt.Errorf("even_days or odd_days must not contain additional fields")
		}
		return nil

	default:
		return fmt.Errorf("unknown recurrence type: %s", r.Type)
	}
}
