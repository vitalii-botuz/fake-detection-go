package repository

import (
	"context"
	"errors"
	"time"

	"FakeDetectionGo/core/database/queries"
	"FakeDetectionGo/core/models"

	"github.com/jackc/pgx/v5"
)

var ErrTransactionNotFound = errors.New("transaction not found")

type TransactionRepository interface {
	GetTransactions(ctx context.Context) ([]models.Transaction, error)
	GetTransactionByID(ctx context.Context, id int) (*models.Transaction, error)
	GetTransactionsByUserID(ctx context.Context, userID int) ([]models.Transaction, error)
	GetLastOrderID(ctx context.Context) (int, error)
	CreateTransaction(ctx context.Context, transaction *models.Transaction) error
	UpdateTransaction(ctx context.Context, transaction *models.Transaction) error
	DeleteTransaction(ctx context.Context, id int) error
	CreateSubscription(ctx context.Context, userID int) error
}

type transactionRepository struct {
	db DB
}

func NewTransactionRepository(db DB) TransactionRepository {
	return &transactionRepository{
		db: db,
	}
}

func (r *transactionRepository) GetTransactions(
	ctx context.Context,
) ([]models.Transaction, error) {

	rows, err := r.db.Query(
		ctx,
		queries.GetTransactions,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var transactions []models.Transaction

	for rows.Next() {
		var transaction models.Transaction

		err := rows.Scan(
			&transaction.ID,
			&transaction.UserID,
			&transaction.OrderID,
			&transaction.Amount,
			&transaction.Currency,
			&transaction.Status,
			&transaction.Description,
			&transaction.Card,
			&transaction.CreatedAt,
			&transaction.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		transactions = append(transactions, transaction)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}

func (r *transactionRepository) GetTransactionByID(
	ctx context.Context,
	id int,
) (*models.Transaction, error) {

	var transaction models.Transaction

	err := r.db.QueryRow(
		ctx,
		queries.GetTransactionByID,
		id,
	).Scan(
		&transaction.ID,
		&transaction.UserID,
		&transaction.OrderID,
		&transaction.Amount,
		&transaction.Currency,
		&transaction.Status,
		&transaction.Description,
		&transaction.Card,
		&transaction.CreatedAt,
		&transaction.UpdatedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrTransactionNotFound
	}

	if err != nil {
		return nil, err
	}

	return &transaction, nil
}

func (r *transactionRepository) GetTransactionsByUserID(
	ctx context.Context,
	userID int,
) ([]models.Transaction, error) {

	rows, err := r.db.Query(
		ctx,
		queries.GetTransactionsByUserID,
		userID,
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var transactions []models.Transaction

	for rows.Next() {
		var transaction models.Transaction

		err := rows.Scan(
			&transaction.ID,
			&transaction.UserID,
			&transaction.OrderID,
			&transaction.Amount,
			&transaction.Currency,
			&transaction.Status,
			&transaction.Description,
			&transaction.Card,
			&transaction.CreatedAt,
			&transaction.UpdatedAt,
		)

		if err != nil {
			return nil, err
		}

		transactions = append(transactions, transaction)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return transactions, nil
}

func (r *transactionRepository) GetLastOrderID(
	ctx context.Context,
) (int, error) {

	var orderID int

	err := r.db.QueryRow(
		ctx,
		queries.GetLastOrderID,
	).Scan(&orderID)

	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}

	if err != nil {
		return 0, err
	}

	return orderID, nil
}

func (r *transactionRepository) CreateTransaction(
	ctx context.Context,
	transaction *models.Transaction,
) error {

	_, err := r.db.Exec(
		ctx,
		queries.AddTransaction,
		transaction.UserID,
		transaction.OrderID,
		transaction.Amount,
		transaction.Currency,
		transaction.Status,
		transaction.Description,
		transaction.Card,
	)

	return err
}

func (r *transactionRepository) UpdateTransaction(
	ctx context.Context,
	transaction *models.Transaction,
) error {

	commandTag, err := r.db.Exec(
		ctx,
		queries.UpdateTransaction,
		transaction.ID,
		transaction.OrderID,
		transaction.Amount,
		transaction.Currency,
		transaction.Status,
		transaction.Description,
		transaction.Card,
	)

	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return ErrTransactionNotFound
	}

	return nil
}

func (r *transactionRepository) DeleteTransaction(
	ctx context.Context,
	id int,
) error {

	commandTag, err := r.db.Exec(
		ctx,
		queries.DeleteTransaction,
		id,
	)

	if err != nil {
		return err
	}

	if commandTag.RowsAffected() == 0 {
		return ErrTransactionNotFound
	}

	return nil
}

func (r *transactionRepository) CreateSubscription(
	ctx context.Context,
	userID int,
) error {

	startDate := time.Now()
	endDate := startDate.AddDate(0, 0, 30)

	_, err := r.db.Exec(
		ctx,
		queries.AddSubscription,
		userID,
		startDate,
		endDate,
	)

	return err
}
