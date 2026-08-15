package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/repositories"
)

var (
	ErrRefreshTokenInvalid = errors.New("invalid refresh token")
	ErrRefreshTokenExpired = errors.New("refresh token expired")
	ErrRefreshTokenRevoked = errors.New("refresh token revoked")
)

type AuthService interface {
	CreateAuthTokens(
		ctx context.Context,
		user *models.User,
	) (*models.AuthResponse, error)

	Refresh(
		ctx context.Context,
		refreshToken string,
	) (*models.AuthResponse, error)

	Logout(
		ctx context.Context,
		refreshToken string,
	) error
}

type authService struct {
	userRepository         repository.UserRepository
	refreshTokenRepository repository.RefreshTokenRepository

	jwtSecret       string
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
}

func NewAuthService(
	userRepository repository.UserRepository,
	refreshTokenRepository repository.RefreshTokenRepository,
) AuthService {

	return &authService{
		userRepository:         userRepository,
		refreshTokenRepository: refreshTokenRepository,
		jwtSecret:              os.Getenv("JWT_SECRET"),
		accessTokenTTL:         15 * time.Minute,
		refreshTokenTTL:        7 * 24 * time.Hour,
	}
}

func (s *authService) CreateAuthTokens(
	ctx context.Context,
	user *models.User,
) (*models.AuthResponse, error) {

	accessToken, err := s.createAccessToken(user)

	if err != nil {
		return nil, err
	}

	refreshToken, err := generateRefreshToken()

	if err != nil {
		return nil, fmt.Errorf("generate refresh token: %w", err)
	}

	tokenModel := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: hashRefreshToken(refreshToken),
		FamilyID:  uuid.New(),
		ExpiresAt: time.Now().Add(s.refreshTokenTTL),
	}

	if err := s.refreshTokenRepository.Create(
		ctx,
		tokenModel,
	); err != nil {
		return nil, err
	}

	return &models.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *authService) Refresh(
	ctx context.Context,
	refreshToken string,
) (*models.AuthResponse, error) {

	if refreshToken == "" {
		return nil, ErrRefreshTokenInvalid
	}

	tokenHash := hashRefreshToken(refreshToken)

	storedToken, err := s.refreshTokenRepository.GetByHash(
		ctx,
		tokenHash,
	)

	if err != nil {
		return nil, err
	}

	if storedToken == nil {
		return nil, ErrRefreshTokenInvalid
	}

	if storedToken.RevokedAt != nil {

		// Reuse of an already rotated refresh token
		// means the token may have been stolen.
		_ = s.refreshTokenRepository.RevokeFamily(
			ctx,
			storedToken.FamilyID,
		)

		return nil, ErrRefreshTokenRevoked
	}

	if time.Now().After(storedToken.ExpiresAt) {
		return nil, ErrRefreshTokenExpired
	}

	user, err := s.userRepository.GetByID(
		ctx,
		storedToken.UserID,
	)

	if err != nil {
		return nil, err
	}

	if user == nil {
		return nil, ErrRefreshTokenInvalid
	}

	// Rotate old token.
	if err := s.refreshTokenRepository.Revoke(
		ctx,
		storedToken.ID,
	); err != nil {
		return nil, err
	}

	accessToken, err := s.createAccessToken(user)

	if err != nil {
		return nil, err
	}

	newRefreshToken, err := generateRefreshToken()

	if err != nil {
		return nil, fmt.Errorf(
			"generate refresh token: %w",
			err,
		)
	}

	newToken := &models.RefreshToken{
		UserID:    user.ID,
		TokenHash: hashRefreshToken(newRefreshToken),
		FamilyID:  storedToken.FamilyID,
		ExpiresAt: time.Now().Add(s.refreshTokenTTL),
	}

	if err := s.refreshTokenRepository.Create(
		ctx,
		newToken,
	); err != nil {
		return nil, err
	}

	return &models.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func (s *authService) Logout(
	ctx context.Context,
	refreshToken string,
) error {

	if refreshToken == "" {
		return nil
	}

	tokenHash := hashRefreshToken(refreshToken)

	token, err := s.refreshTokenRepository.GetByHash(
		ctx,
		tokenHash,
	)

	if err != nil {
		return err
	}

	if token == nil {
		return nil
	}

	return s.refreshTokenRepository.Revoke(
		ctx,
		token.ID,
	)
}

func (s *authService) createAccessToken(
	user *models.User,
) (string, error) {

	if s.jwtSecret == "" {
		return "", errors.New(
			"JWT_SECRET is not configured",
		)
	}

	now := time.Now()

	claims := jwt.MapClaims{
		"user_id": user.ID,
		"email":   user.Email,
		"status":  user.Status,
		"iat":     now.Unix(),
		"exp":     now.Add(s.accessTokenTTL).Unix(),
	}

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		claims,
	)

	return token.SignedString(
		[]byte(s.jwtSecret),
	)
}

func generateRefreshToken() (string, error) {

	bytes := make([]byte, 64)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

func hashRefreshToken(token string) string {

	hash := sha256.Sum256([]byte(token))

	return base64.RawURLEncoding.EncodeToString(
		hash[:],
	)
}
