package repository

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"FakeDetectionGo/core/database/queries"
	"FakeDetectionGo/core/models"

	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

func TestCheckRepository_GetAll(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	rows := pgxmock.NewRows(
		[]string{"id", "user_id", "user_input", "check_result"},
	).
		AddRow(1, 10, "hello", "fake").
		AddRow(2, 10, "world", "real")

	db.ExpectQuery(regexp.QuoteMeta(queries.GetChecks)).
		WillReturnRows(rows)

	checks, err := repo.GetAll(context.Background())

	require.NoError(t, err)
	require.Len(t, checks, 2)

	require.Equal(t, models.Check{
		ID:          1,
		UserID:      10,
		UserInput:   "hello",
		CheckResult: "fake",
	}, checks[0])

	require.Equal(t, models.Check{
		ID:          2,
		UserID:      10,
		UserInput:   "world",
		CheckResult: "real",
	}, checks[1])

	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_GetAll_QueryError(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetChecks)).
		WillReturnError(errors.New("database error"))

	checks, err := repo.GetAll(context.Background())

	require.Error(t, err)
	require.Nil(t, checks)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_GetAll_ScanError(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	rows := pgxmock.NewRows(
		[]string{"id", "user_id", "user_input", "check_result"},
	).
		AddRow("invalid-id", 10, "hello", "fake")

	db.ExpectQuery(regexp.QuoteMeta(queries.GetChecks)).
		WillReturnRows(rows)

	checks, err := repo.GetAll(context.Background())

	require.Error(t, err)
	require.Nil(t, checks)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_GetAll_RowsError(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	rows := pgxmock.NewRows(
		[]string{"id", "user_id", "user_input", "check_result"},
	).
		AddRow(1, 10, "hello", "fake").
		AddRow(2, 10, "world", "real").
		RowError(1, errors.New("row error"))

	db.ExpectQuery(regexp.QuoteMeta(queries.GetChecks)).
		WillReturnRows(rows)

	checks, err := repo.GetAll(context.Background())

	require.Error(t, err)
	require.Nil(t, checks)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_GetByID(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	rows := pgxmock.NewRows(
		[]string{"id", "user_id", "user_input", "check_result"},
	).
		AddRow(1, 10, "hello", "fake")

	db.ExpectQuery(regexp.QuoteMeta(queries.GetCheckByID)).
		WithArgs(1).
		WillReturnRows(rows)

	check, err := repo.GetByID(context.Background(), 1)

	require.NoError(t, err)
	require.NotNil(t, check)

	require.Equal(t, 1, check.ID)
	require.Equal(t, 10, check.UserID)
	require.Equal(t, "hello", check.UserInput)
	require.Equal(t, "fake", check.CheckResult)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_GetByID_NotFound(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetCheckByID)).
		WithArgs(999).
		WillReturnError(pgx.ErrNoRows)

	check, err := repo.GetByID(context.Background(), 999)

	require.ErrorIs(t, err, ErrCheckNotFound)
	require.Nil(t, check)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_GetByID_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetCheckByID)).
		WithArgs(1).
		WillReturnError(errors.New("database error"))

	check, err := repo.GetByID(context.Background(), 1)

	require.Error(t, err)
	require.Nil(t, check)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_GetByUserID(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	rows := pgxmock.NewRows(
		[]string{"id", "user_id", "user_input", "check_result"},
	).
		AddRow(1, 10, "hello", "fake").
		AddRow(2, 10, "world", "real")

	db.ExpectQuery(regexp.QuoteMeta(queries.GetChecksByUserID)).
		WithArgs(10).
		WillReturnRows(rows)

	checks, err := repo.GetByUserID(context.Background(), 10)

	require.NoError(t, err)
	require.Len(t, checks, 2)
	require.Equal(t, 10, checks[0].UserID)
	require.Equal(t, 10, checks[1].UserID)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_GetByUserID_QueryError(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetChecksByUserID)).
		WithArgs(10).
		WillReturnError(errors.New("database error"))

	checks, err := repo.GetByUserID(context.Background(), 10)

	require.Error(t, err)
	require.Nil(t, checks)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_GetByUserID_ScanError(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	rows := pgxmock.NewRows(
		[]string{"id", "user_id", "user_input", "check_result"},
	).
		AddRow("invalid-id", 10, "hello", "fake")

	db.ExpectQuery(regexp.QuoteMeta(queries.GetChecksByUserID)).
		WithArgs(10).
		WillReturnRows(rows)

	checks, err := repo.GetByUserID(context.Background(), 10)

	require.Error(t, err)
	require.Nil(t, checks)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_Create(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	check := &models.Check{
		UserID:      10,
		UserInput:   "hello",
		CheckResult: "fake",
	}

	db.ExpectExec(regexp.QuoteMeta(queries.AddCheck)).
		WithArgs(
			check.UserID,
			check.UserInput,
			check.CheckResult,
		).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	err = repo.Create(context.Background(), check)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_Create_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	check := &models.Check{
		UserID:      10,
		UserInput:   "hello",
		CheckResult: "fake",
	}

	db.ExpectExec(regexp.QuoteMeta(queries.AddCheck)).
		WithArgs(10, "hello", "fake").
		WillReturnError(errors.New("database error"))

	err = repo.Create(context.Background(), check)

	require.Error(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_Update(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	check := &models.Check{
		ID:          1,
		UserInput:   "updated",
		CheckResult: "real",
	}

	db.ExpectExec(regexp.QuoteMeta(queries.UpdateCheck)).
		WithArgs(
			check.UserInput,
			check.CheckResult,
			check.ID,
		).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err = repo.Update(context.Background(), check)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_Update_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	check := &models.Check{
		ID:          1,
		UserInput:   "updated",
		CheckResult: "real",
	}

	db.ExpectExec(regexp.QuoteMeta(queries.UpdateCheck)).
		WithArgs("updated", "real", 1).
		WillReturnError(errors.New("database error"))

	err = repo.Update(context.Background(), check)

	require.Error(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_Delete(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.RemoveCheck)).
		WithArgs(1).
		WillReturnResult(pgxmock.NewResult("DELETE", 1))

	err = repo.Delete(context.Background(), 1)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_Delete_NotFound(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.RemoveCheck)).
		WithArgs(999).
		WillReturnResult(pgxmock.NewResult("DELETE", 0))

	err = repo.Delete(context.Background(), 999)

	require.ErrorIs(t, err, ErrCheckNotFound)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestCheckRepository_Delete_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewCheckRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.RemoveCheck)).
		WithArgs(1).
		WillReturnError(errors.New("database error"))

	err = repo.Delete(context.Background(), 1)

	require.Error(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}
