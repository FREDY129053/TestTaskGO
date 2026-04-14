package postgres

import (
	"context"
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
	// Transaction start
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Create rule and get it's ID
	var ruleID *int64
	if task.Recurrence != nil {
		const insertRule = `
			INSERT INTO recurrence_rules (type, interval, day_of_month, start_at, next_run_at, is_active, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			RETURNING id
		`
		now := time.Now().UTC()
		var id int64

		if err := tx.QueryRow(ctx, insertRule,
			task.Recurrence.Type,
			task.Recurrence.Interval,
			task.Recurrence.DayOfMonth,
			task.Recurrence.StartAt,
			task.Recurrence.StartAt,
			true,
			now,
			now,
		).Scan(&id); err != nil {
			return nil, err
		}

		ruleID = &id

		// Insert dates of rule
		if len(task.RecurrenceDates) > 0 {
			const insertDate = `INSERT INTO recurrence_rule_dates (rule_id, run_at) VALUES ($1, $2)`
			for _, date := range task.RecurrenceDates {
				if _, err := tx.Exec(ctx, insertDate, id, date.RunAt); err != nil {
					return nil, err
				}
			}
		}
	}

	const query = `
		INSERT INTO tasks (title, description, status, created_at, updated_at, due_at, recurrence_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, title, description, status, created_at, updated_at, due_at, recurrence_id
	`

	// Insert task
	row := tx.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.CreatedAt, task.UpdatedAt, task.DueAt, ruleID)
	created, err := scanTask(row)
	if err != nil {
		return nil, err
	}

	// Insert TaskID into rules
	if ruleID != nil {
		const updateRule = `UPDATE recurrence_rules SET task_id = $1 WHERE id = $2`
		if _, err := tx.Exec(ctx, updateRule, created.ID, *ruleID); err != nil {
			return nil, err
		}
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return created, nil
}

func (r *Repository) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	const query = `
		SELECT id, title, description, status, created_at, updated_at, due_at, recurrence_id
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

	if found.RecurrenceID != nil {
		rec, dates, err := r.loadRecurrence(ctx, *found.RecurrenceID)
		if err != nil {
			return nil, err
		}
		found.Recurrence = rec
		found.RecurrenceDates = dates
	}

	return found, nil
}

func (r *Repository) Update(ctx context.Context, task *taskdomain.Task) (*taskdomain.Task, error) {
	const query = `
		UPDATE tasks
		SET title = $1,
			description = $2,
			status = $3,
			updated_at = $4,
			due_at = $5,
			recurrence_id = $6
		WHERE id = $7
		RETURNING id, title, description, status, created_at, updated_at, due_at, recurrence_id
	`

	row := r.pool.QueryRow(ctx, query, task.Title, task.Description, task.Status, task.UpdatedAt, task.DueAt, task.RecurrenceID, task.ID)
	updated, err := scanTask(row)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, taskdomain.ErrNotFound
		}

		return nil, err
	}

	if updated.RecurrenceID != nil {
		rec, dates, err := r.loadRecurrence(ctx, *updated.RecurrenceID)
		if err != nil {
			return nil, err
		}
		updated.Recurrence = rec
		updated.RecurrenceDates = dates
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
		SELECT id, title, description, status, created_at, updated_at, due_at, recurrence_id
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

		if task.RecurrenceID != nil {
			rec, dates, err := r.loadRecurrence(ctx, *task.RecurrenceID)
			if err != nil {
				return nil, err
			}
			task.Recurrence = rec
			task.RecurrenceDates = dates
		}

		tasks = append(tasks, *task)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

func (r *Repository) loadRecurrence(ctx context.Context, id int64) (*taskdomain.RecurrenceRuleWrapper, []taskdomain.RecurrenceDateWrapper, error) {
	const qRule = `
		SELECT id, task_id, type, interval, day_of_month, start_at, next_run_at, is_active, created_at, updated_at
		FROM recurrence_rules
		WHERE id = $1
	`

	var (
		rw          taskdomain.RecurrenceRuleWrapper
		intervalVal *int
		dayVal      *int
		typeStr     string
		taskID      *int64
		nextRun     *time.Time
		isActive    bool
		created     time.Time
		updated     time.Time
		ruleID      int64
	)

	row := r.pool.QueryRow(ctx, qRule, id)
	if err := row.Scan(&ruleID, &taskID, &typeStr, &intervalVal, &dayVal, &rw.StartAt, &nextRun, &isActive, &created, &updated); err != nil {
		return nil, nil, err
	}

	rw.Type = typeStr
	rw.Interval = intervalVal
	rw.DayOfMonth = dayVal

	// load dates
	const qDates = `SELECT id, rule_id, run_at FROM recurrence_rule_dates WHERE rule_id = $1 ORDER BY run_at`
	rows, err := r.pool.Query(ctx, qDates, id)
	if err != nil {
		return &rw, nil, err
	}
	defer rows.Close()

	dates := make([]taskdomain.RecurrenceDateWrapper, 0)
	for rows.Next() {
		var rid int64
		var ruleid int64
		var runAt time.Time
		if err := rows.Scan(&rid, &ruleid, &runAt); err != nil {
			return &rw, nil, err
		}
		dates = append(dates, taskdomain.RecurrenceDateWrapper{RunAt: runAt})
	}

	if err := rows.Err(); err != nil {
		return &rw, nil, err
	}

	return &rw, dates, nil
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (*taskdomain.Task, error) {
	var (
		task   taskdomain.Task
		status string
		dueAt  *time.Time
		recID  *int64
	)

	if err := scanner.Scan(
		&task.ID,
		&task.Title,
		&task.Description,
		&status,
		&task.CreatedAt,
		&task.UpdatedAt,
		&dueAt,
		&recID,
	); err != nil {
		return nil, err
	}

	task.Status = taskdomain.Status(status)
	task.DueAt = dueAt
	task.RecurrenceID = recID

	return &task, nil
}
