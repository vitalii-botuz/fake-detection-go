package service

import (
	"context"
	"errors"
	"time"

	"FakeDetectionGo/core/liqpay"
	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/repositories"
)

var ErrTransactionNotFound = errors.New("transaction not found")

type TransactionService interface {
	GetTransactions(ctx context.Context) ([]models.Transaction, error)
	GetTransactionByID(ctx context.Context, id int) (*models.Transaction, error)
	GetTransactionsByUserID(ctx context.Context, userID int) ([]models.Transaction, error)
	AddTransaction(ctx context.Context, transaction *models.Transaction) error
	UpdateTransaction(ctx context.Context, transaction *models.Transaction) error
	DeleteTransaction(ctx context.Context, id int) error
	PassPayment(ctx context.Context, payment *PaymentData) (bool, error)
}

type PaymentData struct {
	UserID       int
	Amount       float64
	Currency     string
	Description  string
	Card         string
	CardExpMonth string
	CardExpYear  string
}

type transactionService struct {
	repository repository.TransactionRepository
}

func NewTransactionService(
	repository repository.TransactionRepository,
) TransactionService {
	return &transactionService{
		repository: repository,
	}
}

func (s *transactionService) GetTransactions(
	ctx context.Context,
) ([]models.Transaction, error) {

	return s.repository.GetTransactions(ctx)
}

func (s *transactionService) GetTransactionByID(
	ctx context.Context,
	id int,
) (*models.Transaction, error) {

	transaction, err := s.repository.GetTransactionByID(
		ctx,
		id,
	)

	if errors.Is(err, repository.ErrTransactionNotFound) {
		return nil, ErrTransactionNotFound
	}

	return transaction, err
}

func (s *transactionService) GetTransactionsByUserID(
	ctx context.Context,
	userID int,
) ([]models.Transaction, error) {

	return s.repository.GetTransactionsByUserID(
		ctx,
		userID,
	)
}

func (s *transactionService) AddTransaction(
	ctx context.Context,
	transaction *models.Transaction,
) error {

	return s.repository.CreateTransaction(
		ctx,
		transaction,
	)
}

func (s *transactionService) UpdateTransaction(
	ctx context.Context,
	transaction *models.Transaction,
) error {

	err := s.repository.UpdateTransaction(
		ctx,
		transaction,
	)

	if errors.Is(err, repository.ErrTransactionNotFound) {
		return ErrTransactionNotFound
	}

	return err
}

func (s *transactionService) DeleteTransaction(
	ctx context.Context,
	id int,
) error {

	err := s.repository.DeleteTransaction(
		ctx,
		id,
	)

	if errors.Is(err, repository.ErrTransactionNotFound) {
		return ErrTransactionNotFound
	}

	return err
}

func (s *transactionService) PassPayment(
	ctx context.Context,
	payment *PaymentData,
) (bool, error) {

	lastOrderID, err := s.repository.GetLastOrderID(ctx)

	if err != nil {
		return false, err
	}

	orderID := lastOrderID + 1

	config := liqpay.LoadConfig()

	result, err := liqpay.ProcessPayment(
		ctx,
		config,
		orderID,
		payment.Amount,
		payment.Currency,
		payment.Description,
		payment.Card,
		payment.CardExpMonth,
		payment.CardExpYear,
	)

	if err != nil {
		return false, err
	}

	transaction := &models.Transaction{
		UserID:      payment.UserID,
		OrderID:     orderID,
		Amount:      payment.Amount,
		Currency:    payment.Currency,
		Status:      &result,
		Description: &payment.Description,
		Card:        &payment.Card,
	}

	if err := s.repository.CreateTransaction(
		ctx,
		transaction,
	); err != nil {
		return false, err
	}

	if result != "success" {
		return false, nil
	}

	startDate := time.Now()
	endDate := startDate.AddDate(0, 0, 30)

	_ = startDate
	_ = endDate

	if err := s.repository.CreateSubscription(
		ctx,
		payment.UserID,
	); err != nil {
		return false, err
	}

	return true, nil
}
