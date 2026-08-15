package service

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSiteTokenService_SaveToken(t *testing.T) {
	var receivedUserID int
	var receivedToken string

	repo := &mockSiteTokenRepository{
		saveTokenFunc: func(
			ctx context.Context,
			userID int,
			token string,
		) error {
			receivedUserID = userID
			receivedToken = token
			return nil
		},
	}

	service := NewSiteTokenService(repo)

	err := service.SaveToken(
		context.Background(),
		10,
		"token-123",
	)

	require.NoError(t, err)
	require.Equal(t, 10, receivedUserID)
	require.Equal(t, "token-123", receivedToken)
}

func TestSiteTokenService_SaveToken_InvalidUserID(t *testing.T) {
	repo := &mockSiteTokenRepository{
		saveTokenFunc: func(
			ctx context.Context,
			userID int,
			token string,
		) error {
			t.Fatal("repository should not be called")
			return nil
		},
	}

	service := NewSiteTokenService(repo)

	err := service.SaveToken(
		context.Background(),
		0,
		"token",
	)

	require.EqualError(t, err, "invalid user ID")
}

func TestSiteTokenService_SaveToken_EmptyToken(t *testing.T) {
	repo := &mockSiteTokenRepository{
		saveTokenFunc: func(
			ctx context.Context,
			userID int,
			token string,
		) error {
			t.Fatal("repository should not be called")
			return nil
		},
	}

	service := NewSiteTokenService(repo)

	err := service.SaveToken(
		context.Background(),
		10,
		"",
	)

	require.EqualError(t, err, "token is required")
}

func TestSiteTokenService_SaveToken_RepositoryError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockSiteTokenRepository{
		saveTokenFunc: func(
			ctx context.Context,
			userID int,
			token string,
		) error {
			return expectedErr
		},
	}

	service := NewSiteTokenService(repo)

	err := service.SaveToken(
		context.Background(),
		10,
		"token",
	)

	require.ErrorIs(t, err, expectedErr)
}
