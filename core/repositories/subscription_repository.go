package repository

import (
	"context"
	"errors"

	"FakeDetectionGo/core/database/queries"
	"FakeDetectionGo/core/models"

	"github.com/jackc/pgx/v5"
)

var (
	ErrSubscriptionNotFound = errors.New("subscription not found")
)

type SubscriptionRepository interface {
	GetAll(ctx context.Context) ([]models.Subscription, error)
	GetByID(ctx context.Context, id int) (*models.Subscription, error)
	GetByUserID(ctx context.Context, userID int) ([]models.Subscription, error)
	Create(ctx context.Context, subscription *models.Subscription) error
	Update(ctx context.Context, subscription *models.Subscription) error
	Delete(ctx context.Context, id int) error
}

type subscriptionRepository struct {
	db DB
}

func NewSubscriptionRepository(db DB) SubscriptionRepository {
	return &subscriptionRepository{
		db: db,
	}
}

func (r *subscriptionRepository) GetAll(
	ctx context.Context,
) ([]models.Subscription, error) {

	rows, err := r.db.Query(
		ctx,
		queries.GetSubscriptions,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var subscriptions []models.Subscription

	for rows.Next() {
		var subscription models.Subscription

		err := rows.Scan(
			&subscription.ID,
			&subscription.UserID,
			&subscription.StartDate,
			&subscription.EndDate,
		)
		if err != nil {
			return nil, err
		}

		subscriptions = append(
			subscriptions,
			subscription,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return subscriptions, nil
}

func (r *subscriptionRepository) GetByID(
	ctx context.Context,
	id int,
) (*models.Subscription, error) {

	var subscription models.Subscription

	err := r.db.QueryRow(
		ctx,
		queries.GetSubscriptionByID,
		id,
	).Scan(
		&subscription.ID,
		&subscription.UserID,
		&subscription.StartDate,
		&subscription.EndDate,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrSubscriptionNotFound
	}

	if err != nil {
		return nil, err
	}

	return &subscription, nil
}

func (r *subscriptionRepository) GetByUserID(
	ctx context.Context,
	userID int,
) ([]models.Subscription, error) {

	rows, err := r.db.Query(
		ctx,
		queries.GetSubscriptionsByUserID,
		userID,
	)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var subscriptions []models.Subscription

	for rows.Next() {
		var subscription models.Subscription

		err := rows.Scan(
			&subscription.ID,
			&subscription.UserID,
			&subscription.StartDate,
			&subscription.EndDate,
		)
		if err != nil {
			return nil, err
		}

		subscriptions = append(
			subscriptions,
			subscription,
		)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return subscriptions, nil
}

func (r *subscriptionRepository) Create(
	ctx context.Context,
	subscription *models.Subscription,
) error {

	_, err := r.db.Exec(
		ctx,
		queries.AddSubscription,
		subscription.UserID,
		subscription.StartDate,
		subscription.EndDate,
	)

	return err
}

func (r *subscriptionRepository) Update(
	ctx context.Context,
	subscription *models.Subscription,
) error {

	result, err := r.db.Exec(
		ctx,
		queries.UpdateSubscription,
		subscription.ID,
		subscription.StartDate,
		subscription.EndDate,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrSubscriptionNotFound
	}

	return nil
}

func (r *subscriptionRepository) Delete(
	ctx context.Context,
	id int,
) error {

	result, err := r.db.Exec(
		ctx,
		queries.DeleteSubscription,
		id,
	)

	if err != nil {
		return err
	}

	if result.RowsAffected() == 0 {
		return ErrSubscriptionNotFound
	}

	return nil
}
