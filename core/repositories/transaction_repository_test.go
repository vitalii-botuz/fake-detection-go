package repository

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"FakeDetectionGo/core/database/queries"
	"FakeDetectionGo/core/models"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

func TestTransactionRepository_GetTransactions(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	now := time.Now()

	status := "success"
	description := "payment"
	card := "****1234"

	rows := pgxmock.NewRows([]string{
		"id",
		"user_id",
		"order_id",
		"amount",
		"currency",
		"status",
		"description",
		"card",
		"created_at",
		"updated_at",
	}).
		AddRow(
			1,
			10,
			100,
			99.99,
			"USD",
			&status,
			&description,
			&card,
			now,
			now,
		)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetTransactions)).
		WillReturnRows(rows)

	transactions, err := repo.GetTransactions(context.Background())

	require.NoError(t, err)
	require.Len(t, transactions, 1)

	require.Equal(t, 1, transactions[0].ID)
	require.Equal(t, 10, transactions[0].UserID)
	require.Equal(t, 100, transactions[0].OrderID)
	require.Equal(t, 99.99, transactions[0].Amount)
	require.Equal(t, "USD", transactions[0].Currency)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_GetTransactions_QueryError(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetTransactions)).
		WillReturnError(errors.New("database error"))

	transactions, err := repo.GetTransactions(context.Background())

	require.Error(t, err)
	require.Nil(t, transactions)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_GetTransactions_ScanError(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	rows := pgxmock.NewRows([]string{
		"id",
		"user_id",
		"order_id",
		"amount",
		"currency",
		"status",
		"description",
		"card",
		"created_at",
		"updated_at",
	}).AddRow(
		"invalid-id",
		10,
		100,
		99.99,
		"USD",
		nil,
		nil,
		nil,
		time.Now(),
		time.Now(),
	)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetTransactions)).
		WillReturnRows(rows)

	transactions, err := repo.GetTransactions(context.Background())

	require.Error(t, err)
	require.Nil(t, transactions)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_GetTransactionByID(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	now := time.Now()

	status := "success"
	description := "payment"
	card := "****1234"

	rows := pgxmock.NewRows([]string{
		"id",
		"user_id",
		"order_id",
		"amount",
		"currency",
		"status",
		"description",
		"card",
		"created_at",
		"updated_at",
	}).AddRow(
		1,
		10,
		100,
		99.99,
		"USD",
		&status,
		&description,
		&card,
		now,
		now,
	)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetTransactionByID)).
		WithArgs(1).
		WillReturnRows(rows)

	transaction, err := repo.GetTransactionByID(context.Background(), 1)

	require.NoError(t, err)
	require.NotNil(t, transaction)

	require.Equal(t, 1, transaction.ID)
	require.Equal(t, 10, transaction.UserID)
	require.Equal(t, 100, transaction.OrderID)
	require.Equal(t, 99.99, transaction.Amount)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_GetTransactionByID_NotFound(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetTransactionByID)).
		WithArgs(999).
		WillReturnError(pgx.ErrNoRows)

	transaction, err := repo.GetTransactionByID(context.Background(), 999)

	require.ErrorIs(t, err, ErrTransactionNotFound)
	require.Nil(t, transaction)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_GetTransactionByID_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetTransactionByID)).
		WithArgs(1).
		WillReturnError(errors.New("database error"))

	transaction, err := repo.GetTransactionByID(context.Background(), 1)

	require.Error(t, err)
	require.Nil(t, transaction)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_GetTransactionsByUserID(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	now := time.Now()

	rows := pgxmock.NewRows([]string{
		"id",
		"user_id",
		"order_id",
		"amount",
		"currency",
		"status",
		"description",
		"card",
		"created_at",
		"updated_at",
	}).
		AddRow(
			1,
			10,
			100,
			99.99,
			"USD",
			nil,
			nil,
			nil,
			now,
			now,
		).
		AddRow(
			2,
			10,
			101,
			49.99,
			"EUR",
			nil,
			nil,
			nil,
			now,
			now,
		)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetTransactionsByUserID)).
		WithArgs(10).
		WillReturnRows(rows)

	transactions, err := repo.GetTransactionsByUserID(context.Background(), 10)

	require.NoError(t, err)
	require.Len(t, transactions, 2)
	require.Equal(t, 10, transactions[0].UserID)
	require.Equal(t, 10, transactions[1].UserID)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_GetTransactionsByUserID_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetTransactionsByUserID)).
		WithArgs(10).
		WillReturnError(errors.New("database error"))

	transactions, err := repo.GetTransactionsByUserID(context.Background(), 10)

	require.Error(t, err)
	require.Nil(t, transactions)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_GetLastOrderID(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	rows := pgxmock.NewRows([]string{"order_id"}).
		AddRow(123)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetLastOrderID)).
		WillReturnRows(rows)

	orderID, err := repo.GetLastOrderID(context.Background())

	require.NoError(t, err)
	require.Equal(t, 123, orderID)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_GetLastOrderID_NoRows(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetLastOrderID)).
		WillReturnError(pgx.ErrNoRows)

	orderID, err := repo.GetLastOrderID(context.Background())

	require.NoError(t, err)
	require.Equal(t, 0, orderID)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_GetLastOrderID_Null(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	rows := pgxmock.NewRows([]string{"order_id"}).
		AddRow(nil)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetLastOrderID)).
		WillReturnRows(rows)

	orderID, err := repo.GetLastOrderID(context.Background())

	require.NoError(t, err)
	require.Equal(t, 0, orderID)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_GetLastOrderID_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetLastOrderID)).
		WillReturnError(errors.New("database error"))

	orderID, err := repo.GetLastOrderID(context.Background())

	require.Error(t, err)
	require.Equal(t, 0, orderID)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_CreateTransaction(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	status := "success"
	description := "payment"
	card := "****1234"

	transaction := &models.Transaction{
		UserID:      10,
		OrderID:     100,
		Amount:      99.99,
		Currency:    "USD",
		Status:      &status,
		Description: &description,
		Card:        &card,
	}

	db.ExpectExec(regexp.QuoteMeta(queries.AddTransaction)).
		WithArgs(
			transaction.UserID,
			transaction.OrderID,
			transaction.Amount,
			transaction.Currency,
			transaction.Status,
			transaction.Description,
			transaction.Card,
		).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	err = repo.CreateTransaction(context.Background(), transaction)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_CreateTransaction_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	transaction := &models.Transaction{
		UserID:   10,
		OrderID:  100,
		Amount:   99.99,
		Currency: "USD",
	}

	db.ExpectExec(regexp.QuoteMeta(queries.AddTransaction)).
		WithArgs(
			10,
			100,
			99.99,
			"USD",
			transaction.Status,
			transaction.Description,
			transaction.Card,
		).
		WillReturnError(errors.New("database error"))

	err = repo.CreateTransaction(context.Background(), transaction)

	require.Error(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_UpdateTransaction(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	transaction := &models.Transaction{
		ID:       1,
		OrderID:  100,
		Amount:   150,
		Currency: "USD",
	}

	db.ExpectExec(regexp.QuoteMeta(queries.UpdateTransaction)).
		WithArgs(
			1,
			100,
			150.0,
			"USD",
			transaction.Status,
			transaction.Description,
			transaction.Card,
		).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err = repo.UpdateTransaction(context.Background(), transaction)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_UpdateTransaction_NotFound(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	transaction := &models.Transaction{
		ID:       999,
		OrderID:  100,
		Amount:   150,
		Currency: "USD",
	}

	db.ExpectExec(regexp.QuoteMeta(queries.UpdateTransaction)).
		WithArgs(
			999,
			100,
			150.0,
			"USD",
			transaction.Status,
			transaction.Description,
			transaction.Card,
		).
		WillReturnResult(pgxmock.NewResult("UPDATE", 0))

	err = repo.UpdateTransaction(context.Background(), transaction)

	require.ErrorIs(t, err, ErrTransactionNotFound)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_UpdateTransaction_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	transaction := &models.Transaction{
		ID:       1,
		OrderID:  100,
		Amount:   150,
		Currency: "USD",
	}

	db.ExpectExec(regexp.QuoteMeta(queries.UpdateTransaction)).
		WithArgs(
			1,
			100,
			150.0,
			"USD",
			transaction.Status,
			transaction.Description,
			transaction.Card,
		).
		WillReturnError(errors.New("database error"))

	err = repo.UpdateTransaction(context.Background(), transaction)

	require.Error(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_DeleteTransaction(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.DeleteTransaction)).
		WithArgs(1).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))

	err = repo.DeleteTransaction(context.Background(), 1)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_DeleteTransaction_NotFound(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.DeleteTransaction)).
		WithArgs(999).
		WillReturnResult(pgxmock.NewResult("DELETE", 0))

	err = repo.DeleteTransaction(context.Background(), 999)

	require.ErrorIs(t, err, ErrTransactionNotFound)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_DeleteTransaction_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.DeleteTransaction)).
		WithArgs(1).
		WillReturnError(errors.New("database error"))

	err = repo.DeleteTransaction(context.Background(), 1)

	require.Error(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_CreateSubscription(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.AddSubscription)).
		WithArgs(
			10,
			pgxmock.AnyArg(),
			pgxmock.AnyArg(),
		).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	err = repo.CreateSubscription(context.Background(), 10)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestTransactionRepository_CreateSubscription_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewTransactionRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.AddSubscription)).
		WithArgs(
			10,
			pgxmock.AnyArg(),
			pgxmock.AnyArg(),
		).
		WillReturnError(errors.New("database error"))

	err = repo.CreateSubscription(context.Background(), 10)

	require.Error(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}
