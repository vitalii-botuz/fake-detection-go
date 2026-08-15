package service

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"

	"FakeDetectionGo/core/models"
	repository "FakeDetectionGo/core/repositories"
)

type mockRefreshTokenRepository struct {
	createFunc       func(context.Context, *models.RefreshToken) error
	getByHashFunc    func(context.Context, string) (*models.RefreshToken, error)
	revokeFunc       func(context.Context, int64) error
	revokeFamilyFunc func(context.Context, uuid.UUID) error
}

func (m *mockRefreshTokenRepository) Create(
	ctx context.Context,
	token *models.RefreshToken,
) error {
	if m.createFunc != nil {
		return m.createFunc(ctx, token)
	}

	return nil
}

func (m *mockRefreshTokenRepository) GetByHash(
	ctx context.Context,
	hash string,
) (*models.RefreshToken, error) {
	if m.getByHashFunc != nil {
		return m.getByHashFunc(ctx, hash)
	}

	return nil, nil
}

func (m *mockRefreshTokenRepository) Revoke(
	ctx context.Context,
	id int64,
) error {
	if m.revokeFunc != nil {
		return m.revokeFunc(ctx, id)
	}

	return nil
}

func (m *mockRefreshTokenRepository) RevokeFamily(
	ctx context.Context,
	familyID uuid.UUID,
) error {
	if m.revokeFamilyFunc != nil {
		return m.revokeFamilyFunc(ctx, familyID)
	}

	return nil
}

var _ repository.RefreshTokenRepository = (*mockRefreshTokenRepository)(nil)

func testAuthUser() *models.User {
	return &models.User{
		ID:       1,
		Email:    "test@example.com",
		Username: "testuser",
		Status:   "basic",
	}
}

func newTestAuthService(
	userRepo repository.UserRepository,
	refreshRepo repository.RefreshTokenRepository,
) AuthService {
	os.Setenv("JWT_SECRET", "test-secret-key")

	return NewAuthService(
		userRepo,
		refreshRepo,
	)
}

func TestCreateAuthTokens(t *testing.T) {
	user := testAuthUser()

	var createdToken *models.RefreshToken

	userRepo := &mockUserRepository{}

	refreshRepo := &mockRefreshTokenRepository{
		createFunc: func(
			ctx context.Context,
			token *models.RefreshToken,
		) error {
			createdToken = token
			return nil
		},
	}

	svc := newTestAuthService(
		userRepo,
		refreshRepo,
	)

	auth, err := svc.CreateAuthTokens(
		context.Background(),
		user,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if auth == nil {
		t.Fatal("expected auth response")
	}

	if auth.AccessToken == "" {
		t.Fatal("access token is empty")
	}

	if auth.RefreshToken == "" {
		t.Fatal("refresh token is empty")
	}

	if createdToken == nil {
		t.Fatal("refresh token was not stored")
	}

	if createdToken.UserID != user.ID {
		t.Fatalf(
			"expected user ID %d, got %d",
			user.ID,
			createdToken.UserID,
		)
	}

	if createdToken.TokenHash == auth.RefreshToken {
		t.Fatal(
			"refresh token must not be stored in plaintext",
		)
	}

	if createdToken.TokenHash == "" {
		t.Fatal("token hash is empty")
	}
}

func TestCreateAuthTokensFailsWithoutJWTSecret(t *testing.T) {
	os.Unsetenv("JWT_SECRET")

	user := testAuthUser()

	userRepo := &mockUserRepository{}
	refreshRepo := &mockRefreshTokenRepository{}

	svc := NewAuthService(
		userRepo,
		refreshRepo,
	)

	_, err := svc.CreateAuthTokens(
		context.Background(),
		user,
	)

	if err == nil {
		t.Fatal("expected error")
	}
}

func TestCreateAuthTokensAccessTokenContainsUserData(t *testing.T) {
	os.Setenv("JWT_SECRET", "test-secret-key")

	user := testAuthUser()

	refreshRepo := &mockRefreshTokenRepository{}

	svc := NewAuthService(
		&mockUserRepository{},
		refreshRepo,
	)

	auth, err := svc.CreateAuthTokens(
		context.Background(),
		user,
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	token, err := jwt.Parse(
		auth.AccessToken,
		func(token *jwt.Token) (interface{}, error) {
			return []byte("test-secret-key"), nil
		},
	)

	if err != nil {
		t.Fatalf("failed to parse JWT: %v", err)
	}

	claims, ok := token.Claims.(jwt.MapClaims)

	if !ok {
		t.Fatal("expected MapClaims")
	}

	if int(claims["user_id"].(float64)) != user.ID {
		t.Fatal("wrong user_id claim")
	}

	if claims["email"] != user.Email {
		t.Fatal("wrong email claim")
	}

	if claims["status"] != user.Status {
		t.Fatal("wrong status claim")
	}
}

func TestRefreshEmptyToken(t *testing.T) {
	svc := newTestAuthService(
		&mockUserRepository{},
		&mockRefreshTokenRepository{},
	)

	_, err := svc.Refresh(
		context.Background(),
		"",
	)

	if !errors.Is(err, ErrRefreshTokenInvalid) {
		t.Fatalf(
			"expected ErrRefreshTokenInvalid, got %v",
			err,
		)
	}
}

func TestRefreshTokenNotFound(t *testing.T) {
	refreshRepo := &mockRefreshTokenRepository{
		getByHashFunc: func(
			ctx context.Context,
			hash string,
		) (*models.RefreshToken, error) {
			return nil, nil
		},
	}

	svc := newTestAuthService(
		&mockUserRepository{},
		refreshRepo,
	)

	_, err := svc.Refresh(
		context.Background(),
		"some-refresh-token",
	)

	if !errors.Is(err, ErrRefreshTokenInvalid) {
		t.Fatalf(
			"expected ErrRefreshTokenInvalid, got %v",
			err,
		)
	}
}

func TestRefreshExpiredToken(t *testing.T) {
	storedToken := &models.RefreshToken{
		ID:        1,
		UserID:    1,
		TokenHash: "hash",
		FamilyID:  uuid.New(),
		ExpiresAt: time.Now().Add(-time.Hour),
	}

	refreshRepo := &mockRefreshTokenRepository{
		getByHashFunc: func(
			ctx context.Context,
			hash string,
		) (*models.RefreshToken, error) {
			return storedToken, nil
		},
	}

	svc := newTestAuthService(
		&mockUserRepository{},
		refreshRepo,
	)

	_, err := svc.Refresh(
		context.Background(),
		"refresh-token",
	)

	if !errors.Is(err, ErrRefreshTokenExpired) {
		t.Fatalf(
			"expected ErrRefreshTokenExpired, got %v",
			err,
		)
	}
}

func TestRefreshRevokedTokenRevokesFamily(t *testing.T) {
	familyID := uuid.New()

	revokedAt := time.Now().Add(-time.Minute)

	storedToken := &models.RefreshToken{
		ID:        1,
		UserID:    1,
		FamilyID:  familyID,
		ExpiresAt: time.Now().Add(time.Hour),
		RevokedAt: &revokedAt,
	}

	var revokedFamily uuid.UUID

	refreshRepo := &mockRefreshTokenRepository{
		getByHashFunc: func(
			ctx context.Context,
			hash string,
		) (*models.RefreshToken, error) {
			return storedToken, nil
		},
		revokeFamilyFunc: func(
			ctx context.Context,
			id uuid.UUID,
		) error {
			revokedFamily = id
			return nil
		},
	}

	svc := newTestAuthService(
		&mockUserRepository{},
		refreshRepo,
	)

	_, err := svc.Refresh(
		context.Background(),
		"refresh-token",
	)

	if !errors.Is(err, ErrRefreshTokenRevoked) {
		t.Fatalf(
			"expected ErrRefreshTokenRevoked, got %v",
			err,
		)
	}

	if revokedFamily != familyID {
		t.Fatal("refresh token family was not revoked")
	}
}

func TestRefreshUserNotFound(t *testing.T) {
	storedToken := &models.RefreshToken{
		ID:        1,
		UserID:    999,
		FamilyID:  uuid.New(),
		ExpiresAt: time.Now().Add(time.Hour),
	}

	refreshRepo := &mockRefreshTokenRepository{
		getByHashFunc: func(
			ctx context.Context,
			hash string,
		) (*models.RefreshToken, error) {
			return storedToken, nil
		},
	}

	userRepo := &mockUserRepository{
		getByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.User, error) {
			return nil, nil
		},
	}

	svc := newTestAuthService(
		userRepo,
		refreshRepo,
	)

	_, err := svc.Refresh(
		context.Background(),
		"refresh-token",
	)

	if !errors.Is(err, ErrRefreshTokenInvalid) {
		t.Fatalf(
			"expected ErrRefreshTokenInvalid, got %v",
			err,
		)
	}
}

func TestRefreshRotatesToken(t *testing.T) {
	familyID := uuid.New()

	storedToken := &models.RefreshToken{
		ID:        10,
		UserID:    1,
		FamilyID:  familyID,
		ExpiresAt: time.Now().Add(time.Hour),
	}

	var revokedID int64
	var createdToken *models.RefreshToken

	refreshRepo := &mockRefreshTokenRepository{
		getByHashFunc: func(
			ctx context.Context,
			hash string,
		) (*models.RefreshToken, error) {
			return storedToken, nil
		},
		revokeFunc: func(
			ctx context.Context,
			id int64,
		) error {
			revokedID = id
			return nil
		},
		createFunc: func(
			ctx context.Context,
			token *models.RefreshToken,
		) error {
			createdToken = token
			return nil
		},
	}

	userRepo := &mockUserRepository{
		getByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.User, error) {
			return testAuthUser(), nil
		},
	}

	svc := newTestAuthService(
		userRepo,
		refreshRepo,
	)

	auth, err := svc.Refresh(
		context.Background(),
		"old-refresh-token",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if auth == nil {
		t.Fatal("expected auth response")
	}

	if auth.AccessToken == "" {
		t.Fatal("new access token is empty")
	}

	if auth.RefreshToken == "" {
		t.Fatal("new refresh token is empty")
	}

	if revokedID != storedToken.ID {
		t.Fatalf(
			"expected revoked ID %d, got %d",
			storedToken.ID,
			revokedID,
		)
	}

	if createdToken == nil {
		t.Fatal("new refresh token was not created")
	}

	if createdToken.FamilyID != familyID {
		t.Fatal("refresh token family was changed")
	}

	if createdToken.TokenHash == auth.RefreshToken {
		t.Fatal(
			"new refresh token must be stored hashed",
		)
	}

	if auth.RefreshToken == "old-refresh-token" {
		t.Fatal(
			"refresh token was not rotated",
		)
	}
}

func TestLogoutEmptyToken(t *testing.T) {
	svc := newTestAuthService(
		&mockUserRepository{},
		&mockRefreshTokenRepository{},
	)

	err := svc.Logout(
		context.Background(),
		"",
	)

	if err != nil {
		t.Fatalf(
			"expected nil error, got %v",
			err,
		)
	}
}

func TestLogoutUnknownToken(t *testing.T) {
	refreshRepo := &mockRefreshTokenRepository{
		getByHashFunc: func(
			ctx context.Context,
			hash string,
		) (*models.RefreshToken, error) {
			return nil, nil
		},
	}

	svc := newTestAuthService(
		&mockUserRepository{},
		refreshRepo,
	)

	err := svc.Logout(
		context.Background(),
		"unknown-token",
	)

	if err != nil {
		t.Fatalf(
			"expected nil error, got %v",
			err,
		)
	}
}

func TestLogoutRevokesToken(t *testing.T) {
	storedToken := &models.RefreshToken{
		ID:       42,
		UserID:   1,
		FamilyID: uuid.New(),
	}

	var revokedID int64

	refreshRepo := &mockRefreshTokenRepository{
		getByHashFunc: func(
			ctx context.Context,
			hash string,
		) (*models.RefreshToken, error) {
			return storedToken, nil
		},
		revokeFunc: func(
			ctx context.Context,
			id int64,
		) error {
			revokedID = id
			return nil
		},
	}

	svc := newTestAuthService(
		&mockUserRepository{},
		refreshRepo,
	)

	err := svc.Logout(
		context.Background(),
		"refresh-token",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if revokedID != storedToken.ID {
		t.Fatalf(
			"expected revoked ID %d, got %d",
			storedToken.ID,
			revokedID,
		)
	}
}
