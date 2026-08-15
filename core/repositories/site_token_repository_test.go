package repository

import (
	"context"
	"errors"
	"regexp"
	"testing"

	"FakeDetectionGo/core/database/queries"

	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

func TestSiteTokenRepository_SaveToken(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSiteTokenRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.SaveToken)).
		WithArgs(10, "site-token").
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	err = repo.SaveToken(
		context.Background(),
		10,
		"site-token",
	)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestSiteTokenRepository_SaveToken_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewSiteTokenRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.SaveToken)).
		WithArgs(10, "site-token").
		WillReturnError(errors.New("database error"))

	err = repo.SaveToken(
		context.Background(),
		10,
		"site-token",
	)

	require.Error(t, err)
	require.Contains(t, err.Error(), "save site token")

	require.NoError(t, db.ExpectationsWereMet())
}
