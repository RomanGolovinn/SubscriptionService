package repository

import (
	"context"
	"time"

	"github.com/RomanGolovinn/SubscriptionService/internal/domain"
	"github.com/google/uuid"
)

type CostFilter struct {
	UserID      *uuid.UUID
	ServiceName *string
	StartDate   *time.Time
	EndDate     *time.Time
}

type SubscriptionRepository interface {
	Create(ctx context.Context, sub *domain.Subscription) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error)
	Update(ctx context.Context, sub *domain.Subscription) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context) ([]domain.Subscription, error)

	GetTotalCost(ctx context.Context, filter CostFilter) (int, error)
}
