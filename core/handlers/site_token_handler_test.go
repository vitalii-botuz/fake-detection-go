package handlers

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"FakeDetectionGo/core/middleware"
	"FakeDetectionGo/core/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestSiteTokenHandler_SaveToken(t *testing.T) {
	mockService := new(MockSiteTokenService)
	handler := NewSiteTokenHandler(mockService)

	mockService.
		On("SaveToken", mock.Anything, 10, "test-token").
		Return(nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/save-token-user",
		strings.NewReader(`{
			"token":"test-token"
		}`),
	)

	ctx := context.WithValue(
		req.Context(),
		middleware.UserIDContextKey,
		10,
	)

	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	handler.SaveToken(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Token saved successfully"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestSiteTokenHandler_SaveToken_InvalidJSON(t *testing.T) {
	mockService := new(MockSiteTokenService)
	handler := NewSiteTokenHandler(mockService)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/save-token-user",
		strings.NewReader(`invalid`),
	)

	rec := httptest.NewRecorder()

	handler.SaveToken(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"error":"Invalid request body"}`,
		rec.Body.String(),
	)
}

func TestSiteTokenHandler_SaveToken_NoUserID(t *testing.T) {
	mockService := new(MockSiteTokenService)
	handler := NewSiteTokenHandler(mockService)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/save-token-user",
		strings.NewReader(`{
			"token":"test-token"
		}`),
	)

	rec := httptest.NewRecorder()

	handler.SaveToken(rec, req)

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
	assert.JSONEq(
		t,
		`{"error":"Authentication required"}`,
		rec.Body.String(),
	)
}

func TestSiteTokenHandler_SaveToken_EmptyToken(t *testing.T) {
	mockService := new(MockSiteTokenService)
	handler := NewSiteTokenHandler(mockService)

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/save-token-user",
		strings.NewReader(`{
			"token":""
		}`),
	)

	ctx := context.WithValue(
		req.Context(),
		middleware.UserIDContextKey,
		10,
	)

	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	handler.SaveToken(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Token is required"}`,
		rec.Body.String(),
	)
}

func TestSiteTokenHandler_SaveToken_ServiceError(t *testing.T) {
	mockService := new(MockSiteTokenService)
	handler := NewSiteTokenHandler(mockService)

	mockService.
		On("SaveToken", mock.Anything, 10, "test-token").
		Return(errors.New("database error"))

	req := httptest.NewRequest(
		http.MethodPost,
		"/api/save-token-user",
		strings.NewReader(`{
			"token":"test-token"
		}`),
	)

	ctx := context.WithValue(
		req.Context(),
		middleware.UserIDContextKey,
		10,
	)

	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	handler.SaveToken(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(
		t,
		`{"error":"Failed to save token"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

var _ service.SiteTokenService = (*MockSiteTokenService)(nil)
