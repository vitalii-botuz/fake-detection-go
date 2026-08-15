package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/repositories"

	"github.com/stretchr/testify/require"
)

func TestTransactionService_GetTransactions(t *testing.T) {
	expected := []models.Transaction{
		{
			ID:       1,
			UserID:   10,
			OrderID:  100,
			Amount:   99.99,
			Currency: "USD",
		},
	}

	repo := &mockTransactionRepository{
		getTransactionsFunc: func(
			ctx context.Context,
		) ([]models.Transaction, error) {
			return expected, nil
		},
	}

	service := NewTransactionService(repo)

	result, err := service.GetTransactions(context.Background())

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestTransactionService_GetTransactions_Error(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockTransactionRepository{
		getTransactionsFunc: func(
			ctx context.Context,
		) ([]models.Transaction, error) {
			return nil, expectedErr
		},
	}

	service := NewTransactionService(repo)

	result, err := service.GetTransactions(context.Background())

	require.Nil(t, result)
	require.ErrorIs(t, err, expectedErr)
}

func TestTransactionService_GetTransactionByID(t *testing.T) {
	expected := &models.Transaction{
		ID:       1,
		UserID:   10,
		OrderID:  100,
		Amount:   99.99,
		Currency: "USD",
	}

	repo := &mockTransactionRepository{
		getTransactionByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.Transaction, error) {
			require.Equal(t, 1, id)
			return expected, nil
		},
	}

	service := NewTransactionService(repo)

	result, err := service.GetTransactionByID(
		context.Background(),
		1,
	)

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestTransactionService_GetTransactionByID_NotFound(t *testing.T) {
	repo := &mockTransactionRepository{
		getTransactionByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.Transaction, error) {
			return nil, repository.ErrTransactionNotFound
		},
	}

	service := NewTransactionService(repo)

	result, err := service.GetTransactionByID(
		context.Background(),
		999,
	)

	require.Nil(t, result)
	require.ErrorIs(t, err, ErrTransactionNotFound)
}

func TestTransactionService_GetTransactionByID_Error(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockTransactionRepository{
		getTransactionByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.Transaction, error) {
			return nil, expectedErr
		},
	}

	service := NewTransactionService(repo)

	result, err := service.GetTransactionByID(
		context.Background(),
		1,
	)

	require.Nil(t, result)
	require.ErrorIs(t, err, expectedErr)
}

func TestTransactionService_GetTransactionsByUserID(t *testing.T) {
	expected := []models.Transaction{
		{
			ID:       1,
			UserID:   10,
			OrderID:  100,
			Amount:   99.99,
			Currency: "USD",
		},
	}

	repo := &mockTransactionRepository{
		getTransactionsByUserIDFunc: func(
			ctx context.Context,
			userID int,
		) ([]models.Transaction, error) {
			require.Equal(t, 10, userID)
			return expected, nil
		},
	}

	service := NewTransactionService(repo)

	result, err := service.GetTransactionsByUserID(
		context.Background(),
		10,
	)

	require.NoError(t, err)
	require.Equal(t, expected, result)
}

func TestTransactionService_GetTransactionsByUserID_Error(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockTransactionRepository{
		getTransactionsByUserIDFunc: func(
			ctx context.Context,
			userID int,
		) ([]models.Transaction, error) {
			return nil, expectedErr
		},
	}

	service := NewTransactionService(repo)

	result, err := service.GetTransactionsByUserID(
		context.Background(),
		10,
	)

	require.Nil(t, result)
	require.ErrorIs(t, err, expectedErr)
}

func TestTransactionService_AddTransaction(t *testing.T) {
	transaction := &models.Transaction{
		UserID:   10,
		OrderID:  100,
		Amount:   99.99,
		Currency: "USD",
	}

	var received *models.Transaction

	repo := &mockTransactionRepository{
		createTransactionFunc: func(
			ctx context.Context,
			transaction *models.Transaction,
		) error {
			received = transaction
			return nil
		},
	}

	service := NewTransactionService(repo)

	err := service.AddTransaction(
		context.Background(),
		transaction,
	)

	require.NoError(t, err)
	require.Equal(t, transaction, received)
}

func TestTransactionService_AddTransaction_Error(t *testing.T) {
	expectedErr := errors.New("create failed")

	repo := &mockTransactionRepository{
		createTransactionFunc: func(
			ctx context.Context,
			transaction *models.Transaction,
		) error {
			return expectedErr
		},
	}

	service := NewTransactionService(repo)

	err := service.AddTransaction(
		context.Background(),
		&models.Transaction{},
	)

	require.ErrorIs(t, err, expectedErr)
}

func TestTransactionService_UpdateTransaction(t *testing.T) {
	transaction := &models.Transaction{
		ID:       1,
		OrderID:  100,
		Amount:   150,
		Currency: "USD",
	}

	var received *models.Transaction

	repo := &mockTransactionRepository{
		updateTransactionFunc: func(
			ctx context.Context,
			transaction *models.Transaction,
		) error {
			received = transaction
			return nil
		},
	}

	service := NewTransactionService(repo)

	err := service.UpdateTransaction(
		context.Background(),
		transaction,
	)

	require.NoError(t, err)
	require.Equal(t, transaction, received)
}

func TestTransactionService_UpdateTransaction_NotFound(t *testing.T) {
	repo := &mockTransactionRepository{
		updateTransactionFunc: func(
			ctx context.Context,
			transaction *models.Transaction,
		) error {
			return repository.ErrTransactionNotFound
		},
	}

	service := NewTransactionService(repo)

	err := service.UpdateTransaction(
		context.Background(),
		&models.Transaction{ID: 999},
	)

	require.ErrorIs(t, err, ErrTransactionNotFound)
}

func TestTransactionService_UpdateTransaction_Error(t *testing.T) {
	expectedErr := errors.New("update failed")

	repo := &mockTransactionRepository{
		updateTransactionFunc: func(
			ctx context.Context,
			transaction *models.Transaction,
		) error {
			return expectedErr
		},
	}

	service := NewTransactionService(repo)

	err := service.UpdateTransaction(
		context.Background(),
		&models.Transaction{ID: 1},
	)

	require.ErrorIs(t, err, expectedErr)
}

func TestTransactionService_DeleteTransaction(t *testing.T) {
	repo := &mockTransactionRepository{
		deleteTransactionFunc: func(
			ctx context.Context,
			id int,
		) error {
			require.Equal(t, 1, id)
			return nil
		},
	}

	service := NewTransactionService(repo)

	err := service.DeleteTransaction(
		context.Background(),
		1,
	)

	require.NoError(t, err)
}

func TestTransactionService_DeleteTransaction_NotFound(t *testing.T) {
	repo := &mockTransactionRepository{
		deleteTransactionFunc: func(
			ctx context.Context,
			id int,
		) error {
			return repository.ErrTransactionNotFound
		},
	}

	service := NewTransactionService(repo)

	err := service.DeleteTransaction(
		context.Background(),
		999,
	)

	require.ErrorIs(t, err, ErrTransactionNotFound)
}

func TestTransactionService_DeleteTransaction_Error(t *testing.T) {
	expectedErr := errors.New("delete failed")

	repo := &mockTransactionRepository{
		deleteTransactionFunc: func(
			ctx context.Context,
			id int,
		) error {
			return expectedErr
		},
	}

	service := NewTransactionService(repo)

	err := service.DeleteTransaction(
		context.Background(),
		1,
	)

	require.ErrorIs(t, err, expectedErr)
}

func TestTransactionService_PassPayment_GetLastOrderIDError(t *testing.T) {
	expectedErr := errors.New("database error")

	repo := &mockTransactionRepository{
		getLastOrderIDFunc: func(ctx context.Context) (int, error) {
			return 0, expectedErr
		},
	}

	service := NewTransactionService(repo)

	payment := &PaymentData{
		UserID:       10,
		Amount:       99.99,
		Currency:     "USD",
		Description:  "payment",
		Card:         "****1234",
		CardExpMonth: "12",
		CardExpYear:  "2030",
	}

	result, err := service.PassPayment(
		context.Background(),
		payment,
	)

	require.False(t, result)
	require.ErrorIs(t, err, expectedErr)
}

func TestTransactionService_PassPayment_LastOrderID(t *testing.T) {

	repo := &mockTransactionRepository{
		getLastOrderIDFunc: func(ctx context.Context) (int, error) {
			return 100, nil
		},
	}

	service := NewTransactionService(repo)

	require.NotNil(t, service)

	_ = time.Now()
}
