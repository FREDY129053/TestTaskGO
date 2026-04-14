package handlers

import (
	"time"

	taskdomain "example.com/taskservice/internal/domain/task"
)

type taskMutationDTO struct {
	Title       string                 `json:"title"`
	Description string                 `json:"description"`
	Status      taskdomain.Status      `json:"status"`
	DueAt       *time.Time             `json:"due_at,omitempty"`
	Recurrence  *recurrenceMutationDTO `json:"recurrence,omitempty"`
}

type recurrenceMutationDTO struct {
	Type       string              `json:"type"`
	Interval   *int                `json:"interval,omitempty"`
	DayOfMonth *int                `json:"day_of_month,omitempty"`
	StartAt    *time.Time          `json:"start_at,omitempty"`
	Dates      []recurrenceDateDTO `json:"dates,omitempty"`
}

type recurrenceDateDTO struct {
	RunAt time.Time `json:"run_at"`
}

type recurrenceResponseDTO struct {
	Type       string    `json:"type"`
	Interval   *int      `json:"interval,omitempty"`
	DayOfMonth *int      `json:"day_of_month,omitempty"`
	StartAt    time.Time `json:"start_at"`
}

type taskDTO struct {
	ID              int64                  `json:"id"`
	Title           string                 `json:"title"`
	Description     string                 `json:"description"`
	Status          taskdomain.Status      `json:"status"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
	DueAt           *time.Time             `json:"due_at,omitempty"`
	Recurrence      *recurrenceResponseDTO `json:"recurrence,omitempty"`
	RecurrenceDates []recurrenceDateDTO    `json:"recurrence_dates,omitempty"`
}

func newTaskDTO(task *taskdomain.Task) taskDTO {
	var rec *recurrenceResponseDTO
	if task.Recurrence != nil {
		rec = &recurrenceResponseDTO{
			Type:       task.Recurrence.Type,
			Interval:   task.Recurrence.Interval,
			DayOfMonth: task.Recurrence.DayOfMonth,
			StartAt:    task.Recurrence.StartAt,
		}
	}

	dates := make([]recurrenceDateDTO, 0, len(task.RecurrenceDates))
	for _, d := range task.RecurrenceDates {
		dates = append(dates, recurrenceDateDTO{RunAt: d.RunAt})
	}

	return taskDTO{
		ID:              task.ID,
		Title:           task.Title,
		Description:     task.Description,
		Status:          task.Status,
		CreatedAt:       task.CreatedAt,
		UpdatedAt:       task.UpdatedAt,
		DueAt:           task.DueAt,
		Recurrence:      rec,
		RecurrenceDates: dates,
	}
}
