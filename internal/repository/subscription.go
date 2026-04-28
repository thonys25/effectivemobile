package repository

import (
	"context"
	"database/sql"
	"fmt"
	"goeffective/internal/dto"
	"goeffective/internal/entity"
)

type SubscriptionRepository struct {
	db *sql.DB
}

func NewSubscriptionRepository(db *sql.DB) *SubscriptionRepository {
	return &SubscriptionRepository{
		db: db,
	}
}

func (r *SubscriptionRepository) FindAll(ctx context.Context) ([]entity.SubscriptionEntity, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, created_at
		FROM subscriptions
		ORDER BY id
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	entities := make([]entity.SubscriptionEntity, 0)

	for rows.Next() {
		var entity entity.SubscriptionEntity
		if err := rows.Scan(
			&entity.Id,
			&entity.ServiceName,
			&entity.Price,
			&entity.UserId,
			&entity.StartDate,
			&entity.CreatedAt,
		); err != nil {
			return nil, err
		}

		entities = append(entities, entity)
	}

	return entities, rows.Err()
}

func (r *SubscriptionRepository) FindById(ctx context.Context, id int) (entity.SubscriptionEntity, error) {
	query := `
		SELECT id, service_name, price, user_id, start_date, created_at
		FROM subscriptions
		WHERE id = $1
	`

	var entity entity.SubscriptionEntity
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&entity.Id,
		&entity.ServiceName,
		&entity.Price,
		&entity.UserId,
		&entity.StartDate,
		&entity.CreatedAt,
	)

	return entity, err
}

func (r *SubscriptionRepository) Create(ctx context.Context, dto dto.CreateSubscriptionDTO) (entity.SubscriptionEntity, error) {
	query := `
		INSERT INTO subscriptions (service_name, price, user_id, start_date)
		VALUES ($1, $2, $3, $4)
		RETURNING id, service_name, price, user_id, start_date, created_at
	`

	var entity entity.SubscriptionEntity
	err := r.db.QueryRowContext(ctx, query, dto.ServiceName, dto.Price, dto.UserId, dto.StartDate).Scan(
		&entity.Id,
		&entity.ServiceName,
		&entity.Price,
		&entity.UserId,
		&entity.StartDate,
		&entity.CreatedAt,
	)

	return entity, err
}

func (r *SubscriptionRepository) Update(ctx context.Context, dto dto.UpdateSubscriptionDTO) (entity.SubscriptionEntity, error) {
	query := `
		UPDATE subscriptions
		SET service_name = $1, price = $2, start_date = $3
		WHERE id = $4
		RETURNING id, service_name, price, user_id, start_date, created_at
	`

	var entity entity.SubscriptionEntity
	err := r.db.QueryRowContext(ctx, query, dto.ServiceName, dto.Price, dto.StartDate, dto.ID).Scan(
		&entity.Id,
		&entity.ServiceName,
		&entity.Price,
		&entity.UserId,
		&entity.StartDate,
		&entity.CreatedAt,
	)

	return entity, err
}

func (r *SubscriptionRepository) Delete(ctx context.Context, dto dto.DeleteSubscriptionDTO) (int64, error) {
	query := `DELETE FROM subscriptions WHERE id = $1`

	res, err := r.db.ExecContext(ctx, query, dto.ID)
	if err != nil {
		return 0, err
	}

	return res.RowsAffected()
}

func (r *SubscriptionRepository) GetTotalCost(ctx context.Context, dto dto.FilterSubscriptionDTO) (int, error) {
	query := `
		SELECT COALESCE(SUM(price), 0)
		FROM subscriptions
		WHERE start_date >= $1 AND start_date <= $2
	`

	args := []interface{}{dto.From, dto.To}
	argIndex := 3

	if dto.UserId != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argIndex)
		args = append(args, dto.UserId)
		argIndex++
	}

	if dto.ServiceName != "" {
		query += fmt.Sprintf(" AND service_name = $%d", argIndex)
		args = append(args, dto.ServiceName)
		argIndex++
	}

	var totalCost int
	err := r.db.QueryRowContext(ctx, query, args...).Scan(
		&totalCost,
	)

	return totalCost, err
}
