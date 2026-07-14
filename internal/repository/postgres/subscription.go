package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/Masterminds/squirrel"
	"github.com/RomanGolovinn/SubscriptionService/internal/domain"
	"github.com/RomanGolovinn/SubscriptionService/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SubscriptionRepo struct {
	pool *pgxpool.Pool
	sb   squirrel.StatementBuilderType
}

func NewSubscriptionRepository(pool *pgxpool.Pool) *SubscriptionRepo {
	return &SubscriptionRepo{
		pool: pool,
		sb:   squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}

// Create добавляет новую запись о подписке в базу данных.
func (r *SubscriptionRepo) Create(ctx context.Context, sub *domain.Subscription) error {
	const op = "repository.postgres.Create"

	query, args, err := r.sb.Insert("subscriptions").
		Columns("service_name", "price", "user_id", "start_date", "end_date").
		Values(sub.ServiceName, sub.Price, sub.UserID, sub.StartDate, sub.EndDate).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: failed to build query: %w", op, err)
	}

	err = r.pool.QueryRow(ctx, query, args...).Scan(&sub.ID)
	if err != nil {
		return fmt.Errorf("%s: failed to execute query: %w", op, err)
	}

	return nil
}

// GetByID возвращает запись о подписке по её уникальному идентификатору.
func (r *SubscriptionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Subscription, error) {
	const op = "repository.postgres.GetByID"

	query, args, err := r.sb.Select("id", "service_name", "price", "user_id", "start_date", "end_date").
		From("subscriptions").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to build query: %w", op, err)
	}

	var sub domain.Subscription
	err = r.pool.QueryRow(ctx, query, args...).Scan(
		&sub.ID, &sub.ServiceName, &sub.Price, &sub.UserID, &sub.StartDate, &sub.EndDate,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("%s: subscription not found", op)
		}
		return nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}

	return &sub, nil
}

// Update полностью обновляет поля существующей подписки по её ID.
func (r *SubscriptionRepo) Update(ctx context.Context, sub *domain.Subscription) error {
	const op = "repository.postgres.Update"

	query, args, err := r.sb.Update("subscriptions").
		Set("service_name", sub.ServiceName).
		Set("price", sub.Price).
		Set("user_id", sub.UserID).
		Set("start_date", sub.StartDate).
		Set("end_date", sub.EndDate).
		Where(squirrel.Eq{"id": sub.ID}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: failed to build query: %w", op, err)
	}

	result, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: failed to execute query: %w", op, err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("%s: subscription not found for update", op)
	}

	return nil
}

// Delete удаляет запись о подписке из базы данных по её ID.
func (r *SubscriptionRepo) Delete(ctx context.Context, id uuid.UUID) error {
	const op = "repository.postgres.Delete"

	query, args, err := r.sb.Delete("subscriptions").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return fmt.Errorf("%s: failed to build query: %w", op, err)
	}

	result, err := r.pool.Exec(ctx, query, args...)
	if err != nil {
		return fmt.Errorf("%s: failed to execute query: %w", op, err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("%s: subscription not found for deletion", op)
	}

	return nil
}

// List возвращает все существующие подписки без фильтрации.
func (r *SubscriptionRepo) List(ctx context.Context) ([]domain.Subscription, error) {
	const op = "repository.postgres.List"

	query, args, err := r.sb.Select("id", "service_name", "price", "user_id", "start_date", "end_date").
		From("subscriptions").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("%s: failed to build query: %w", op, err)
	}

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}
	defer rows.Close()

	var subscriptions []domain.Subscription
	for rows.Next() {
		var sub domain.Subscription
		err := rows.Scan(
			&sub.ID,
			&sub.ServiceName,
			&sub.Price,
			&sub.UserID,
			&sub.StartDate,
			&sub.EndDate,
		)
		if err != nil {
			return nil, fmt.Errorf("%s: failed to scan row: %w", op, err)
		}
		subscriptions = append(subscriptions, sub)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: rows error: %w", op, err)
	}

	return subscriptions, nil
}

// GetTotalCost считает сумму подписок за указанный период с динамическими фильтрами.
func (r *SubscriptionRepo) GetTotalCost(ctx context.Context, filter repository.CostFilter) (int, error) {
	const op = "repository.postgres.GetTotalCost"

	// Выбираем только те подписки, чье время действия пересекается с целевым диапазоном
	qb := r.sb.Select("COALESCE(SUM(price), 0)").
		From("subscriptions").
		Where(squirrel.Expr("start_date <= ?", filter.EndDate)).
		Where(squirrel.Or{
			squirrel.Eq{"end_date": nil},
			squirrel.Expr("end_date >= ?", filter.StartDate),
		})

	if filter.UserID != nil {
		qb = qb.Where(squirrel.Eq{"user_id": *filter.UserID})
	}

	if filter.ServiceName != nil && *filter.ServiceName != "" {
		qb = qb.Where(squirrel.Eq{"service_name": *filter.ServiceName})
	}

	query, args, err := qb.ToSql()
	if err != nil {
		return 0, fmt.Errorf("%s: failed to build query: %w", op, err)
	}

	var totalCost int
	err = r.pool.QueryRow(ctx, query, args...).Scan(&totalCost)
	if err != nil {
		return 0, fmt.Errorf("%s: failed to execute query: %w", op, err)
	}

	return totalCost, nil
}
