package repository

import (
	"context"
	"errors"
	"fmt"

	"FakeDetectionGo/core/database/queries"
	"FakeDetectionGo/core/models"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type RefreshTokenRepository interface {
	Create(
		ctx context.Context,
		token *models.RefreshToken,
	) error

	GetByHash(
		ctx context.Context,
		tokenHash string,
	) (*models.RefreshToken, error)

	Revoke(
		ctx context.Context,
		id int64,
	) error

	RevokeFamily(
		ctx context.Context,
		familyID uuid.UUID,
	) error
}

type refreshTokenRepository struct {
	db DB
}

func NewRefreshTokenRepository(db DB) RefreshTokenRepository {
	return &refreshTokenRepository{
		db: db,
	}
}

func (r *refreshTokenRepository) Create(
	ctx context.Context,
	token *models.RefreshToken,
) error {

	_, err := r.db.Exec(
		ctx,
		queries.CreateRefreshToken,
		token.UserID,
		token.TokenHash,
		token.FamilyID,
		token.ExpiresAt,
	)

	if err != nil {
		return fmt.Errorf("create refresh token: %w", err)
	}

	return nil
}

func (r *refreshTokenRepository) GetByHash(
	ctx context.Context,
	tokenHash string,
) (*models.RefreshToken, error) {

	var token models.RefreshToken

	err := r.db.QueryRow(
		ctx,
		queries.GetRefreshTokenByHash,
		tokenHash,
	).Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.FamilyID,
		&token.ExpiresAt,
		&token.CreatedAt,
		&token.RevokedAt,
	)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("get refresh token: %w", err)
	}

	return &token, nil
}

func (r *refreshTokenRepository) Revoke(
	ctx context.Context,
	id int64,
) error {

	_, err := r.db.Exec(
		ctx,
		queries.RevokeRefreshToken,
		id,
	)

	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}

	return nil
}

func (r *refreshTokenRepository) RevokeFamily(
	ctx context.Context,
	familyID uuid.UUID,
) error {

	_, err := r.db.Exec(
		ctx,
		queries.RevokeRefreshTokenFamily,
		familyID,
	)

	if err != nil {
		return fmt.Errorf("revoke refresh token family: %w", err)
	}

	return nil
}
