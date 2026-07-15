package service

import (
	"context"
	"errors"
	"testing"

	"github.com/RomanGolovinn/SubscriptionService/internal/domain"
	"github.com/RomanGolovinn/SubscriptionService/internal/repository"
)

type MockRepo struct {
	repository.SubscriptionRepository
	mockCreate func(ctx context.Context, sub *domain.Subscription) error
}

func (m *MockRepo) Create(ctx context.Context, sub *domain.Subscription) error {
	if m.mockCreate != nil {
		return m.mockCreate(ctx, sub)
	}
	return nil
}

func TestSubscriptionService_Create(t *testing.T) {
	tests := []struct {
		name          string
		input         domain.SubscriptionCreateDTO
		mockBehavior  func(ctx context.Context, sub *domain.Subscription) error
		expectedError error
	}{
		{
			name: "Успешное создание подписки",
			input: domain.SubscriptionCreateDTO{
				ServiceName: "Spotify",
				Price:       169,
				UserID:      "123e4567-e89b-12d3-a456-426614174000",
				StartDate:   "05-2026",
			},
			mockBehavior: func(ctx context.Context, sub *domain.Subscription) error {
				return nil
			},
			expectedError: nil,
		},
		{
			name: "Ошибка: невалидный UUID пользователя",
			input: domain.SubscriptionCreateDTO{
				ServiceName: "Spotify",
				Price:       169,
				UserID:      "invalid-uuid-string",
				StartDate:   "05-2026",
			},
			mockBehavior: func(ctx context.Context, sub *domain.Subscription) error {
				return nil
			},
			expectedError: ErrInvalidUUID,
		},
		{
			name: "Ошибка: неверный формат даты",
			input: domain.SubscriptionCreateDTO{
				ServiceName: "Spotify",
				Price:       169,
				UserID:      "123e4567-e89b-12d3-a456-426614174000",
				StartDate:   "2026-05-10",
			},
			mockBehavior: func(ctx context.Context, sub *domain.Subscription) error {
				return nil
			},
			expectedError: ErrInvalidDate,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo := &MockRepo{
				mockCreate: tc.mockBehavior,
			}

			svc := NewSubscriptionService(repo)

			_, err := svc.Create(context.Background(), tc.input)

			if !errors.Is(err, tc.expectedError) {
				t.Errorf("ожидалась ошибка %v, получена %v", tc.expectedError, err)
			}
		})
	}
}
