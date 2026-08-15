package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/services"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestCheckHandler_PassCheck(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	mockService.
		On("PassCheck", mock.Anything, 1, "some text").
		Return("This is the result", nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/checks/pass-input",
		strings.NewReader(`{
			"user_id": 1,
			"user_input": "some text"
		}`),
	)

	rec := httptest.NewRecorder()

	handler.PassCheck(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(
		t,
		`{"check_result":"This is the result"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestCheckHandler_PassCheck_InvalidJSON(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	req := httptest.NewRequest(
		http.MethodPost,
		"/checks/pass-input",
		strings.NewReader(`{"user_id":`),
	)

	rec := httptest.NewRecorder()

	handler.PassCheck(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"error":"Invalid request body"}`,
		rec.Body.String(),
	)
}

func TestCheckHandler_PassCheck_ServiceError(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	mockService.
		On("PassCheck", mock.Anything, 1, "some text").
		Return("", errors.New("service error"))

	req := httptest.NewRequest(
		http.MethodPost,
		"/checks/pass-input",
		strings.NewReader(`{
			"user_id": 1,
			"user_input": "some text"
		}`),
	)

	rec := httptest.NewRecorder()

	handler.PassCheck(rec, req)

	assert.Equal(t, http.StatusBadGateway, rec.Code)
	assert.JSONEq(
		t,
		`{"error":"Failed to process check"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestCheckHandler_GetChecks(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	checks := []models.Check{
		{
			ID:          1,
			UserID:      10,
			UserInput:   "first",
			CheckResult: "result 1",
		},
		{
			ID:          2,
			UserID:      20,
			UserInput:   "second",
			CheckResult: "result 2",
		},
	}

	mockService.
		On("GetChecks", mock.Anything).
		Return(checks, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/checks/",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.GetChecks(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var response []models.Check
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))

	assert.Len(t, response, 2)
	assert.Equal(t, 1, response[0].ID)
	assert.Equal(t, "first", response[0].UserInput)

	mockService.AssertExpectations(t)
}

func TestCheckHandler_GetChecks_ServiceError(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	mockService.
		On("GetChecks", mock.Anything).
		Return(nil, errors.New("database error"))

	req := httptest.NewRequest(
		http.MethodGet,
		"/checks/",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.GetChecks(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(
		t,
		`{"error":"Server error"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestCheckHandler_GetCheckByID(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	check := &models.Check{
		ID:          1,
		UserID:      10,
		UserInput:   "test",
		CheckResult: "result",
	}

	mockService.
		On("GetCheckByID", mock.Anything, 1).
		Return(check, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/checks/1",
		nil,
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.GetCheckByID(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(
		t,
		`{
			"id":1,
			"user_id":10,
			"user_input":"test",
			"check_result":"result"
		}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestCheckHandler_GetCheckByID_InvalidID(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/checks/abc",
		nil,
	)
	req.SetPathValue("id", "abc")

	rec := httptest.NewRecorder()

	handler.GetCheckByID(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Invalid check ID"}`,
		rec.Body.String(),
	)
}

func TestCheckHandler_GetCheckByID_NotFound(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	mockService.
		On("GetCheckByID", mock.Anything, 1).
		Return(nil, service.ErrCheckNotFound)

	req := httptest.NewRequest(
		http.MethodGet,
		"/checks/1",
		nil,
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.GetCheckByID(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Check not found"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestCheckHandler_GetChecksByUserID(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	checks := []models.Check{
		{
			ID:     1,
			UserID: 5,
		},
	}

	mockService.
		On("GetChecksByUserID", mock.Anything, 5).
		Return(checks, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/checks/user/5",
		nil,
	)
	req.SetPathValue("id", "5")

	rec := httptest.NewRecorder()

	handler.GetChecksByUserID(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var response []models.Check
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))

	assert.Len(t, response, 1)
	assert.Equal(t, 5, response[0].UserID)

	mockService.AssertExpectations(t)
}

func TestCheckHandler_GetChecksByUserID_InvalidID(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/checks/user/abc",
		nil,
	)
	req.SetPathValue("id", "abc")

	rec := httptest.NewRecorder()

	handler.GetChecksByUserID(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Invalid user ID"}`,
		rec.Body.String(),
	)
}

// ----------------------------------------------------

func TestCheckHandler_AddCheck(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	mockService.
		On(
			"AddCheck",
			mock.Anything,
			&models.Check{
				UserID:      1,
				UserInput:   "input",
				CheckResult: "result",
			},
		).
		Return(nil)

	req := httptest.NewRequest(
		http.MethodPost,
		"/checks/",
		strings.NewReader(`{
			"user_id": 1,
			"user_input": "input",
			"check_result": "result"
		}`),
	)

	rec := httptest.NewRecorder()

	handler.AddCheck(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Check was added successfully"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestCheckHandler_AddCheck_InvalidJSON(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	req := httptest.NewRequest(
		http.MethodPost,
		"/checks/",
		strings.NewReader(`invalid`),
	)

	rec := httptest.NewRecorder()

	handler.AddCheck(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"error":"Invalid request body"}`,
		rec.Body.String(),
	)
}

func TestCheckHandler_AddCheck_ServiceError(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	mockService.
		On("AddCheck", mock.Anything, mock.AnythingOfType("*models.Check")).
		Return(errors.New("validation error"))

	req := httptest.NewRequest(
		http.MethodPost,
		"/checks/",
		strings.NewReader(`{
			"user_id": 1,
			"user_input": "input",
			"check_result": "result"
		}`),
	)

	rec := httptest.NewRecorder()

	handler.AddCheck(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"validation error"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestCheckHandler_UpdateCheck(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	mockService.
		On(
			"UpdateCheck",
			mock.Anything,
			&models.Check{
				ID:          1,
				UserInput:   "updated",
				CheckResult: "new result",
			},
		).
		Return(nil)

	req := httptest.NewRequest(
		http.MethodPut,
		"/checks/1",
		strings.NewReader(`{
			"user_input":"updated",
			"check_result":"new result"
		}`),
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.UpdateCheck(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Check was updated successfully"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestCheckHandler_UpdateCheck_InvalidID(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	req := httptest.NewRequest(
		http.MethodPut,
		"/checks/abc",
		strings.NewReader(`{}`),
	)
	req.SetPathValue("id", "abc")

	rec := httptest.NewRecorder()

	handler.UpdateCheck(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Invalid check ID"}`,
		rec.Body.String(),
	)
}

func TestCheckHandler_UpdateCheck_NotFound(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	mockService.
		On("UpdateCheck", mock.Anything, mock.AnythingOfType("*models.Check")).
		Return(service.ErrCheckNotFound)

	req := httptest.NewRequest(
		http.MethodPut,
		"/checks/1",
		strings.NewReader(`{
			"user_input":"updated",
			"check_result":"result"
		}`),
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.UpdateCheck(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"No check found"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestCheckHandler_RemoveCheck(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	mockService.
		On("DeleteCheck", mock.Anything, 1).
		Return(nil)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/checks/1",
		nil,
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.RemoveCheck(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Check removed successfully"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestCheckHandler_RemoveCheck_NotFound(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	mockService.
		On("DeleteCheck", mock.Anything, 1).
		Return(service.ErrCheckNotFound)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/checks/1",
		nil,
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.RemoveCheck(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"No check found"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestCheckHandler_RemoveCheck_InvalidID(t *testing.T) {
	mockService := new(MockCheckService)
	handler := NewCheckHandler(mockService)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/checks/abc",
		nil,
	)
	req.SetPathValue("id", "abc")

	rec := httptest.NewRecorder()

	handler.RemoveCheck(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Invalid check ID"}`,
		rec.Body.String(),
	)
}

var _ service.CheckService = (*MockCheckService)(nil)
var _ = context.Background
