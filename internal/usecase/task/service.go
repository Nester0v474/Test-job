package task

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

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

const (
	recurrenceDailyWindowDays  = 30
	recurrenceParityWindowDays = 60
	recurrenceMonthlyCount     = 12
)

func (s *Service) Create(ctx context.Context, input CreateInput) ([]taskdomain.Task, error) {
	normalized, err := validateCreateInput(input)
	if err != nil {
		return nil, err
	}

	scheduledDates, err := buildScheduledDates(normalized)
	if err != nil {
		return nil, err
	}

	now := s.now()

	models := make([]taskdomain.Task, 0, len(scheduledDates))
	for _, scheduledDate := range scheduledDates {
		models = append(models, taskdomain.Task{
			Title:       normalized.Title,
			Description: normalized.Description,
			Status:      normalized.Status,
			ScheduledAt: scheduledDate,
			Recurrence:  normalized.Recurrence,
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}

	created, err := s.repo.CreateBatch(ctx, models)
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
		ScheduledAt: normalized.ScheduledAt,
		Recurrence:  normalized.Recurrence,
		UpdatedAt:   s.now(),
	}

	updated, err := s.repo.Update(ctx, model)
	if err != nil {
		return nil, err
	}

	return updated, nil
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return fmt.Errorf("%w: id must be positive", ErrInvalidInput)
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

	normalizedRecurrence, err := normalizeRecurrence(input.ScheduledAt, input.Recurrence)
	if err != nil {
		return CreateInput{}, err
	}
	input.Recurrence = normalizedRecurrence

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

	normalizedRecurrence, err := normalizeRecurrence(input.ScheduledAt, input.Recurrence)
	if err != nil {
		return UpdateInput{}, err
	}
	input.Recurrence = normalizedRecurrence

	if input.ScheduledAt.IsZero() {
		return UpdateInput{}, fmt.Errorf("%w: scheduled_at is required", ErrInvalidInput)
	}

	return input, nil
}

func normalizeRecurrence(scheduledAt time.Time, recurrence taskdomain.Recurrence) (taskdomain.Recurrence, error) {
	if recurrence.Type == "" {
		recurrence.Type = taskdomain.RecurrenceNone
	}

	if !recurrence.Type.Valid() {
		return taskdomain.Recurrence{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}

	switch recurrence.Type {
	case taskdomain.RecurrenceNone:
		if scheduledAt.IsZero() {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: scheduled_at is required", ErrInvalidInput)
		}
		return taskdomain.Recurrence{Type: taskdomain.RecurrenceNone}, nil
	case taskdomain.RecurrenceDaily:
		if scheduledAt.IsZero() {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: scheduled_at is required for daily recurrence", ErrInvalidInput)
		}
		if recurrence.Interval <= 0 {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: interval must be positive", ErrInvalidInput)
		}
		return taskdomain.Recurrence{Type: recurrence.Type, Interval: recurrence.Interval}, nil
	case taskdomain.RecurrenceMonthly:
		if scheduledAt.IsZero() {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: scheduled_at is required for monthly recurrence", ErrInvalidInput)
		}
		if recurrence.DayOfMonth < 1 || recurrence.DayOfMonth > 30 {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: day_of_month must be between 1 and 30", ErrInvalidInput)
		}
		return taskdomain.Recurrence{Type: recurrence.Type, DayOfMonth: recurrence.DayOfMonth}, nil
	case taskdomain.RecurrenceSpecificDates:
		if len(recurrence.Dates) == 0 {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: dates are required for specific_dates recurrence", ErrInvalidInput)
		}

		uniq := make(map[int64]struct{})
		dates := make([]time.Time, 0, len(recurrence.Dates))
		for _, date := range recurrence.Dates {
			if date.IsZero() {
				continue
			}
			date = date.UTC().Truncate(time.Minute)
			key := date.Unix()
			if _, exists := uniq[key]; exists {
				continue
			}
			uniq[key] = struct{}{}
			dates = append(dates, date)
		}
		if len(dates) == 0 {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: recurrence dates cannot be empty", ErrInvalidInput)
		}
		sort.Slice(dates, func(i, j int) bool {
			return dates[i].Before(dates[j])
		})
		return taskdomain.Recurrence{Type: recurrence.Type, Dates: dates}, nil
	case taskdomain.RecurrenceEvenDays, taskdomain.RecurrenceOddDays:
		if scheduledAt.IsZero() {
			return taskdomain.Recurrence{}, fmt.Errorf("%w: scheduled_at is required for parity recurrence", ErrInvalidInput)
		}
		return taskdomain.Recurrence{Type: recurrence.Type}, nil
	default:
		return taskdomain.Recurrence{}, fmt.Errorf("%w: invalid recurrence type", ErrInvalidInput)
	}
}

func buildScheduledDates(input CreateInput) ([]time.Time, error) {
	switch input.Recurrence.Type {
	case taskdomain.RecurrenceNone:
		return []time.Time{input.ScheduledAt.UTC()}, nil
	case taskdomain.RecurrenceDaily:
		return buildDailyDates(input.ScheduledAt.UTC(), input.Recurrence.Interval, recurrenceDailyWindowDays), nil
	case taskdomain.RecurrenceMonthly:
		return buildMonthlyDates(input.ScheduledAt.UTC(), input.Recurrence.DayOfMonth, recurrenceMonthlyCount), nil
	case taskdomain.RecurrenceSpecificDates:
		return input.Recurrence.Dates, nil
	case taskdomain.RecurrenceEvenDays:
		return buildParityDates(input.ScheduledAt.UTC(), recurrenceParityWindowDays, true), nil
	case taskdomain.RecurrenceOddDays:
		return buildParityDates(input.ScheduledAt.UTC(), recurrenceParityWindowDays, false), nil
	default:
		return nil, fmt.Errorf("%w: unsupported recurrence type", ErrInvalidInput)
	}
}

func buildDailyDates(start time.Time, intervalDays, windowDays int) []time.Time {
	result := make([]time.Time, 0)
	for offset := 0; offset <= windowDays; offset += intervalDays {
		result = append(result, start.AddDate(0, 0, offset))
	}
	return result
}

func buildMonthlyDates(start time.Time, dayOfMonth, count int) []time.Time {
	result := make([]time.Time, 0, count)
	year, month, _ := start.Date()
	hour, minute, second := start.Clock()
	nano := start.Nanosecond()
	location := start.Location()

	for i := 0; len(result) < count; i++ {
		current := time.Date(year, month+time.Month(i), dayOfMonth, hour, minute, second, nano, location)
		if current.Before(start) {
			continue
		}
		result = append(result, current)
	}
	return result
}

func buildParityDates(start time.Time, windowDays int, even bool) []time.Time {
	result := make([]time.Time, 0)
	for offset := 0; offset <= windowDays; offset++ {
		date := start.AddDate(0, 0, offset)
		isEvenDay := date.Day()%2 == 0
		if isEvenDay == even {
			result = append(result, date)
		}
	}
	return result
}
