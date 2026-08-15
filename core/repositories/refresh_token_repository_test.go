package repository

import (
	"context"
	"errors"
	"regexp"
	"testing"
	"time"

	"FakeDetectionGo/core/database/queries"
	"FakeDetectionGo/core/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/pashagolub/pgxmock/v4"
	"github.com/stretchr/testify/require"
)

func TestRefreshTokenRepository_Create(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewRefreshTokenRepository(db)

	familyID := uuid.New()
	expiresAt := time.Now().Add(24 * time.Hour)

	token := &models.RefreshToken{
		UserID:    10,
		TokenHash: "hash",
		FamilyID:  familyID,
		ExpiresAt: expiresAt,
	}

	db.ExpectExec(regexp.QuoteMeta(queries.CreateRefreshToken)).
		WithArgs(
			token.UserID,
			token.TokenHash,
			token.FamilyID,
			token.ExpiresAt,
		).
		WillReturnResult(pgxmock.NewResult("INSERT", 1))

	err = repo.Create(context.Background(), token)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestRefreshTokenRepository_Create_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewRefreshTokenRepository(db)

	familyID := uuid.New()
	expiresAt := time.Now().Add(24 * time.Hour)

	token := &models.RefreshToken{
		UserID:    10,
		TokenHash: "hash",
		FamilyID:  familyID,
		ExpiresAt: expiresAt,
	}

	db.ExpectExec(regexp.QuoteMeta(queries.CreateRefreshToken)).
		WithArgs(10, "hash", familyID, expiresAt).
		WillReturnError(errors.New("database error"))

	err = repo.Create(context.Background(), token)

	require.Error(t, err)
	require.Contains(t, err.Error(), "create refresh token")
	require.NoError(t, db.ExpectationsWereMet())
}

func TestRefreshTokenRepository_GetByHash(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewRefreshTokenRepository(db)

	familyID := uuid.New()
	expiresAt := time.Now().Add(24 * time.Hour)
	createdAt := time.Now()

	rows := pgxmock.NewRows([]string{
		"id",
		"user_id",
		"token_hash",
		"family_id",
		"expires_at",
		"created_at",
		"revoked_at",
	}).AddRow(
		int64(1),
		10,
		"hash",
		familyID,
		expiresAt,
		createdAt,
		nil,
	)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetRefreshTokenByHash)).
		WithArgs("hash").
		WillReturnRows(rows)

	token, err := repo.GetByHash(context.Background(), "hash")

	require.NoError(t, err)
	require.NotNil(t, token)

	require.Equal(t, int64(1), token.ID)
	require.Equal(t, 10, token.UserID)
	require.Equal(t, "hash", token.TokenHash)
	require.Equal(t, familyID, token.FamilyID)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestRefreshTokenRepository_GetByHash_NotFound(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewRefreshTokenRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetRefreshTokenByHash)).
		WithArgs("unknown").
		WillReturnError(pgx.ErrNoRows)

	token, err := repo.GetByHash(context.Background(), "unknown")

	require.NoError(t, err)
	require.Nil(t, token)

	require.NoError(t, db.ExpectationsWereMet())
}

func TestRefreshTokenRepository_GetByHash_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewRefreshTokenRepository(db)

	db.ExpectQuery(regexp.QuoteMeta(queries.GetRefreshTokenByHash)).
		WithArgs("hash").
		WillReturnError(errors.New("database error"))

	token, err := repo.GetByHash(context.Background(), "hash")

	require.Error(t, err)
	require.Nil(t, token)
	require.Contains(t, err.Error(), "get refresh token")

	require.NoError(t, db.ExpectationsWereMet())
}

func TestRefreshTokenRepository_Revoke(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewRefreshTokenRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.RevokeRefreshToken)).
		WithArgs(int64(1)).
		WillReturnResult(pgxmock.NewResult("UPDATE", 1))

	err = repo.Revoke(context.Background(), 1)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestRefreshTokenRepository_Revoke_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewRefreshTokenRepository(db)

	db.ExpectExec(regexp.QuoteMeta(queries.RevokeRefreshToken)).
		WithArgs(int64(1)).
		WillReturnError(errors.New("database error"))

	err = repo.Revoke(context.Background(), 1)

	require.Error(t, err)
	require.Contains(t, err.Error(), "revoke refresh token")
	require.NoError(t, db.ExpectationsWereMet())
}

func TestRefreshTokenRepository_RevokeFamily(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewRefreshTokenRepository(db)

	familyID := uuid.New()

	db.ExpectExec(regexp.QuoteMeta(queries.RevokeRefreshTokenFamily)).
		WithArgs(familyID).
		WillReturnResult(pgxmock.NewResult("UPDATE", 2))

	err = repo.RevokeFamily(context.Background(), familyID)

	require.NoError(t, err)
	require.NoError(t, db.ExpectationsWereMet())
}

func TestRefreshTokenRepository_RevokeFamily_Error(t *testing.T) {
	db, err := pgxmock.NewPool()
	require.NoError(t, err)
	defer db.Close()

	repo := NewRefreshTokenRepository(db)

	familyID := uuid.New()

	db.ExpectExec(regexp.QuoteMeta(queries.RevokeRefreshTokenFamily)).
		WithArgs(familyID).
		WillReturnError(errors.New("database error"))

	err = repo.RevokeFamily(context.Background(), familyID)

	require.Error(t, err)
	require.Contains(t, err.Error(), "revoke refresh token family")
	require.NoError(t, db.ExpectationsWereMet())
}
