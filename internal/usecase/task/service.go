package task

import (
	"context"
	"fmt"
	"strings"
	"time"

	rruledomain "example.com/taskservice/internal/domain/rule"
	taskdomain "example.com/taskservice/internal/domain/task"
)

type Service struct {
	repo Repository
	now  func() time.Time
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
		now:  func() time.Time { return time.Now().UTC() },
	}
}

func (s *Service) Create(ctx context.Context, input CreateInput) (*taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		DueAt:       normalized.DueAt,
	}
	now := s.now()
	model.CreatedAt = now
	model.UpdatedAt = now

	if normalized.Recurrence != nil {
		rt := &rruledomain.RecurrenceRule{
			TaskID:     0,
			Type:       rruledomain.RecurrenceType(normalized.Recurrence.Type),
			Interval:   normalized.Recurrence.Interval,
			DayOfMonth: normalized.Recurrence.DayOfMonth,
		}
		if normalized.Recurrence.StartAt != nil {
			rt.StartAt = *normalized.Recurrence.StartAt
		} else {
			rt.StartAt = now
		}

		if err := rt.Valid(); err != nil {
			return nil, fmt.Errorf("%w: invalid recurrence", ErrInvalidInput)
		}

		rt.NextRunAt = rt.StartAt

		model.Recurrence = &taskdomain.RecurrenceRuleWrapper{
			Type:       string(rt.Type),
			Interval:   rt.Interval,
			DayOfMonth: rt.DayOfMonth,
			StartAt:    rt.StartAt,
		}

		model.RecurrenceDates = make([]taskdomain.RecurrenceDateWrapper, 0, len(normalized.Recurrence.Dates))
		for _, d := range normalized.Recurrence.Dates {
			model.RecurrenceDates = append(model.RecurrenceDates, taskdomain.RecurrenceDateWrapper{RunAt: d.RunAt})
		}
	}

	created, err := s.repo.Create(ctx, model)
	if err != nil {
		return nil, err
	}

	return created, nil
}

func (s *Service) GetByID(ctx context.Context, id int64) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	return s.repo.GetByID(ctx, id)
}

func (s *Service) Update(ctx context.Context, id int64, input UpdateInput) (*taskdomain.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id must be positive", ErrInvalidInput)
	}

	normalized, err := validateUpdateInput(input)
	if err != nil {
		return nil, err
	}

	model := &taskdomain.Task{
		ID:          id,
		Title:       normalized.Title,
		Description: normalized.Description,
		Status:      normalized.Status,
		UpdatedAt:   s.now(),
		DueAt:       normalized.DueAt,
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return nil
	}

	return s.repo.Delete(ctx, id)
}

func (s *Service) List(ctx context.Context) ([]taskdomain.Task, error) {
	return s.repo.List(ctx)
}

func validateCreateInput(input CreateInput) (CreateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return CreateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if input.Status == "" {
		input.Status = taskdomain.StatusNew
	}

	if !input.Status.Valid() {
		return CreateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	if input.Recurrence != nil {
		rt := rruledomain.RecurrenceRule{
			Type: rruledomain.RecurrenceType(input.Recurrence.Type),
		}
		if input.Recurrence.StartAt != nil {
			rt.StartAt = *input.Recurrence.StartAt
		} else {
			rt.StartAt = time.Now().UTC()
		}
		rt.Interval = input.Recurrence.Interval
		rt.DayOfMonth = input.Recurrence.DayOfMonth
		if err := rt.Valid(); err != nil {
			return CreateInput{}, fmt.Errorf("%w: invalid recurrence", ErrInvalidInput)
		}

		if input.Recurrence.Type == string(rruledomain.RecurrenceSpecificDate) {
			if len(input.Recurrence.Dates) == 0 {
				return CreateInput{}, fmt.Errorf("%w: dates are required for specific_dates", ErrInvalidInput)
			}
			for _, d := range input.Recurrence.Dates {
				if d.RunAt.IsZero() {
					return CreateInput{}, fmt.Errorf("%w: invalid date in specific_dates", ErrInvalidInput)
				}
			}
		}
	}

	return input, nil
}

func validateUpdateInput(input UpdateInput) (UpdateInput, error) {
	input.Title = strings.TrimSpace(input.Title)
	input.Description = strings.TrimSpace(input.Description)

	if input.Title == "" {
		return UpdateInput{}, fmt.Errorf("%w: title is required", ErrInvalidInput)
	}

	if !input.Status.Valid() {
		return UpdateInput{}, fmt.Errorf("%w: invalid status", ErrInvalidInput)
	}

	return input, nil
}
