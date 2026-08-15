package service

import (
	"FakeDetectionGo/core/models"
	"context"
	"errors"
	"testing"
	"time"

	"FakeDetectionGo/core/repositories"

	"github.com/stretchr/testify/require"
)

func validSubscription() *models.Subscription {
	start := time.Now()

	return &models.Subscription{
		ID:        1,
		UserID:    10,
		StartDate: start,
		EndDate:   start.Add(30 * 24 * time.Hour),
	}
}

func TestSubscriptionService_GetSubscriptions(t *testing.T) {
	expected := []models.Subscription{
		*validSubscription(),
	}

	repo := &mockSubscriptionRepository{
		getAllFunc: func(ctx context.Context) ([]models.Subscription, error) {
			return expected, nil
		},
	}

	service := NewSubscriptionService(repo)

	result, err := service.GetSubscriptions(context.Background())

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestSubscriptionService_GetSubscriptions_Error(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockSubscriptionRepository{
		getAllFunc: func(ctx context.Context) ([]models.Subscription, error) {
			return nil, expectedErr
		},
	}

	service := NewSubscriptionService(repo)

	result, err := service.GetSubscriptions(context.Background())

	require.Nil(t, result)
	require.ErrorIs(t, err, expectedErr)
}

func TestSubscriptionService_GetSubscriptionByID(t *testing.T) {
	expected := validSubscription()

	repo := &mockSubscriptionRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Subscription, error) {
			require.Equal(t, 1, id)
			return expected, nil
		},
	}

	service := NewSubscriptionService(repo)

	result, err := service.GetSubscriptionByID(context.Background(), 1)

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestSubscriptionService_GetSubscriptionByID_NotFound(t *testing.T) {
	repo := &mockSubscriptionRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Subscription, error) {
			return nil, repository.ErrSubscriptionNotFound
		},
	}

	service := NewSubscriptionService(repo)

	result, err := service.GetSubscriptionByID(context.Background(), 999)

	require.Nil(t, result)
	require.ErrorIs(t, err, ErrSubscriptionNotFound)
}

func TestSubscriptionService_GetSubscriptionByID_Error(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockSubscriptionRepository{
		getByIDFunc: func(ctx context.Context, id int) (*models.Subscription, error) {
			return nil, expectedErr
		},
	}

	service := NewSubscriptionService(repo)

	result, err := service.GetSubscriptionByID(context.Background(), 1)

	require.Nil(t, result)
	require.ErrorIs(t, err, expectedErr)
}

func TestSubscriptionService_GetSubscriptionsByUserID(t *testing.T) {
	expected := []models.Subscription{
		*validSubscription(),
	}

	repo := &mockSubscriptionRepository{
		getByUserIDFunc: func(
			ctx context.Context,
			userID int,
		) ([]models.Subscription, error) {
			require.Equal(t, 10, userID)
			return expected, nil
		},
	}

	service := NewSubscriptionService(repo)

	result, err := service.GetSubscriptionsByUserID(
		context.Background(),
		10,
	)

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestSubscriptionService_CreateSubscription(t *testing.T) {
	subscription := validSubscription()

	var received *models.Subscription

	repo := &mockSubscriptionRepository{
		createFunc: func(
			ctx context.Context,
			s *models.Subscription,
		) error {
			received = s
			return nil
		},
	}

	service := NewSubscriptionService(repo)

	err := service.CreateSubscription(
		context.Background(),
		subscription,
	)

	require.NoError(t, err)
	require.Equal(t, subscription, received)
}

func TestSubscriptionService_CreateSubscription_InvalidUserID(t *testing.T) {
	subscription := validSubscription()
	subscription.UserID = 0

	repo := &mockSubscriptionRepository{
		createFunc: func(
			ctx context.Context,
			s *models.Subscription,
		) error {
			t.Fatal("repository should not be called")
			return nil
		},
	}

	service := NewSubscriptionService(repo)

	err := service.CreateSubscription(
		context.Background(),
		subscription,
	)

	require.ErrorIs(t, err, ErrInvalidSubscription)
}

func TestSubscriptionService_CreateSubscription_ZeroStartDate(t *testing.T) {
	subscription := validSubscription()
	subscription.StartDate = time.Time{}

	repo := &mockSubscriptionRepository{}

	service := NewSubscriptionService(repo)

	err := service.CreateSubscription(
		context.Background(),
		subscription,
	)

	require.ErrorIs(t, err, ErrInvalidSubscription)
}

func TestSubscriptionService_CreateSubscription_ZeroEndDate(t *testing.T) {
	subscription := validSubscription()
	subscription.EndDate = time.Time{}

	repo := &mockSubscriptionRepository{}

	service := NewSubscriptionService(repo)

	err := service.CreateSubscription(
		context.Background(),
		subscription,
	)

	require.ErrorIs(t, err, ErrInvalidSubscription)
}

func TestSubscriptionService_CreateSubscription_InvalidDates(t *testing.T) {
	subscription := validSubscription()
	subscription.EndDate = subscription.StartDate

	repo := &mockSubscriptionRepository{}

	service := NewSubscriptionService(repo)

	err := service.CreateSubscription(
		context.Background(),
		subscription,
	)

	require.ErrorIs(t, err, ErrInvalidSubscription)
}

func TestSubscriptionService_CreateSubscription_RepositoryError(t *testing.T) {
	expectedErr := errors.New("create failed")

	repo := &mockSubscriptionRepository{
		createFunc: func(
			ctx context.Context,
			s *models.Subscription,
		) error {
			return expectedErr
		},
	}

	service := NewSubscriptionService(repo)

	err := service.CreateSubscription(
		context.Background(),
		validSubscription(),
	)

	require.ErrorIs(t, err, expectedErr)
}

func TestSubscriptionService_UpdateSubscription(t *testing.T) {
	subscription := validSubscription()

	var received *models.Subscription

	repo := &mockSubscriptionRepository{
		updateFunc: func(
			ctx context.Context,
			s *models.Subscription,
		) error {
			received = s
			return nil
		},
	}

	service := NewSubscriptionService(repo)

	err := service.UpdateSubscription(
		context.Background(),
		subscription,
	)

	require.NoError(t, err)
	require.Equal(t, subscription, received)
}

func TestSubscriptionService_UpdateSubscription_InvalidDates(t *testing.T) {
	subscription := validSubscription()
	subscription.EndDate = subscription.StartDate

	repo := &mockSubscriptionRepository{}

	service := NewSubscriptionService(repo)

	err := service.UpdateSubscription(
		context.Background(),
		subscription,
	)

	require.ErrorIs(t, err, ErrInvalidSubscription)
}

func TestSubscriptionService_UpdateSubscription_NotFound(t *testing.T) {
	repo := &mockSubscriptionRepository{
		updateFunc: func(
			ctx context.Context,
			s *models.Subscription,
		) error {
			return repository.ErrSubscriptionNotFound
		},
	}

	service := NewSubscriptionService(repo)

	err := service.UpdateSubscription(
		context.Background(),
		validSubscription(),
	)

	require.ErrorIs(t, err, ErrSubscriptionNotFound)
}

func TestSubscriptionService_UpdateSubscription_Error(t *testing.T) {
	expectedErr := errors.New("update failed")

	repo := &mockSubscriptionRepository{
		updateFunc: func(
			ctx context.Context,
			s *models.Subscription,
		) error {
			return expectedErr
		},
	}

	service := NewSubscriptionService(repo)

	err := service.UpdateSubscription(
		context.Background(),
		validSubscription(),
	)

	require.ErrorIs(t, err, expectedErr)
}

func TestSubscriptionService_DeleteSubscription(t *testing.T) {
	repo := &mockSubscriptionRepository{
		deleteFunc: func(ctx context.Context, id int) error {
			require.Equal(t, 1, id)
			return nil
		},
	}

	service := NewSubscriptionService(repo)

	err := service.DeleteSubscription(
		context.Background(),
		1,
	)

	require.NoError(t, err)
}

func TestSubscriptionService_DeleteSubscription_NotFound(t *testing.T) {
	repo := &mockSubscriptionRepository{
		deleteFunc: func(ctx context.Context, id int) error {
			return repository.ErrSubscriptionNotFound
		},
	}

	service := NewSubscriptionService(repo)

	err := service.DeleteSubscription(
		context.Background(),
		999,
	)

	require.ErrorIs(t, err, ErrSubscriptionNotFound)
}

func TestSubscriptionService_DeleteSubscription_Error(t *testing.T) {
	expectedErr := errors.New("delete failed")

	repo := &mockSubscriptionRepository{
		deleteFunc: func(ctx context.Context, id int) error {
			return expectedErr
		},
	}

	service := NewSubscriptionService(repo)

	err := service.DeleteSubscription(
		context.Background(),
		1,
	)

	require.ErrorIs(t, err, expectedErr)
}

func TestValidateDates(t *testing.T) {
	start := time.Now()
	end := start.Add(time.Hour)

	require.True(t, validateDates(start, end))
	require.False(t, validateDates(time.Time{}, end))
	require.False(t, validateDates(start, time.Time{}))
	require.False(t, validateDates(end, start))
}
