package service

import (
	"context"
	"errors"
	"time"

	"FakeDetectionGo/core/models"
	repository "FakeDetectionGo/core/repositories"
)

var (
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrInvalidSubscription  = errors.New("invalid subscription")
)

type SubscriptionService interface {
	GetSubscriptions(
		ctx context.Context,
	) ([]models.Subscription, error)

	GetSubscriptionByID(
		ctx context.Context,
		id int,
	) (*models.Subscription, error)

	GetSubscriptionsByUserID(
		ctx context.Context,
		userID int,
	) ([]models.Subscription, error)

	CreateSubscription(
		ctx context.Context,
		subscription *models.Subscription,
	) error

	UpdateSubscription(
		ctx context.Context,
		subscription *models.Subscription,
	) error

	DeleteSubscription(
		ctx context.Context,
		id int,
	) error
}

type subscriptionService struct {
	repository repository.SubscriptionRepository
}

func NewSubscriptionService(
	repository repository.SubscriptionRepository,
) SubscriptionService {
	return &subscriptionService{
		repository: repository,
	}
}

func (s *subscriptionService) GetSubscriptions(
	ctx context.Context,
) ([]models.Subscription, error) {

	return s.repository.GetAll(ctx)
}

func (s *subscriptionService) GetSubscriptionByID(
	ctx context.Context,
	id int,
) (*models.Subscription, error) {

	subscription, err := s.repository.GetByID(
		ctx,
		id,
	)

	if errors.Is(err, repository.ErrSubscriptionNotFound) {
		return nil, ErrSubscriptionNotFound
	}

	return subscription, err
}

func (s *subscriptionService) GetSubscriptionsByUserID(
	ctx context.Context,
	userID int,
) ([]models.Subscription, error) {

	return s.repository.GetByUserID(
		ctx,
		userID,
	)
}

func (s *subscriptionService) CreateSubscription(
	ctx context.Context,
	subscription *models.Subscription,
) error {

	if subscription.UserID <= 0 ||
		subscription.StartDate.IsZero() ||
		subscription.EndDate.IsZero() ||
		!subscription.EndDate.After(subscription.StartDate) {
		return ErrInvalidSubscription
	}

	return s.repository.Create(
		ctx,
		subscription,
	)
}

func (s *subscriptionService) UpdateSubscription(
	ctx context.Context,
	subscription *models.Subscription,
) error {

	if subscription.StartDate.IsZero() ||
		subscription.EndDate.IsZero() ||
		!subscription.EndDate.After(subscription.StartDate) {
		return ErrInvalidSubscription
	}

	err := s.repository.Update(
		ctx,
		subscription,
	)

	if errors.Is(err, repository.ErrSubscriptionNotFound) {
		return ErrSubscriptionNotFound
	}

	return err
}

func (s *subscriptionService) DeleteSubscription(
	ctx context.Context,
	id int,
) error {

	err := s.repository.Delete(
		ctx,
		id,
	)

	if errors.Is(err, repository.ErrSubscriptionNotFound) {
		return ErrSubscriptionNotFound
	}

	return err
}

func validateDates(
	startDate time.Time,
	endDate time.Time,
) bool {
	return !startDate.IsZero() &&
		!endDate.IsZero() &&
		endDate.After(startDate)
}
