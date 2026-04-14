package rule

import (
	"fmt"
	"time"
)

type RecurrenceType string

const (
	RecurrenceDaily        RecurrenceType = "daily"
	RecurrenceMonthly      RecurrenceType = "monthly"
	RecurrenceSpecificDate RecurrenceType = "specific_dates"
	RecurrenceEvenDays     RecurrenceType = "even_days"
	RecurrenceOddDays      RecurrenceType = "odd_days"
)

type RecurrenceRule struct {
	ID         int64          `json:"id"`
	TaskID     int64          `json:"task_id"`
	Type       RecurrenceType `json:"type"`
	Interval   *int           `json:"interval,omitempty"`
	DayOfMonth *int           `json:"day_of_month,omitempty"`
	StartAt    time.Time      `json:"start_at"`
	NextRunAt  time.Time      `json:"next_run_at"`
	IsActive   bool           `json:"is_active"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
}

type RecurrenceRuleDate struct {
	ID     int64     `json:"id"`
	RuleID int64     `json:"rule_id"`
	RunAt  time.Time `json:"run_at"`
}

func (r *RecurrenceRule) Valid() error {
	if r.TaskID < 0 {
		return fmt.Errorf("task_id must be positive")
	}

	if r.Type == "" {
		return fmt.Errorf("type is required")
	}

	if r.StartAt.IsZero() {
		return fmt.Errorf("start_at is required")
	}

	switch r.Type {
	case RecurrenceDaily:
		if r.Interval == nil {
			return fmt.Errorf("interval is required for daily recurrence")
		}

		if *r.Interval < 1 {
			return fmt.Errorf("interval must be >= 1")
		}
	case RecurrenceMonthly:
		if r.DayOfMonth == nil {
			return fmt.Errorf("day_of_month is required for monthly recurrence")
		}

		if *r.DayOfMonth < 1 || *r.DayOfMonth > 30 {
			return fmt.Errorf("day_of_month must be between 1 and 30")
		}
	case RecurrenceSpecificDate:
		return nil
	case RecurrenceEvenDays, RecurrenceOddDays:
		return nil
	default:
		return fmt.Errorf("unknown recurrence type: %s", r.Type)
	}

	return nil
}

func ValidateSpecificDates(dates []RecurrenceRuleDate) error {
	if len(dates) == 0 {
		return fmt.Errorf("at least one date is required for specific_dates recurrence")
	}

	for i, d := range dates {
		if d.RunAt.IsZero() {
			return fmt.Errorf("dates[%d].run_at is required", i)
		}
	}

	return nil
}
