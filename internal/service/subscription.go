package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/RomanGolovinn/SubscriptionService/internal/domain"
	"github.com/RomanGolovinn/SubscriptionService/internal/repository"
	"github.com/google/uuid"
)

var (
	ErrInvalidUUID = errors.New("invalid uuid format")
	ErrInvalidDate = errors.New("invalid date format, expected MM-YYYY")
)

type SubscriptionServ struct {
	repo repository.SubscriptionRepository
}

func NewSubscriptionService(repo repository.SubscriptionRepository) *SubscriptionServ {
	return &SubscriptionServ{repo: repo}
}

// Create преобразует строковые данные DTO, собирает модель и передает на сохранение.
func (s *SubscriptionServ) Create(ctx context.Context, dto domain.SubscriptionCreateDTO) (*domain.Subscription, error) {
	const op = "service.subscription.Create"

	userUUID, err := uuid.Parse(dto.UserID)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", op, ErrInvalidUUID)
	}

	startDate, err := parseMonthYear(dto.StartDate)
	if err != nil {
		return nil, fmt.Errorf("%s: start date: %w", op, ErrInvalidDate)
	}

	var endDate *time.Time
	if dto.EndDate != "" {
		parsedEnd, err := parseMonthYear(dto.EndDate)
		if err != nil {
			return nil, fmt.Errorf("%s: end date: %w", op, ErrInvalidDate)
		}
		endDate = &parsedEnd
	}

	sub := &domain.Subscription{
		ServiceName: dto.ServiceName,
		Price:       dto.Price,
		UserID:      userUUID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	if err := s.repo.Create(ctx, sub); err != nil {
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return sub, nil
}

// GetByID запрашивает подписку по её ID.
func (s *SubscriptionServ) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	return s.repo.GetByID(ctx, id)
}

// Update валидирует новые данные и обновляет существующую запись.
func (s *SubscriptionServ) Update(ctx context.Context, id uuid.UUID, dto domain.SubscriptionCreateDTO) error {
	const op = "service.subscription.Update"

	userUUID, err := uuid.Parse(dto.UserID)
	if err != nil {
		return fmt.Errorf("%s: %w", op, ErrInvalidUUID)
	}

	startDate, err := parseMonthYear(dto.StartDate)
	if err != nil {
		return fmt.Errorf("%s: start date: %w", op, ErrInvalidDate)
	}

	var endDate *time.Time
	if dto.EndDate != "" {
		parsedEnd, err := parseMonthYear(dto.EndDate)
		if err != nil {
			return fmt.Errorf("%s: end date: %w", op, ErrInvalidDate)
		}
		endDate = &parsedEnd
	}

	sub := &domain.Subscription{
		ID:          id,
		ServiceName: dto.ServiceName,
		Price:       dto.Price,
		UserID:      userUUID,
		StartDate:   startDate,
		EndDate:     endDate,
	}

	return s.repo.Update(ctx, sub)
}

// Delete удаляет запись о подписке.
func (s *SubscriptionServ) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

// List возвращает список всех существующих подписок.
func (s *SubscriptionServ) List(ctx context.Context) ([]domain.Subscription, error) {
	return s.repo.List(ctx)
}

// CalculateCost парсит фильтры и вызывает метод репозитория для подсчета итоговой суммы.
func (s *SubscriptionServ) CalculateCost(ctx context.Context, userIDStr string, serviceName string, startMonthYear string, endMonthYear string) (int, error) {
	const op = "service.subscription.CalculateCost"

	startDate, err := parseMonthYear(startMonthYear)
	if err != nil {
		return 0, fmt.Errorf("%s: start period: %w", op, ErrInvalidDate)
	}

	endDate, err := parseMonthYear(endMonthYear)
	if err != nil {
		return 0, fmt.Errorf("%s: end period: %w", op, ErrInvalidDate)
	}

	filter := repository.CostFilter{
		StartDate: &startDate,
		EndDate:   &endDate,
	}

	if userIDStr != "" {
		userUUID, err := uuid.Parse(userIDStr)
		if err != nil {
			return 0, fmt.Errorf("%s: user id: %w", op, ErrInvalidUUID)
		}
		filter.UserID = &userUUID
	}

	if serviceName != "" {
		filter.ServiceName = &serviceName
	}

	return s.repo.GetTotalCost(ctx, filter)
}

// parseMonthYear — вспомогательная функция для конвертации строки "MM-YYYY" в time.Time.
func parseMonthYear(str string) (time.Time, error) {
	return time.Parse("01-2006", str)
}
