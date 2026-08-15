package service

import (
	"context"
	"fmt"

	"FakeDetectionGo/core/repositories"
)

type SiteTokenService interface {
	SaveToken(
		ctx context.Context,
		userID int,
		token string,
	) error
}

type siteTokenService struct {
	repository repository.SiteTokenRepository
}

func NewSiteTokenService(
	repository repository.SiteTokenRepository,
) SiteTokenService {
	return &siteTokenService{
		repository: repository,
	}
}

func (s *siteTokenService) SaveToken(
	ctx context.Context,
	userID int,
	token string,
) error {
	if userID <= 0 {
		return fmt.Errorf("invalid user ID")
	}

	if token == "" {
		return fmt.Errorf("token is required")
	}

	return s.repository.SaveToken(
		ctx,
		userID,
		token,
	)
}
