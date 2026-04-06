package task

import (
	"testing"
	"time"
)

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

func TestRecurrenceValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   *Recurrence
		wantErr bool
	}{
		{
			name:    "nil recurrence is valid",
			input:   nil,
			wantErr: false,
		},
		{
			name: "none without extra fields is valid",
			input: &Recurrence{
				Type: RecurrenceNone,
			},
			wantErr: false,
		},
		{
			name: "none with extra fields is invalid",
			input: &Recurrence{
				Type:       RecurrenceNone,
				EveryNDays: intPtr(2),
			},
			wantErr: true,
		},
		{
			name: "daily with every_n_days is valid",
			input: &Recurrence{
				Type:       RecurrenceDaily,
				EveryNDays: intPtr(2),
			},
			wantErr: false,
		},
		{
			name: "daily without every_n_days is invalid",
			input: &Recurrence{
				Type: RecurrenceDaily,
			},
			wantErr: true,
		},
		{
			name: "daily with zero every_n_days is invalid",
			input: &Recurrence{
				Type:       RecurrenceDaily,
				EveryNDays: intPtr(0),
			},
			wantErr: true,
		},
		{
			name: "daily with day_of_month is invalid",
			input: &Recurrence{
				Type:       RecurrenceDaily,
				EveryNDays: intPtr(2),
				DayOfMonth: intPtr(10),
			},
			wantErr: true,
		},
		{
			name: "monthly with day_of_month is valid",
			input: &Recurrence{
				Type:       RecurrenceMonthly,
				DayOfMonth: intPtr(15),
			},
			wantErr: false,
		},
		{
			name: "monthly without day_of_month is invalid",
			input: &Recurrence{
				Type: RecurrenceMonthly,
			},
			wantErr: true,
		},
		{
			name: "monthly with day_of_month less than 1 is invalid",
			input: &Recurrence{
				Type:       RecurrenceMonthly,
				DayOfMonth: intPtr(0),
			},
			wantErr: true,
		},
		{
			name: "monthly with day_of_month greater than 30 is invalid",
			input: &Recurrence{
				Type:       RecurrenceMonthly,
				DayOfMonth: intPtr(31),
			},
			wantErr: true,
		},
		{
			name: "monthly with every_n_days is invalid",
			input: &Recurrence{
				Type:       RecurrenceMonthly,
				DayOfMonth: intPtr(10),
				EveryNDays: intPtr(2),
			},
			wantErr: true,
		},
		{
			name: "specific_dates with dates is valid",
			input: &Recurrence{
				Type: RecurrenceSpecificDates,
				Dates: []time.Time{
					mustDate(t, "2026-04-10"),
					mustDate(t, "2026-04-15"),
				},
			},
			wantErr: false,
		},
		{
			name: "specific_dates without dates is invalid",
			input: &Recurrence{
				Type: RecurrenceSpecificDates,
			},
			wantErr: true,
		},
		{
			name: "specific_dates with every_n_days is invalid",
			input: &Recurrence{
				Type:       RecurrenceSpecificDates,
				EveryNDays: intPtr(2),
				Dates: []time.Time{
					mustDate(t, "2026-04-10"),
				},
			},
			wantErr: true,
		},
		{
			name: "even_days without extra fields is valid",
			input: &Recurrence{
				Type: RecurrenceEvenDays,
			},
			wantErr: false,
		},
		{
			name: "even_days with extra fields is invalid",
			input: &Recurrence{
				Type:       RecurrenceEvenDays,
				DayOfMonth: intPtr(2),
			},
			wantErr: true,
		},
		{
			name: "odd_days without extra fields is valid",
			input: &Recurrence{
				Type: RecurrenceOddDays,
			},
			wantErr: false,
		},
		{
			name: "odd_days with extra fields is invalid",
			input: &Recurrence{
				Type:       RecurrenceOddDays,
				EveryNDays: intPtr(3),
			},
			wantErr: true,
		},
		{
			name: "unknown type is invalid",
			input: &Recurrence{
				Type: "weekly",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.input.Validate()
			if tt.wantErr && err == nil {
				t.Fatalf("expected error, got nil")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("expected no error, got %v", err)
			}
		})
	}
}
