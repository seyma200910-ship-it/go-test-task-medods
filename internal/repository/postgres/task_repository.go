package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Create(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		INSERT INTO tasks (
			title,
			description,
			status,
			recurrence_type,
			every_n_days,
			day_of_month,
			dates_json,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		RETURNING
			id,
			title,
			description,
			status,
			recurrence_type,
			every_n_days,
			day_of_month,
			dates_json,
			created_at,
			updated_at
	`

	recurrenceType, everyNDays, dayOfMonth, datesJSON, err := recurrenceToDB(task.Recurrence)
	if err != nil {
		return nil, err
	}

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		recurrenceType,
		everyNDays,
		dayOfMonth,
		datesJSON,
		task.CreatedAt,
		task.UpdatedAt,
	)

	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, created_at, updated_at
		FROM tasks
		WHERE id = $1
	`

	row := r.pool.QueryRow(ctx, query, id)
	found, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			recurrence_type = $4,
			every_n_days = $5,
			day_of_month = $6,
			dates_json = $7,
			updated_at = $8
		WHERE id = $9
		RETURNING
			id,
			title,
			description,
			status,
			recurrence_type,
			every_n_days,
			day_of_month,
			dates_json,
			created_at,
			updated_at
	`

	recurrenceType, everyNDays, dayOfMonth, datesJSON, err := recurrenceToDB(task.Recurrence)
	if err != nil {
		return nil, err
	}

	row := r.pool.QueryRow(
		ctx,
		query,
		task.Title,
		task.Description,
		task.Status,
		recurrenceType,
		everyNDays,
		dayOfMonth,
		datesJSON,
		task.UpdatedAt,
		task.ID,
	)

	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	return updated, nil
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	const query = `DELETE FROM tasks WHERE id = $1`

	result, err := r.pool.Exec(ctx, query, id)
	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return taskdomain.ErrNotFound
	}

	return nil
}

func (r *Repository) List(ctx context.Context) ([]taskdomain.Task, error) {
	const query = `
		SELECT
			id,
			title,
			description,
			status,
			recurrence_type,
			every_n_days,
			day_of_month,
			dates_json,
			created_at,
			updated_at
		FROM tasks
		ORDER BY id DESC
	`

	rows, err := r.pool.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]taskdomain.Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task           taskdomain.Task
		status         string
		recurrenceType *string
		everyNDays     *int
		dayOfMonth     *int
		datesJSON      []byte
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&recurrenceType,
		&everyNDays,
		&dayOfMonth,
		&datesJSON,
		&task.CreatedAt,
		&task.UpdatedAt,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)

	recurrence, err := scanRecurrence(recurrenceType, everyNDays, dayOfMonth, datesJSON)
	if err != nil {
		return nil, err
	}
	task.Recurrence = recurrence

	return &task, nil
}

func recurrenceToDB(r *taskdomain.Recurrence) (any, any, any, any, error) {
	if r == nil {
		return nil, nil, nil, nil, nil
	}

	var recurrenceType any = string(r.Type)
	var everyNDays any
	var dayOfMonth any
	var datesJSON any

	if r.EveryNDays != nil {
		everyNDays = *r.EveryNDays
	}

	if r.DayOfMonth != nil {
		dayOfMonth = *r.DayOfMonth
	}

	rawDates, err := recurrenceDatesToJSON(r.Dates)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	if rawDates != nil {
		datesJSON = rawDates
	}

	return recurrenceType, everyNDays, dayOfMonth, datesJSON, nil
}

func recurrenceDatesToJSON(dates []time.Time) ([]byte, error) {
	if len(dates) == 0 {
		return nil, nil
	}

	values := make([]string, 0, len(dates))
	for _, d := range dates {
		values = append(values, d.Format("2006-01-02"))
	}

	return json.Marshal(values)
}

func scanRecurrence(recurrenceType *string, everyNDays *int, dayOfMonth *int, datesJSON []byte) (*taskdomain.Recurrence, error) {
	if recurrenceType == nil && everyNDays == nil && dayOfMonth == nil && len(datesJSON) == 0 {
		return nil, nil
	}

	recurrence := &taskdomain.Recurrence{
		EveryNDays: everyNDays,
		DayOfMonth: dayOfMonth,
	}

	if recurrenceType != nil {
		recurrence.Type = taskdomain.RecurrenceType(*recurrenceType)
	}

	if len(datesJSON) > 0 {
		var rawDates []string
		if err := json.Unmarshal(datesJSON, &rawDates); err != nil {
			return nil, err
		}

		recurrence.Dates = make([]time.Time, 0, len(rawDates))
		for _, raw := range rawDates {
			parsed, err := time.Parse("2006-01-02", raw)
			if err != nil {
				return nil, err
			}
			recurrence.Dates = append(recurrence.Dates, parsed)
		}
	}

	return recurrence, nil
}
