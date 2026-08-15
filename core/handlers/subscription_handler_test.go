package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestSubscriptionHandler_GetSubscriptions(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	subscriptions := []models.Subscription{
		{
			ID:        1,
			UserID:    10,
			StartDate: start,
			EndDate:   end,
		},
	}

	mockService.
		On("GetSubscriptions", mock.Anything).
		Return(subscriptions, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/subscriptions/",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.GetSubscriptions(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var response []models.Subscription
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))

	assert.Len(t, response, 1)
	assert.Equal(t, 1, response[0].ID)
	assert.Equal(t, 10, response[0].UserID)

	mockService.AssertExpectations(t)
}

func TestSubscriptionHandler_GetSubscriptions_ServiceError(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	mockService.
		On("GetSubscriptions", mock.Anything).
		Return(nil, errors.New("database error"))

	req := httptest.NewRequest(
		http.MethodGet,
		"/subscriptions/",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.GetSubscriptions(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(
		t,
		`{"error":"Server error"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestSubscriptionHandler_GetSubscriptionByID(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	subscription := &models.Subscription{
		ID:        1,
		UserID:    10,
		StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
	}

	mockService.
		On("GetSubscriptionByID", mock.Anything, 1).
		Return(subscription, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/subscriptions/1",
		nil,
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.GetSubscriptionByID(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(
		t,
		`{
			"id":1,
			"user_id":10,
			"start_date":"2026-01-01T00:00:00Z",
			"end_date":"2026-02-01T00:00:00Z"
		}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestSubscriptionHandler_GetSubscriptionByID_InvalidID(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/subscriptions/abc",
		nil,
	)
	req.SetPathValue("id", "abc")

	rec := httptest.NewRecorder()

	handler.GetSubscriptionByID(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Invalid subscription ID"}`,
		rec.Body.String(),
	)
}

func TestSubscriptionHandler_GetSubscriptionByID_NotFound(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	mockService.
		On("GetSubscriptionByID", mock.Anything, 1).
		Return(nil, service.ErrSubscriptionNotFound)

	req := httptest.NewRequest(
		http.MethodGet,
		"/subscriptions/1",
		nil,
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.GetSubscriptionByID(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Subscription not found"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestSubscriptionHandler_GetSubscriptionsByUserID(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	subscriptions := []models.Subscription{
		{
			ID:     1,
			UserID: 5,
		},
	}

	mockService.
		On("GetSubscriptionsByUserID", mock.Anything, 5).
		Return(subscriptions, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/subscriptions/user/5",
		nil,
	)
	req.SetPathValue("id", "5")

	rec := httptest.NewRecorder()

	handler.GetSubscriptionsByUserID(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var response []models.Subscription
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))

	assert.Len(t, response, 1)
	assert.Equal(t, 5, response[0].UserID)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestSubscriptionHandler_AddSubscription(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	end := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)

	mockService.
		On(
			"CreateSubscription",
			mock.Anything,
			&models.Subscription{
				UserID:    10,
				StartDate: start,
				EndDate:   end,
			},
		).
		Return(nil)

	body := `{
		"user_id":10,
		"start_date":"2026-01-01T00:00:00Z",
		"end_date":"2026-02-01T00:00:00Z"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/subscriptions/",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()

	handler.AddSubscription(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Subscription added successfully"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestSubscriptionHandler_AddSubscription_InvalidData(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	mockService.
		On(
			"CreateSubscription",
			mock.Anything,
			mock.AnythingOfType("*models.Subscription"),
		).
		Return(service.ErrInvalidSubscription)

	body := `{
		"user_id":10,
		"start_date":"2026-02-01T00:00:00Z",
		"end_date":"2026-01-01T00:00:00Z"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/subscriptions/",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()

	handler.AddSubscription(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Invalid subscription data"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestSubscriptionHandler_AddSubscription_ServiceError(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	mockService.
		On(
			"CreateSubscription",
			mock.Anything,
			mock.AnythingOfType("*models.Subscription"),
		).
		Return(errors.New("database error"))

	body := `{
		"user_id":10,
		"start_date":"2026-01-01T00:00:00Z",
		"end_date":"2026-02-01T00:00:00Z"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/subscriptions/",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()

	handler.AddSubscription(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(
		t,
		`{"error":"Server error"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestSubscriptionHandler_UpdateSubscription(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	existing := &models.Subscription{
		ID:        1,
		UserID:    10,
		StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:   time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
	}

	newEnd := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)

	mockService.
		On("GetSubscriptionByID", mock.Anything, 1).
		Return(existing, nil)

	mockService.
		On(
			"UpdateSubscription",
			mock.Anything,
			&models.Subscription{
				ID:        1,
				UserID:    10,
				StartDate: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   newEnd,
			},
		).
		Return(nil)

	req := httptest.NewRequest(
		http.MethodPut,
		"/subscriptions/1",
		strings.NewReader(`{
			"end_date":"2026-03-01T00:00:00Z"
		}`),
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.UpdateSubscription(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Subscription updated successfully"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestSubscriptionHandler_UpdateSubscription_NotFound(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	mockService.
		On("GetSubscriptionByID", mock.Anything, 1).
		Return(nil, service.ErrSubscriptionNotFound)

	req := httptest.NewRequest(
		http.MethodPut,
		"/subscriptions/1",
		strings.NewReader(`{}`),
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.UpdateSubscription(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Subscription not found"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestSubscriptionHandler_DeleteSubscription(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	mockService.
		On("DeleteSubscription", mock.Anything, 1).
		Return(nil)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/subscriptions/1",
		nil,
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.DeleteSubscription(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Subscription deleted successfully"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestSubscriptionHandler_DeleteSubscription_NotFound(t *testing.T) {
	mockService := new(MockSubscriptionService)
	handler := NewSubscriptionHandler(mockService)

	mockService.
		On("DeleteSubscription", mock.Anything, 1).
		Return(service.ErrSubscriptionNotFound)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/subscriptions/1",
		nil,
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.DeleteSubscription(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Subscription not found"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}
