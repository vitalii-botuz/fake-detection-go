package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"FakeDetectionGo/core/models"
	service "FakeDetectionGo/core/services"
)

type mockUserService struct {
	getUsersFunc       func(context.Context) ([]models.User, error)
	getUserByIDFunc    func(context.Context, int) (*models.User, error)
	getUserByEmailFunc func(context.Context, string) (*models.User, error)
	registerFunc       func(context.Context, *models.User) (*models.User, error)
	loginFunc          func(context.Context, string, string) (*models.User, error)
	updateFunc         func(context.Context, *models.User) error
	deleteFunc         func(context.Context, int) error
}

func (m *mockUserService) GetUsers(
	ctx context.Context,
) ([]models.User, error) {
	if m.getUsersFunc != nil {
		return m.getUsersFunc(ctx)
	}

	return nil, nil
}

func (m *mockUserService) GetUserByID(
	ctx context.Context,
	id int,
) (*models.User, error) {
	if m.getUserByIDFunc != nil {
		return m.getUserByIDFunc(ctx, id)
	}

	return nil, nil
}

func (m *mockUserService) GetUserByEmail(
	ctx context.Context,
	email string,
) (*models.User, error) {
	if m.getUserByEmailFunc != nil {
		return m.getUserByEmailFunc(ctx, email)
	}

	return nil, nil
}

func (m *mockUserService) Register(
	ctx context.Context,
	user *models.User,
) (*models.User, error) {
	if m.registerFunc != nil {
		return m.registerFunc(ctx, user)
	}

	return user, nil
}

func (m *mockUserService) Login(
	ctx context.Context,
	email string,
	password string,
) (*models.User, error) {
	if m.loginFunc != nil {
		return m.loginFunc(ctx, email, password)
	}

	return nil, nil
}

func (m *mockUserService) Update(
	ctx context.Context,
	user *models.User,
) error {
	if m.updateFunc != nil {
		return m.updateFunc(ctx, user)
	}

	return nil
}

func (m *mockUserService) Delete(
	ctx context.Context,
	id int,
) error {
	if m.deleteFunc != nil {
		return m.deleteFunc(ctx, id)
	}

	return nil
}

type mockAuthService struct {
	createAuthTokensFunc func(
		context.Context,
		*models.User,
	) (*models.AuthResponse, error)

	refreshFunc func(
		context.Context,
		string,
	) (*models.AuthResponse, error)

	logoutFunc func(
		context.Context,
		string,
	) error
}

func (m *mockAuthService) CreateAuthTokens(
	ctx context.Context,
	user *models.User,
) (*models.AuthResponse, error) {
	if m.createAuthTokensFunc != nil {
		return m.createAuthTokensFunc(ctx, user)
	}

	return &models.AuthResponse{
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
	}, nil
}

func (m *mockAuthService) Refresh(
	ctx context.Context,
	refreshToken string,
) (*models.AuthResponse, error) {
	if m.refreshFunc != nil {
		return m.refreshFunc(ctx, refreshToken)
	}

	return &models.AuthResponse{
		AccessToken:  "new-access-token",
		RefreshToken: "new-refresh-token",
	}, nil
}

func (m *mockAuthService) Logout(
	ctx context.Context,
	refreshToken string,
) error {
	if m.logoutFunc != nil {
		return m.logoutFunc(ctx, refreshToken)
	}

	return nil
}

func newRequest(
	method string,
	target string,
	body string,
) *http.Request {
	req := httptest.NewRequest(
		method,
		target,
		strings.NewReader(body),
	)

	req.Header.Set(
		"Content-Type",
		"application/json",
	)

	return req
}

func TestUserHandler_GetUsers_Success(t *testing.T) {
	users := []models.User{
		{
			ID:        1,
			Email:     "user1@example.com",
			Username:  "user1",
			Status:    "basic",
			FirstName: "John",
			LastName:  "Doe",
		},
		{
			ID:        2,
			Email:     "admin@example.com",
			Username:  "admin",
			Status:    "admin",
			FirstName: "Admin",
			LastName:  "User",
		},
	}

	mockService := &mockUserService{
		getUsersFunc: func(
			ctx context.Context,
		) ([]models.User, error) {
			return users, nil
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodGet,
		"/users",
		"",
	)

	recorder := httptest.NewRecorder()

	handler.GetUsers(
		recorder,
		req,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			recorder.Code,
		)
	}

	body := recorder.Body.String()

	if !strings.Contains(
		body,
		"user1@example.com",
	) {
		t.Fatalf(
			"expected response to contain first user, got %s",
			body,
		)
	}

	if !strings.Contains(
		body,
		"admin@example.com",
	) {
		t.Fatalf(
			"expected response to contain second user, got %s",
			body,
		)
	}
}

func TestUserHandler_GetUsers_ServiceError(t *testing.T) {
	mockService := &mockUserService{
		getUsersFunc: func(
			ctx context.Context,
		) ([]models.User, error) {
			return nil, errors.New("database error")
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodGet,
		"/users",
		"",
	)

	recorder := httptest.NewRecorder()

	handler.GetUsers(
		recorder,
		req,
	)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}
}

func TestUserHandler_GetUserByID_Success(t *testing.T) {
	user := &models.User{
		ID:       10,
		Email:    "user@example.com",
		Username: "testuser",
		Status:   "basic",
	}

	mockService := &mockUserService{
		getUserByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.User, error) {

			if id != 10 {
				t.Fatalf(
					"expected ID 10, got %d",
					id,
				)
			}

			return user, nil
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodGet,
		"/users/10",
		"",
	)

	req.SetPathValue("id", "10")

	recorder := httptest.NewRecorder()

	handler.GetUserByID(
		recorder,
		req,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			recorder.Code,
		)
	}

	if !strings.Contains(
		recorder.Body.String(),
		"user@example.com",
	) {
		t.Fatalf("expected user email in response")
	}
}

func TestUserHandler_GetUserByID_InvalidID(t *testing.T) {
	handler := NewUserHandler(
		&mockUserService{},
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodGet,
		"/users/abc",
		"",
	)

	req.SetPathValue("id", "abc")

	recorder := httptest.NewRecorder()

	handler.GetUserByID(
		recorder,
		req,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestUserHandler_GetUserByID_NotFound(t *testing.T) {
	mockService := &mockUserService{
		getUserByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.User, error) {
			return nil, service.ErrUserNotFound
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodGet,
		"/users/10",
		"",
	)

	req.SetPathValue("id", "10")

	recorder := httptest.NewRecorder()

	handler.GetUserByID(
		recorder,
		req,
	)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusNotFound,
			recorder.Code,
		)
	}
}

func TestUserHandler_GetUserByID_ServiceError(t *testing.T) {
	mockService := &mockUserService{
		getUserByIDFunc: func(
			ctx context.Context,
			id int,
		) (*models.User, error) {
			return nil, errors.New("database error")
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodGet,
		"/users/10",
		"",
	)

	req.SetPathValue("id", "10")

	recorder := httptest.NewRecorder()

	handler.GetUserByID(
		recorder,
		req,
	)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}
}

func TestUserHandler_GetUserByEmail_Success(t *testing.T) {
	mockService := &mockUserService{
		getUserByEmailFunc: func(
			ctx context.Context,
			email string,
		) (*models.User, error) {

			if email != "user@example.com" {
				t.Fatalf(
					"unexpected email: %s",
					email,
				)
			}

			return &models.User{
				ID:       1,
				Email:    email,
				Username: "testuser",
				Status:   "basic",
			}, nil
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodGet,
		"/users/email/user@example.com",
		"",
	)

	req.SetPathValue(
		"email",
		"user@example.com",
	)

	recorder := httptest.NewRecorder()

	handler.GetUserByEmail(
		recorder,
		req,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			recorder.Code,
		)
	}
}

func TestUserHandler_GetUserByEmail_NotFound(t *testing.T) {
	mockService := &mockUserService{
		getUserByEmailFunc: func(
			ctx context.Context,
			email string,
		) (*models.User, error) {
			return nil, service.ErrUserNotFound
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodGet,
		"/users/email/user@example.com",
		"",
	)

	req.SetPathValue(
		"email",
		"user@example.com",
	)

	recorder := httptest.NewRecorder()

	handler.GetUserByEmail(
		recorder,
		req,
	)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusNotFound,
			recorder.Code,
		)
	}
}

func TestUserHandler_RegisterUser_Success(t *testing.T) {
	var registeredUser *models.User

	mockService := &mockUserService{
		registerFunc: func(
			ctx context.Context,
			user *models.User,
		) (*models.User, error) {

			registeredUser = user

			user.ID = 100

			return user, nil
		},
	}

	mockAuth := &mockAuthService{
		createAuthTokensFunc: func(
			ctx context.Context,
			user *models.User,
		) (*models.AuthResponse, error) {

			return &models.AuthResponse{
				AccessToken:  "access-token",
				RefreshToken: "refresh-token",
			}, nil
		},
	}

	handler := NewUserHandler(
		mockService,
		mockAuth,
	)

	body := `{
		"email": "new@example.com",
		"username": "newuser",
		"password": "Password123!",
		"first_name": "John",
		"last_name": "Doe",
		"age": 25,
		"gender": "m",
		"address": "Test address",
		"phone_number": "+1234567890"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.RegisterUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusCreated {
		t.Fatalf(
			"expected status %d, got %d; body=%s",
			http.StatusCreated,
			recorder.Code,
			recorder.Body.String(),
		)
	}

	if registeredUser == nil {
		t.Fatal("expected user to be registered")
	}

	// Security-critical assertion:
	// client-provided status must not be trusted.
	if registeredUser.Status != "basic" {
		t.Fatalf(
			"expected registered user status to be basic, got %q",
			registeredUser.Status,
		)
	}

	if !strings.Contains(
		recorder.Body.String(),
		"access-token",
	) {
		t.Fatalf("expected access token in response")
	}
}

func TestUserHandler_RegisterUser_InvalidJSON(t *testing.T) {
	handler := NewUserHandler(
		&mockUserService{},
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodPost,
		"/users/",
		`{"email":`,
	)

	recorder := httptest.NewRecorder()

	handler.RegisterUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestUserHandler_RegisterUser_EmailAlreadyExists(t *testing.T) {
	mockService := &mockUserService{
		registerFunc: func(
			ctx context.Context,
			user *models.User,
		) (*models.User, error) {
			return nil, service.ErrEmailAlreadyExist
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	body := `{
		"email": "existing@example.com",
		"username": "user",
		"password": "Password123!"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.RegisterUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusConflict {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusConflict,
			recorder.Code,
		)
	}
}

func TestUserHandler_RegisterUser_ServiceError(t *testing.T) {
	mockService := &mockUserService{
		registerFunc: func(
			ctx context.Context,
			user *models.User,
		) (*models.User, error) {
			return nil, errors.New("validation failed")
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	body := `{
		"email": "user@example.com",
		"username": "user",
		"password": "Password123!"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.RegisterUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestUserHandler_RegisterUser_AuthServiceError(t *testing.T) {
	mockService := &mockUserService{
		registerFunc: func(
			ctx context.Context,
			user *models.User,
		) (*models.User, error) {

			user.ID = 1

			return user, nil
		},
	}

	mockAuth := &mockAuthService{
		createAuthTokensFunc: func(
			ctx context.Context,
			user *models.User,
		) (*models.AuthResponse, error) {
			return nil, errors.New("token generation failed")
		},
	}

	handler := NewUserHandler(
		mockService,
		mockAuth,
	)

	body := `{
		"email": "user@example.com",
		"username": "user",
		"password": "Password123!"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.RegisterUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}
}

func TestUserHandler_LoginUser_Success(t *testing.T) {
	var receivedEmail string
	var receivedPassword string

	mockService := &mockUserService{
		loginFunc: func(
			ctx context.Context,
			email string,
			password string,
		) (*models.User, error) {

			receivedEmail = email
			receivedPassword = password

			return &models.User{
				ID:       1,
				Email:    email,
				Username: "testuser",
				Status:   "basic",
			}, nil
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	body := `{
		"email": "user@example.com",
		"password": "Password123!"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/login",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.LoginUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			recorder.Code,
		)
	}

	if receivedEmail != "user@example.com" {
		t.Fatalf(
			"expected email user@example.com, got %q",
			receivedEmail,
		)
	}

	if receivedPassword != "Password123!" {
		t.Fatalf(
			"expected password to be passed to service",
		)
	}
}

func TestUserHandler_LoginUser_InvalidJSON(t *testing.T) {
	handler := NewUserHandler(
		&mockUserService{},
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodPost,
		"/users/login",
		`{"email":`,
	)

	recorder := httptest.NewRecorder()

	handler.LoginUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestUserHandler_LoginUser_InvalidCredentials(t *testing.T) {
	mockService := &mockUserService{
		loginFunc: func(
			ctx context.Context,
			email string,
			password string,
		) (*models.User, error) {
			return nil, service.ErrInvalidCredentials
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	body := `{
		"email": "user@example.com",
		"password": "wrong"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/login",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.LoginUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestUserHandler_LoginUser_ServiceError(t *testing.T) {
	mockService := &mockUserService{
		loginFunc: func(
			ctx context.Context,
			email string,
			password string,
		) (*models.User, error) {
			return nil, errors.New("database error")
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	body := `{
		"email": "user@example.com",
		"password": "Password123!"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/login",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.LoginUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestUserHandler_LoginUser_AuthError(t *testing.T) {
	mockService := &mockUserService{
		loginFunc: func(
			ctx context.Context,
			email string,
			password string,
		) (*models.User, error) {
			return &models.User{
				ID:     1,
				Email:  email,
				Status: "basic",
			}, nil
		},
	}

	mockAuth := &mockAuthService{
		createAuthTokensFunc: func(
			ctx context.Context,
			user *models.User,
		) (*models.AuthResponse, error) {
			return nil, errors.New("jwt error")
		},
	}

	handler := NewUserHandler(
		mockService,
		mockAuth,
	)

	body := `{
		"email": "user@example.com",
		"password": "Password123!"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/login",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.LoginUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}
}

func TestUserHandler_RefreshToken_Success(t *testing.T) {
	var receivedToken string

	mockAuth := &mockAuthService{
		refreshFunc: func(
			ctx context.Context,
			refreshToken string,
		) (*models.AuthResponse, error) {

			receivedToken = refreshToken

			return &models.AuthResponse{
				AccessToken:  "new-access",
				RefreshToken: "new-refresh",
			}, nil
		},
	}

	handler := NewUserHandler(
		&mockUserService{},
		mockAuth,
	)

	body := `{
		"refresh_token": "old-refresh-token"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/refresh",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.RefreshToken(
		recorder,
		req,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			recorder.Code,
		)
	}

	if receivedToken != "old-refresh-token" {
		t.Fatalf(
			"expected old-refresh-token, got %q",
			receivedToken,
		)
	}
}

func TestUserHandler_RefreshToken_InvalidToken(t *testing.T) {
	mockAuth := &mockAuthService{
		refreshFunc: func(
			ctx context.Context,
			refreshToken string,
		) (*models.AuthResponse, error) {
			return nil, service.ErrRefreshTokenInvalid
		},
	}

	handler := NewUserHandler(
		&mockUserService{},
		mockAuth,
	)

	body := `{
		"refresh_token": "invalid"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/refresh",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.RefreshToken(
		recorder,
		req,
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestUserHandler_RefreshToken_ExpiredToken(t *testing.T) {
	mockAuth := &mockAuthService{
		refreshFunc: func(
			ctx context.Context,
			refreshToken string,
		) (*models.AuthResponse, error) {
			return nil, service.ErrRefreshTokenExpired
		},
	}

	handler := NewUserHandler(
		&mockUserService{},
		mockAuth,
	)

	body := `{
		"refresh_token": "expired"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/refresh",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.RefreshToken(
		recorder,
		req,
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestUserHandler_RefreshToken_RevokedToken(t *testing.T) {
	mockAuth := &mockAuthService{
		refreshFunc: func(
			ctx context.Context,
			refreshToken string,
		) (*models.AuthResponse, error) {
			return nil, service.ErrRefreshTokenRevoked
		},
	}

	handler := NewUserHandler(
		&mockUserService{},
		mockAuth,
	)

	body := `{
		"refresh_token": "revoked"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/refresh",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.RefreshToken(
		recorder,
		req,
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestUserHandler_Logout_Success(t *testing.T) {
	var receivedToken string

	mockAuth := &mockAuthService{
		logoutFunc: func(
			ctx context.Context,
			refreshToken string,
		) error {

			receivedToken = refreshToken

			return nil
		},
	}

	handler := NewUserHandler(
		&mockUserService{},
		mockAuth,
	)

	body := `{
		"refresh_token": "refresh-token"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/logout",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.Logout(
		recorder,
		req,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			recorder.Code,
		)
	}

	if receivedToken != "refresh-token" {
		t.Fatalf(
			"expected refresh-token, got %q",
			receivedToken,
		)
	}
}

func TestUserHandler_Logout_InvalidJSON(t *testing.T) {
	handler := NewUserHandler(
		&mockUserService{},
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodPost,
		"/users/logout",
		`{"refresh_token":`,
	)

	recorder := httptest.NewRecorder()

	handler.Logout(
		recorder,
		req,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestUserHandler_Logout_ServiceError(t *testing.T) {
	mockAuth := &mockAuthService{
		logoutFunc: func(
			ctx context.Context,
			refreshToken string,
		) error {
			return errors.New("database error")
		},
	}

	handler := NewUserHandler(
		&mockUserService{},
		mockAuth,
	)

	body := `{
		"refresh_token": "refresh-token"
	}`

	req := newRequest(
		http.MethodPost,
		"/users/logout",
		body,
	)

	recorder := httptest.NewRecorder()

	handler.Logout(
		recorder,
		req,
	)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}
}

func TestUserHandler_UpdateUser_Success(t *testing.T) {
	var updatedUser *models.User

	mockService := &mockUserService{
		updateFunc: func(
			ctx context.Context,
			user *models.User,
		) error {

			updatedUser = user

			return nil
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	body := `{
		"email": "updated@example.com",
		"username": "updated",
		"first_name": "John",
		"last_name": "Updated"
	}`

	req := newRequest(
		http.MethodPut,
		"/users/42",
		body,
	)

	req.SetPathValue("id", "42")

	recorder := httptest.NewRecorder()

	handler.UpdateUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d; body=%s",
			http.StatusOK,
			recorder.Code,
			recorder.Body.String(),
		)
	}

	if updatedUser == nil {
		t.Fatal("expected user to be passed to service")
	}

	if updatedUser.ID != 42 {
		t.Fatalf(
			"expected ID 42, got %d",
			updatedUser.ID,
		)
	}

	if updatedUser.Email != "updated@example.com" {
		t.Fatalf(
			"unexpected email: %q",
			updatedUser.Email,
		)
	}
}

func TestUserHandler_UpdateUser_InvalidID(t *testing.T) {
	handler := NewUserHandler(
		&mockUserService{},
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodPut,
		"/users/abc",
		`{}`,
	)

	req.SetPathValue("id", "abc")

	recorder := httptest.NewRecorder()

	handler.UpdateUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestUserHandler_UpdateUser_InvalidJSON(t *testing.T) {
	handler := NewUserHandler(
		&mockUserService{},
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodPut,
		"/users/42",
		`{"email":`,
	)

	req.SetPathValue("id", "42")

	recorder := httptest.NewRecorder()

	handler.UpdateUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestUserHandler_UpdateUser_NotFound(t *testing.T) {
	mockService := &mockUserService{
		updateFunc: func(
			ctx context.Context,
			user *models.User,
		) error {
			return service.ErrUserNotFound
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodPut,
		"/users/42",
		`{"username":"updated"}`,
	)

	req.SetPathValue("id", "42")

	recorder := httptest.NewRecorder()

	handler.UpdateUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusNotFound,
			recorder.Code,
		)
	}
}

func TestUserHandler_UpdateUser_ServiceError(t *testing.T) {
	mockService := &mockUserService{
		updateFunc: func(
			ctx context.Context,
			user *models.User,
		) error {
			return errors.New("validation failed")
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodPut,
		"/users/42",
		`{"username":"updated"}`,
	)

	req.SetPathValue("id", "42")

	recorder := httptest.NewRecorder()

	handler.UpdateUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestUserHandler_Delete_Success(t *testing.T) {
	var deletedID int

	mockService := &mockUserService{
		deleteFunc: func(
			ctx context.Context,
			id int,
		) error {

			deletedID = id

			return nil
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodDelete,
		"/users/42",
		"",
	)

	req.SetPathValue("id", "42")

	recorder := httptest.NewRecorder()

	handler.RemoveUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusOK,
			recorder.Code,
		)
	}

	if deletedID != 42 {
		t.Fatalf(
			"expected deleted ID 42, got %d",
			deletedID,
		)
	}
}

func TestUserHandler_Delete_InvalidID(t *testing.T) {
	handler := NewUserHandler(
		&mockUserService{},
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodDelete,
		"/users/abc",
		"",
	)

	req.SetPathValue("id", "abc")

	recorder := httptest.NewRecorder()

	handler.RemoveUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}
}

func TestUserHandler_Delete_NotFound(t *testing.T) {
	mockService := &mockUserService{
		deleteFunc: func(
			ctx context.Context,
			id int,
		) error {
			return service.ErrUserNotFound
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodDelete,
		"/users/42",
		"",
	)

	req.SetPathValue("id", "42")

	recorder := httptest.NewRecorder()

	handler.RemoveUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusNotFound {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusNotFound,
			recorder.Code,
		)
	}
}

func TestUserHandler_Delete_ServiceError(t *testing.T) {
	mockService := &mockUserService{
		deleteFunc: func(
			ctx context.Context,
			id int,
		) error {
			return errors.New("database error")
		},
	}

	handler := NewUserHandler(
		mockService,
		&mockAuthService{},
	)

	req := newRequest(
		http.MethodDelete,
		"/users/42",
		"",
	)

	req.SetPathValue("id", "42")

	recorder := httptest.NewRecorder()

	handler.RemoveUser(
		recorder,
		req,
	)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}
}
