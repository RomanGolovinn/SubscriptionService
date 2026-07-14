package service

import (
	"context"

	"github.com/RomanGolovinn/SubscriptionService/internal/domain"
	"github.com/google/uuid"
)

type SubscriptionService interface {
	Create(ctx context.Context, dto domain.SubscriptionCreateDTO) (*domain.Subscription, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error)
	Update(ctx context.Context, id uuid.UUID, dto domain.SubscriptionCreateDTO) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context) ([]domain.Subscription, error)
	CalculateCost(ctx context.Context, userIDStr string, serviceName string, startMonthYear string, endMonthYear string) (int, error)
}
