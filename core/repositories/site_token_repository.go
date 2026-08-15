package repository

import (
	"context"
	"fmt"

	"FakeDetectionGo/core/database/queries"
)

type SiteTokenRepository interface {
	SaveToken(
		ctx context.Context,
		userID int,
		token string,
	) error
}

type siteTokenRepository struct {
	db DB
}

func NewSiteTokenRepository(db DB) SiteTokenRepository {
	return &siteTokenRepository{
		db: db,
	}
}

func (r *siteTokenRepository) SaveToken(
	ctx context.Context,
	userID int,
	token string,
) error {
	query := queries.SaveToken

	_, err := r.db.Exec(
		ctx,
		query,
		userID,
		token,
	)

	if err != nil {
		return fmt.Errorf("save site token: %w", err)
	}

	return nil
}
