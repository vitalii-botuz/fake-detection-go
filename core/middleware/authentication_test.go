package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const testJWTSecret = "test-secret"

func createTestJWT(
	t *testing.T,
	userID int,
	email string,
	status string,
	expiresAt time.Time,
) string {
	t.Helper()

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"user_id": float64(userID),
			"email":   email,
			"status":  status,
			"iat":     time.Now().Unix(),
			"exp":     expiresAt.Unix(),
		},
	)

	signed, err := token.SignedString(
		[]byte(testJWTSecret),
	)

	if err != nil {
		t.Fatalf("failed to create test JWT: %v", err)
	}

	return signed
}

func executeMiddlewareRequest(
	t *testing.T,
	middleware gin.HandlerFunc,
	authHeader string,
) *httptest.ResponseRecorder {
	t.Helper()

	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.GET(
		"/test",
		middleware,
		func(c *gin.Context) {
			c.JSON(
				http.StatusOK,
				gin.H{"message": "success"},
			)
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	if authHeader != "" {
		req.Header.Set(
			"Authorization",
			authHeader,
		)
	}

	recorder := httptest.NewRecorder()

	router.ServeHTTP(
		recorder,
		req,
	)

	return recorder
}

func TestAuthenticateToken_MissingAuthorization(t *testing.T) {
	t.Setenv("JWT_SECRET", testJWTSecret)

	recorder := executeMiddlewareRequest(
		t,
		AuthenticateToken(),
		"",
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestAuthenticateToken_InvalidAuthorizationHeader(t *testing.T) {
	t.Setenv("JWT_SECRET", testJWTSecret)

	testCases := []string{
		"Basic token",
		"Bearer",
		"Bearer ",
		"Token abc",
		"abc",
		"Bearer token extra",
	}

	for _, authHeader := range testCases {
		t.Run(authHeader, func(t *testing.T) {
			recorder := executeMiddlewareRequest(
				t,
				AuthenticateToken(),
				authHeader,
			)

			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf(
					"expected status %d, got %d",
					http.StatusUnauthorized,
					recorder.Code,
				)
			}
		})
	}
}

func TestAuthenticateToken_JWTSecretNotConfigured(t *testing.T) {
	os.Unsetenv("JWT_SECRET")

	recorder := executeMiddlewareRequest(
		t,
		AuthenticateToken(),
		"Bearer some-token",
	)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusInternalServerError,
			recorder.Code,
		)
	}
}

func TestAuthenticateToken_InvalidToken(t *testing.T) {
	t.Setenv("JWT_SECRET", testJWTSecret)

	recorder := executeMiddlewareRequest(
		t,
		AuthenticateToken(),
		"Bearer invalid-token",
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestAuthenticateToken_WrongSignature(t *testing.T) {
	t.Setenv("JWT_SECRET", testJWTSecret)

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"user_id": float64(1),
			"email":   "test@example.com",
			"status":  "basic",
			"exp":     time.Now().Add(time.Hour).Unix(),
		},
	)

	signed, err := token.SignedString(
		[]byte("wrong-secret"),
	)

	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}

	recorder := executeMiddlewareRequest(
		t,
		AuthenticateToken(),
		"Bearer "+signed,
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestAuthenticateToken_ExpiredToken(t *testing.T) {
	t.Setenv("JWT_SECRET", testJWTSecret)

	token := createTestJWT(
		t,
		1,
		"user@example.com",
		"basic",
		time.Now().Add(-time.Hour),
	)

	recorder := executeMiddlewareRequest(
		t,
		AuthenticateToken(),
		"Bearer "+token,
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestAuthenticateToken_InvalidUserIDType(t *testing.T) {
	t.Setenv("JWT_SECRET", testJWTSecret)

	token := jwt.NewWithClaims(
		jwt.SigningMethodHS256,
		jwt.MapClaims{
			"user_id": "not-a-number",
			"email":   "user@example.com",
			"status":  "basic",
			"exp":     time.Now().Add(time.Hour).Unix(),
		},
	)

	signed, err := token.SignedString(
		[]byte(testJWTSecret),
	)

	if err != nil {
		t.Fatalf("failed to create token: %v", err)
	}

	recorder := executeMiddlewareRequest(
		t,
		AuthenticateToken(),
		"Bearer "+signed,
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestAuthenticateToken_InvalidUserIDZero(t *testing.T) {
	t.Setenv("JWT_SECRET", testJWTSecret)

	token := createTestJWT(
		t,
		0,
		"user@example.com",
		"basic",
		time.Now().Add(time.Hour),
	)

	recorder := executeMiddlewareRequest(
		t,
		AuthenticateToken(),
		"Bearer "+token,
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestAuthenticateToken_InvalidUserIDNegative(t *testing.T) {
	t.Setenv("JWT_SECRET", testJWTSecret)

	token := createTestJWT(
		t,
		-1,
		"user@example.com",
		"basic",
		time.Now().Add(time.Hour),
	)

	recorder := executeMiddlewareRequest(
		t,
		AuthenticateToken(),
		"Bearer "+token,
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusUnauthorized,
			recorder.Code,
		)
	}
}

func TestAuthenticateToken_Success(t *testing.T) {
	t.Setenv("JWT_SECRET", testJWTSecret)

	expectedUserID := 42
	expectedEmail := "user@example.com"
	expectedRole := "basic"

	token := createTestJWT(
		t,
		expectedUserID,
		expectedEmail,
		expectedRole,
		time.Now().Add(time.Hour),
	)

	var (
		actualUserID int
		actualEmail  string
		actualRole   string
	)

	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.GET(
		"/test",
		AuthenticateToken(),
		func(c *gin.Context) {

			actualUserID, _ = c.Request.Context().
				Value(UserIDContextKey).(int)

			actualEmail, _ = c.Request.Context().
				Value(EmailContextKey).(string)

			actualRole, _ = c.Request.Context().
				Value(RoleContextKey).(string)

			c.Status(http.StatusOK)
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	req.Header.Set(
		"Authorization",
		"Bearer "+token,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(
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

	if actualUserID != expectedUserID {
		t.Fatalf(
			"expected user ID %d, got %d",
			expectedUserID,
			actualUserID,
		)
	}

	if actualEmail != expectedEmail {
		t.Fatalf(
			"expected email %q, got %q",
			expectedEmail,
			actualEmail,
		)
	}

	if actualRole != expectedRole {
		t.Fatalf(
			"expected role %q, got %q",
			expectedRole,
			actualRole,
		)
	}
}

func TestRequireOwnership_NoUserID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.GET(
		"/users/:id",
		RequireOwnership(),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/users/1",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(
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

func TestRequireOwnership_InvalidPathID(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.GET(
		"/users/:id",
		func(c *gin.Context) {
			ctx := context.WithValue(
				c.Request.Context(),
				UserIDContextKey,
				1,
			)

			c.Request = c.Request.WithContext(ctx)
		},
		RequireOwnership(),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/users/not-a-number",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(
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

func TestRequireOwnership_AccessDenied(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.GET(
		"/users/:id",
		func(c *gin.Context) {
			ctx := context.WithValue(
				c.Request.Context(),
				UserIDContextKey,
				1,
			)

			c.Request = c.Request.WithContext(ctx)
		},
		RequireOwnership(),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/users/2",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(
		recorder,
		req,
	)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusForbidden,
			recorder.Code,
		)
	}
}

func TestRequireOwnership_Success(t *testing.T) {
	gin.SetMode(gin.TestMode)

	called := false

	router := gin.New()

	router.GET(
		"/users/:id",
		func(c *gin.Context) {
			ctx := context.WithValue(
				c.Request.Context(),
				UserIDContextKey,
				42,
			)

			c.Request = c.Request.WithContext(ctx)
		},
		RequireOwnership(),
		func(c *gin.Context) {
			called = true
			c.Status(http.StatusOK)
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/users/42",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(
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

	if !called {
		t.Fatal("expected next handler to be called")
	}
}

func TestRequireRole_NoRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.GET(
		"/test",
		RequireRole("admin"),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(
		recorder,
		req,
	)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusForbidden,
			recorder.Code,
		)
	}
}

func TestRequireRole_EmptyRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.GET(
		"/test",
		func(c *gin.Context) {
			ctx := context.WithValue(
				c.Request.Context(),
				RoleContextKey,
				"",
			)

			c.Request = c.Request.WithContext(ctx)
		},
		RequireRole("admin"),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(
		recorder,
		req,
	)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusForbidden,
			recorder.Code,
		)
	}
}

func TestRequireRole_AccessDenied(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()

	router.GET(
		"/test",
		func(c *gin.Context) {
			ctx := context.WithValue(
				c.Request.Context(),
				RoleContextKey,
				"basic",
			)

			c.Request = c.Request.WithContext(ctx)
		},
		RequireRole("admin"),
		func(c *gin.Context) {
			c.Status(http.StatusOK)
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(
		recorder,
		req,
	)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusForbidden,
			recorder.Code,
		)
	}
}

func TestRequireRole_AdminSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	called := false

	router := gin.New()

	router.GET(
		"/test",
		func(c *gin.Context) {
			ctx := context.WithValue(
				c.Request.Context(),
				RoleContextKey,
				"admin",
			)

			c.Request = c.Request.WithContext(ctx)
		},
		RequireRole("admin"),
		func(c *gin.Context) {
			called = true
			c.Status(http.StatusOK)
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(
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

	if !called {
		t.Fatal("expected next handler to be called")
	}
}

func TestRequireRole_BasicSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)

	called := false

	router := gin.New()

	router.GET(
		"/test",
		func(c *gin.Context) {
			ctx := context.WithValue(
				c.Request.Context(),
				RoleContextKey,
				"basic",
			)

			c.Request = c.Request.WithContext(ctx)
		},
		RequireRole("basic"),
		func(c *gin.Context) {
			called = true
			c.Status(http.StatusOK)
		},
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	recorder := httptest.NewRecorder()

	router.ServeHTTP(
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

	if !called {
		t.Fatal("expected next handler to be called")
	}
}
