package service

import (
	"context"

	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/repositories"
)

type mockCheckRepository struct {
	getAllFunc      func(context.Context) ([]models.Check, error)
	getByIDFunc     func(context.Context, int) (*models.Check, error)
	getByUserIDFunc func(context.Context, int) ([]models.Check, error)
	createFunc      func(context.Context, *models.Check) error
	updateFunc      func(context.Context, *models.Check) error
	deleteFunc      func(context.Context, int) error
}

func (m *mockCheckRepository) GetAll(ctx context.Context) ([]models.Check, error) {
	if m.getAllFunc != nil {
		return m.getAllFunc(ctx)
	}
	return nil, nil
}

func (m *mockCheckRepository) GetByID(
	ctx context.Context,
	id int,
) (*models.Check, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockCheckRepository) GetByUserID(
	ctx context.Context,
	userID int,
) ([]models.Check, error) {
	if m.getByUserIDFunc != nil {
		return m.getByUserIDFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockCheckRepository) Create(
	ctx context.Context,
	check *models.Check,
) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, check)
	}
	return nil
}

func (m *mockCheckRepository) Update(
	ctx context.Context,
	check *models.Check,
) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, check)
	}
	return nil
}

func (m *mockCheckRepository) Delete(
	ctx context.Context,
	id int,
) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, id)
	}
	return nil
}

var _ repository.CheckRepository = (*mockCheckRepository)(nil)

// =========================
// Generator Mock
// =========================

type mockGenerator struct {
	generateFunc func(context.Context, string) (string, error)
}

func (m *mockGenerator) Generate(
	ctx context.Context,
	input string,
) (string, error) {
	if m.generateFunc != nil {
		return m.generateFunc(ctx, input)
	}
	return "", nil
}

// =========================
// Site Token Repository Mock
// =========================

type mockSiteTokenRepository struct {
	saveTokenFunc func(context.Context, int, string) error
}

func (m *mockSiteTokenRepository) SaveToken(
	ctx context.Context,
	userID int,
	token string,
) error {
	if m.saveTokenFunc != nil {
		return m.saveTokenFunc(ctx, userID, token)
	}
	return nil
}

var _ repository.SiteTokenRepository = (*mockSiteTokenRepository)(nil)

// =========================
// Subscription Repository Mock
// =========================

type mockSubscriptionRepository struct {
	getAllFunc      func(context.Context) ([]models.Subscription, error)
	getByIDFunc     func(context.Context, int) (*models.Subscription, error)
	getByUserIDFunc func(context.Context, int) ([]models.Subscription, error)
	createFunc      func(context.Context, *models.Subscription) error
	updateFunc      func(context.Context, *models.Subscription) error
	deleteFunc      func(context.Context, int) error
}

func (m *mockSubscriptionRepository) GetAll(
	ctx context.Context,
) ([]models.Subscription, error) {
	if m.getAllFunc != nil {
		return m.getAllFunc(ctx)
	}
	return nil, nil
}

func (m *mockSubscriptionRepository) GetByID(
	ctx context.Context,
	id int,
) (*models.Subscription, error) {
	if m.getByIDFunc != nil {
		return m.getByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockSubscriptionRepository) GetByUserID(
	ctx context.Context,
	userID int,
) ([]models.Subscription, error) {
	if m.getByUserIDFunc != nil {
		return m.getByUserIDFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockSubscriptionRepository) Create(
	ctx context.Context,
	subscription *models.Subscription,
) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, subscription)
	}
	return nil
}

func (m *mockSubscriptionRepository) Update(
	ctx context.Context,
	subscription *models.Subscription,
) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, subscription)
	}
	return nil
}

func (m *mockSubscriptionRepository) Delete(
	ctx context.Context,
	id int,
) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, id)
	}
	return nil
}

var _ repository.SubscriptionRepository = (*mockSubscriptionRepository)(nil)

// =========================
// Transaction Repository Mock
// =========================

type mockTransactionRepository struct {
	getTransactionsFunc         func(context.Context) ([]models.Transaction, error)
	getTransactionByIDFunc      func(context.Context, int) (*models.Transaction, error)
	getTransactionsByUserIDFunc func(context.Context, int) ([]models.Transaction, error)
	getLastOrderIDFunc          func(context.Context) (int, error)
	createTransactionFunc       func(context.Context, *models.Transaction) error
	updateTransactionFunc       func(context.Context, *models.Transaction) error
	deleteTransactionFunc       func(context.Context, int) error
	createSubscriptionFunc      func(context.Context, int) error
}

func (m *mockTransactionRepository) GetTransactions(
	ctx context.Context,
) ([]models.Transaction, error) {
	if m.getTransactionsFunc != nil {
		return m.getTransactionsFunc(ctx)
	}
	return nil, nil
}

func (m *mockTransactionRepository) GetTransactionByID(
	ctx context.Context,
	id int,
) (*models.Transaction, error) {
	if m.getTransactionByIDFunc != nil {
		return m.getTransactionByIDFunc(ctx, id)
	}
	return nil, nil
}

func (m *mockTransactionRepository) GetTransactionsByUserID(
	ctx context.Context,
	userID int,
) ([]models.Transaction, error) {
	if m.getTransactionsByUserIDFunc != nil {
		return m.getTransactionsByUserIDFunc(ctx, userID)
	}
	return nil, nil
}

func (m *mockTransactionRepository) GetLastOrderID(
	ctx context.Context,
) (int, error) {
	if m.getLastOrderIDFunc != nil {
		return m.getLastOrderIDFunc(ctx)
	}
	return 0, nil
}

func (m *mockTransactionRepository) CreateTransaction(
	ctx context.Context,
	transaction *models.Transaction,
) error {
	if m.createTransactionFunc != nil {
		return m.createTransactionFunc(ctx, transaction)
	}
	return nil
}

func (m *mockTransactionRepository) UpdateTransaction(
	ctx context.Context,
	transaction *models.Transaction,
) error {
	if m.updateTransactionFunc != nil {
		return m.updateTransactionFunc(ctx, transaction)
	}
	return nil
}

func (m *mockTransactionRepository) DeleteTransaction(
	ctx context.Context,
	id int,
) error {
	if m.deleteTransactionFunc != nil {
		return m.deleteTransactionFunc(ctx, id)
	}
	return nil
}

func (m *mockTransactionRepository) CreateSubscription(
	ctx context.Context,
	userID int,
) error {
	if m.createSubscriptionFunc != nil {
		return m.createSubscriptionFunc(ctx, userID)
	}
	return nil
}

var _ repository.TransactionRepository = (*mockTransactionRepository)(nil)
