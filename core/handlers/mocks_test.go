package handlers

import (
	service "FakeDetectionGo/core/services"
	"context"

	"FakeDetectionGo/core/models"

	"github.com/stretchr/testify/mock"
)

type MockCheckService struct {
	mock.Mock
}

func (m *MockCheckService) GetChecks(
	ctx context.Context,
) ([]models.Check, error) {
	args := m.Called(ctx)

	var checks []models.Check
	if args.Get(0) != nil {
		checks = args.Get(0).([]models.Check)
	}

	return checks, args.Error(1)
}

func (m *MockCheckService) GetCheckByID(
	ctx context.Context,
	id int,
) (*models.Check, error) {
	args := m.Called(ctx, id)

	var check *models.Check
	if args.Get(0) != nil {
		check = args.Get(0).(*models.Check)
	}

	return check, args.Error(1)
}

func (m *MockCheckService) GetChecksByUserID(
	ctx context.Context,
	userID int,
) ([]models.Check, error) {
	args := m.Called(ctx, userID)

	var checks []models.Check
	if args.Get(0) != nil {
		checks = args.Get(0).([]models.Check)
	}

	return checks, args.Error(1)
}

func (m *MockCheckService) AddCheck(
	ctx context.Context,
	check *models.Check,
) error {
	args := m.Called(ctx, check)
	return args.Error(0)
}

func (m *MockCheckService) PassCheck(
	ctx context.Context,
	userID int,
	userInput string,
) (string, error) {
	args := m.Called(ctx, userID, userInput)
	return args.String(0), args.Error(1)
}

func (m *MockCheckService) UpdateCheck(
	ctx context.Context,
	check *models.Check,
) error {
	args := m.Called(ctx, check)
	return args.Error(0)
}

func (m *MockCheckService) DeleteCheck(
	ctx context.Context,
	id int,
) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ----------------------------------------------------

type MockSiteTokenService struct {
	mock.Mock
}

func (m *MockSiteTokenService) SaveToken(
	ctx context.Context,
	userID int,
	token string,
) error {
	args := m.Called(ctx, userID, token)
	return args.Error(0)
}

// ----------------------------------------------------

type MockSubscriptionService struct {
	mock.Mock
}

func (m *MockSubscriptionService) GetSubscriptions(
	ctx context.Context,
) ([]models.Subscription, error) {
	args := m.Called(ctx)

	var subscriptions []models.Subscription
	if args.Get(0) != nil {
		subscriptions = args.Get(0).([]models.Subscription)
	}

	return subscriptions, args.Error(1)
}

func (m *MockSubscriptionService) GetSubscriptionByID(
	ctx context.Context,
	id int,
) (*models.Subscription, error) {
	args := m.Called(ctx, id)

	var subscription *models.Subscription
	if args.Get(0) != nil {
		subscription = args.Get(0).(*models.Subscription)
	}

	return subscription, args.Error(1)
}

func (m *MockSubscriptionService) GetSubscriptionsByUserID(
	ctx context.Context,
	userID int,
) ([]models.Subscription, error) {
	args := m.Called(ctx, userID)

	var subscriptions []models.Subscription
	if args.Get(0) != nil {
		subscriptions = args.Get(0).([]models.Subscription)
	}

	return subscriptions, args.Error(1)
}

func (m *MockSubscriptionService) CreateSubscription(
	ctx context.Context,
	subscription *models.Subscription,
) error {
	args := m.Called(ctx, subscription)
	return args.Error(0)
}

func (m *MockSubscriptionService) UpdateSubscription(
	ctx context.Context,
	subscription *models.Subscription,
) error {
	args := m.Called(ctx, subscription)
	return args.Error(0)
}

func (m *MockSubscriptionService) DeleteSubscription(
	ctx context.Context,
	id int,
) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

// ----------------------------------------------------

type MockTransactionService struct {
	mock.Mock
}

func (m *MockTransactionService) GetTransactions(
	ctx context.Context,
) ([]models.Transaction, error) {
	args := m.Called(ctx)

	var transactions []models.Transaction
	if args.Get(0) != nil {
		transactions = args.Get(0).([]models.Transaction)
	}

	return transactions, args.Error(1)
}

func (m *MockTransactionService) GetTransactionByID(
	ctx context.Context,
	id int,
) (*models.Transaction, error) {
	args := m.Called(ctx, id)

	var transaction *models.Transaction
	if args.Get(0) != nil {
		transaction = args.Get(0).(*models.Transaction)
	}

	return transaction, args.Error(1)
}

func (m *MockTransactionService) GetTransactionsByUserID(
	ctx context.Context,
	userID int,
) ([]models.Transaction, error) {
	args := m.Called(ctx, userID)

	var transactions []models.Transaction
	if args.Get(0) != nil {
		transactions = args.Get(0).([]models.Transaction)
	}

	return transactions, args.Error(1)
}

func (m *MockTransactionService) AddTransaction(
	ctx context.Context,
	transaction *models.Transaction,
) error {
	args := m.Called(ctx, transaction)
	return args.Error(0)
}

func (m *MockTransactionService) UpdateTransaction(
	ctx context.Context,
	transaction *models.Transaction,
) error {
	args := m.Called(ctx, transaction)
	return args.Error(0)
}

func (m *MockTransactionService) DeleteTransaction(
	ctx context.Context,
	id int,
) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockTransactionService) PassPayment(
	ctx context.Context,
	payment *service.PaymentData,
) (bool, error) {
	args := m.Called(ctx, payment)
	return args.Bool(0), args.Error(1)
}
