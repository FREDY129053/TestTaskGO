package task

import "time"

type Status string

const (
	StatusNew        Status = "new"
	StatusInProgress Status = "in_progress"
	StatusDone       Status = "done"
)

type Task struct {
	ID              int64                   `json:"id"`
	Title           string                  `json:"title"`
	Description     string                  `json:"description"`
	Status          Status                  `json:"status"`
	CreatedAt       time.Time               `json:"created_at"`
	UpdatedAt       time.Time               `json:"updated_at"`
	DueAt           *time.Time              `json:"due_at,omitempty"`
	RecurrenceID    *int64                  `json:"recurrence_id,omitempty"`
	Recurrence      *RecurrenceRuleWrapper  `json:"recurrence,omitempty"`
	RecurrenceDates []RecurrenceDateWrapper `json:"recurrence_dates,omitempty"`
}

func (s Status) Valid() bool {
	switch s {
	case StatusNew, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}

type RecurrenceRuleWrapper struct {
	Type       string    `json:"type"`
	Interval   *int      `json:"interval,omitempty"`
	DayOfMonth *int      `json:"day_of_month,omitempty"`
	StartAt    time.Time `json:"start_at"`
}

type RecurrenceDateWrapper struct {
	RunAt time.Time `json:"run_at"`
}
