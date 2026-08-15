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

func TestSubscriptionRepository_GetAll(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	startDate := time.Now()
	endDate := startDate.AddDate(0, 1, 0)

	rows := pgxmock.NewRows(
		[]string{"id", "user_id", "start_date", "end_date"},
	).
		AddRow(1, 10, startDate, endDate).
		AddRow(2, 20, startDate, endDate)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetSubscriptions)).
		WillReturnRows(rows)

	subscriptions, err := repo.GetAll(context.Background())

	require.NoError(t, err)
	require.Len(t, subscriptions, 2)

	require.Equal(t, 1, subscriptions[0].ID)
	require.Equal(t, 10, subscriptions[0].UserID)

	require.Equal(t, 2, subscriptions[1].ID)
	require.Equal(t, 20, subscriptions[1].UserID)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_GetAll_QueryError(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetSubscriptions)).
		WillReturnError(errors.New("database error"))

	subscriptions, err := repo.GetAll(context.Background())

	require.Error(t, err)
	require.Nil(t, subscriptions)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_GetAll_ScanError(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	rows := pgxmock.NewRows(
		[]string{"id", "user_id", "start_date", "end_date"},
	).
		AddRow("invalid-id", 10, time.Now(), time.Now())

	db.ExpectQuery(regexp.QuoteMeta(queries.GetSubscriptions)).
		WillReturnRows(rows)

	subscriptions, err := repo.GetAll(context.Background())

	require.Error(t, err)
	require.Nil(t, subscriptions)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_GetByID(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	startDate := time.Now()
	endDate := startDate.AddDate(0, 1, 0)

	rows := pgxmock.NewRows(
		[]string{"id", "user_id", "start_date", "end_date"},
	).
		AddRow(1, 10, startDate, endDate)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetSubscriptionByID)).
		WithArgs(1).
		WillReturnRows(rows)

	subscription, err := repo.GetByID(context.Background(), 1)

	require.NoError(t, err)
	require.NotNil(t, subscription)

	require.Equal(t, 1, subscription.ID)
	require.Equal(t, 10, subscription.UserID)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_GetByID_NotFound(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetSubscriptionByID)).
		WithArgs(999).
		WillReturnError(pgx.ErrNoRows)

	subscription, err := repo.GetByID(context.Background(), 999)

	require.ErrorIs(t, err, ErrSubscriptionNotFound)
	require.Nil(t, subscription)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_GetByID_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetSubscriptionByID)).
		WithArgs(1).
		WillReturnError(errors.New("database error"))

	subscription, err := repo.GetByID(context.Background(), 1)

	require.Error(t, err)
	require.Nil(t, subscription)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_GetByUserID(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	startDate := time.Now()
	endDate := startDate.AddDate(0, 1, 0)

	rows := pgxmock.NewRows(
		[]string{"id", "user_id", "start_date", "end_date"},
	).
		AddRow(1, 10, startDate, endDate).
		AddRow(2, 10, startDate, endDate)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetSubscriptionsByUserID)).
		WithArgs(10).
		WillReturnRows(rows)

	subscriptions, err := repo.GetByUserID(context.Background(), 10)

	require.NoError(t, err)
	require.Len(t, subscriptions, 2)
	require.Equal(t, 10, subscriptions[0].UserID)
	require.Equal(t, 10, subscriptions[1].UserID)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_GetByUserID_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetSubscriptionsByUserID)).
		WithArgs(10).
		WillReturnError(errors.New("database error"))

	subscriptions, err := repo.GetByUserID(context.Background(), 10)

	require.Error(t, err)
	require.Nil(t, subscriptions)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_Create(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	startDate := time.Now()
	endDate := startDate.AddDate(0, 1, 0)

	subscription := &models.Subscription{
		UserID:    10,
		StartDate: startDate,
		EndDate:   endDate,
	}

	db.ExpectExec(regexp.QuoteMeta(queries.AddSubscription)).
		WithArgs(
			subscription.UserID,
			subscription.StartDate,
			subscription.EndDate,
		).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	err = repo.Create(context.Background(), subscription)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_Create_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	startDate := time.Now()
	endDate := startDate.AddDate(0, 1, 0)

	subscription := &models.Subscription{
		UserID:    10,
		StartDate: startDate,
		EndDate:   endDate,
	}

	db.ExpectExec(regexp.QuoteMeta(queries.AddSubscription)).
		WithArgs(10, startDate, endDate).
		WillReturnError(errors.New("database error"))

	err = repo.Create(context.Background(), subscription)

	require.Error(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_Update(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	startDate := time.Now()
	endDate := startDate.AddDate(0, 1, 0)

	subscription := &models.Subscription{
		ID:        1,
		StartDate: startDate,
		EndDate:   endDate,
	}

	db.ExpectExec(regexp.QuoteMeta(queries.UpdateSubscription)).
		WithArgs(
			1,
			startDate,
			endDate,
		).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err = repo.Update(context.Background(), subscription)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_Update_NotFound(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	startDate := time.Now()
	endDate := startDate.AddDate(0, 1, 0)

	subscription := &models.Subscription{
		ID:        999,
		StartDate: startDate,
		EndDate:   endDate,
	}

	db.ExpectExec(regexp.QuoteMeta(queries.UpdateSubscription)).
		WithArgs(999, startDate, endDate).
		WillReturnResult(pgxmock.NewResult("UPDATE", 0))

	err = repo.Update(context.Background(), subscription)

	require.ErrorIs(t, err, ErrSubscriptionNotFound)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_Update_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	startDate := time.Now()
	endDate := startDate.AddDate(0, 1, 0)

	subscription := &models.Subscription{
		ID:        1,
		StartDate: startDate,
		EndDate:   endDate,
	}

	db.ExpectExec(regexp.QuoteMeta(queries.UpdateSubscription)).
		WithArgs(1, startDate, endDate).
		WillReturnError(errors.New("database error"))

	err = repo.Update(context.Background(), subscription)

	require.Error(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_Delete(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.DeleteSubscription)).
		WithArgs(1).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))

	err = repo.Delete(context.Background(), 1)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_Delete_NotFound(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.DeleteSubscription)).
		WithArgs(999).
		WillReturnResult(pgxmock.NewResult("DELETE", 0))

	err = repo.Delete(context.Background(), 999)

	require.ErrorIs(t, err, ErrSubscriptionNotFound)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestSubscriptionRepository_Delete_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSubscriptionRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.DeleteSubscription)).
		WithArgs(1).
		WillReturnError(errors.New("database error"))

	err = repo.Delete(context.Background(), 1)

	require.Error(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}
