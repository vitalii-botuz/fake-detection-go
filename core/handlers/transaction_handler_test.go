package handlers

import (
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

func TestTransactionHandler_GetTransactions(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	status := "success"

	transactions := []models.Transaction{
		{
			ID:       1,
			UserID:   10,
			OrderID:  100,
			Amount:   99.99,
			Currency: "UAH",
			Status:   &status,
		},
	}

	mockService.
		On("GetTransactions", mock.Anything).
		Return(transactions, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/transactions/",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.GetTransactions(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var response []models.Transaction
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))

	assert.Len(t, response, 1)
	assert.Equal(t, 1, response[0].ID)
	assert.Equal(t, 99.99, response[0].Amount)

	mockService.AssertExpectations(t)
}

func TestTransactionHandler_GetTransactions_ServiceError(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	mockService.
		On("GetTransactions", mock.Anything).
		Return(nil, errors.New("database error"))

	req := httptest.NewRequest(
		http.MethodGet,
		"/transactions/",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.GetTransactions(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(
		t,
		`{"error":"Server error"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestTransactionHandler_GetTransactionByID(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	transaction := &models.Transaction{
		ID:       1,
		UserID:   10,
		OrderID:  100,
		Amount:   99.99,
		Currency: "UAH",
	}

	mockService.
		On("GetTransactionByID", mock.Anything, 1).
		Return(transaction, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/transactions/1",
		nil,
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.GetTransactionByID(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var response models.Transaction
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))

	assert.Equal(t, 1, response.ID)
	assert.Equal(t, 100, response.OrderID)

	mockService.AssertExpectations(t)
}

func TestTransactionHandler_GetTransactionByID_InvalidID(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	req := httptest.NewRequest(
		http.MethodGet,
		"/transactions/abc",
		nil,
	)
	req.SetPathValue("id", "abc")

	rec := httptest.NewRecorder()

	handler.GetTransactionByID(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Invalid transaction ID"}`,
		rec.Body.String(),
	)
}

func TestTransactionHandler_GetTransactionByID_NotFound(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	mockService.
		On("GetTransactionByID", mock.Anything, 1).
		Return(nil, service.ErrTransactionNotFound)

	req := httptest.NewRequest(
		http.MethodGet,
		"/transactions/1",
		nil,
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.GetTransactionByID(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Transaction not found"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestTransactionHandler_GetTransactionsByUserID(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	transactions := []models.Transaction{
		{
			ID:     1,
			UserID: 10,
		},
	}

	mockService.
		On("GetTransactionsByUserID", mock.Anything, 10).
		Return(transactions, nil)

	req := httptest.NewRequest(
		http.MethodGet,
		"/transactions/user/10",
		nil,
	)
	req.SetPathValue("id", "10")

	rec := httptest.NewRecorder()

	handler.GetTransactionsByUserID(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var response []models.Transaction
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))

	assert.Len(t, response, 1)
	assert.Equal(t, 10, response[0].UserID)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestTransactionHandler_AddTransaction(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	status := "success"
	description := "test payment"
	card := "4111111111111111"

	mockService.
		On(
			"AddTransaction",
			mock.Anything,
			&models.Transaction{
				UserID:      10,
				OrderID:     100,
				Amount:      100,
				Currency:    "UAH",
				Status:      &status,
				Description: &description,
				Card:        &card,
			},
		).
		Return(nil)

	body := `{
		"user_id":10,
		"order_id":100,
		"amount":100,
		"currency":"UAH",
		"status":"success",
		"description":"test payment",
		"card":"4111111111111111"
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/transactions/",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()

	handler.AddTransaction(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Transaction added successfully"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestTransactionHandler_AddTransaction_InvalidJSON(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	req := httptest.NewRequest(
		http.MethodPost,
		"/transactions/",
		strings.NewReader(`invalid`),
	)

	rec := httptest.NewRecorder()

	handler.AddTransaction(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"error":"Invalid request body"}`,
		rec.Body.String(),
	)
}

func TestTransactionHandler_AddTransaction_ValidationError(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	body := `{
		"user_id":0,
		"order_id":0,
		"amount":0,
		"currency":"",
		"status":"",
		"description":"",
		"card":""
	}`

	req := httptest.NewRequest(
		http.MethodPost,
		"/transactions/",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()

	handler.AddTransaction(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	// Здесь проверяем только статус.
	// Конкретный текст приходит из ValidateAddTransaction.
	assert.NotEmpty(t, rec.Body.String())
}

func TestTransactionHandler_AddTransaction_ServiceError(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	status := "success"
	description := "test payment"
	card := "4111111111111111"

	mockService.
		On("AddTransaction", mock.Anything, mock.AnythingOfType("*models.Transaction")).
		Return(errors.New("database error"))

	body := `{
		"user_id":10,
		"order_id":100,
		"amount":100,
		"currency":"UAH",
		"status":"success",
		"description":"test payment",
		"card":"4111111111111111"
	}`

	_ = status
	_ = description
	_ = card

	req := httptest.NewRequest(
		http.MethodPost,
		"/transactions/",
		strings.NewReader(body),
	)

	rec := httptest.NewRecorder()

	handler.AddTransaction(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.JSONEq(
		t,
		`{"error":"Server error"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestTransactionHandler_UpdateTransaction(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	amount := 150.0
	currency := "UAH"

	mockService.
		On(
			"UpdateTransaction",
			mock.Anything,
			&models.Transaction{
				ID:       1,
				Amount:   amount,
				Currency: currency,
			},
		).
		Return(nil)

	req := httptest.NewRequest(
		http.MethodPut,
		"/transactions/1",
		strings.NewReader(`{
			"amount":150,
			"currency":"UAH"
		}`),
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.UpdateTransaction(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Transaction updated successfully"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestTransactionHandler_UpdateTransaction_InvalidID(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	req := httptest.NewRequest(
		http.MethodPut,
		"/transactions/abc",
		strings.NewReader(`{}`),
	)
	req.SetPathValue("id", "abc")

	rec := httptest.NewRecorder()

	handler.UpdateTransaction(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Invalid transaction ID"}`,
		rec.Body.String(),
	)
}

func TestTransactionHandler_UpdateTransaction_NotFound(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	mockService.
		On(
			"UpdateTransaction",
			mock.Anything,
			mock.AnythingOfType("*models.Transaction"),
		).
		Return(service.ErrTransactionNotFound)

	req := httptest.NewRequest(
		http.MethodPut,
		"/transactions/1",
		strings.NewReader(`{
			"amount":150
		}`),
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.UpdateTransaction(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Transaction not found"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

// ----------------------------------------------------

func TestTransactionHandler_DeleteTransaction(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	mockService.
		On("DeleteTransaction", mock.Anything, 1).
		Return(nil)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/transactions/1",
		nil,
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.DeleteTransaction(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Transaction deleted successfully"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestTransactionHandler_DeleteTransaction_NotFound(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	mockService.
		On("DeleteTransaction", mock.Anything, 1).
		Return(service.ErrTransactionNotFound)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/transactions/1",
		nil,
	)
	req.SetPathValue("id", "1")

	rec := httptest.NewRecorder()

	handler.DeleteTransaction(rec, req)

	assert.Equal(t, http.StatusNotFound, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Transaction not found"}`,
		rec.Body.String(),
	)

	mockService.AssertExpectations(t)
}

func TestTransactionHandler_DeleteTransaction_InvalidID(t *testing.T) {
	mockService := new(MockTransactionService)
	handler := NewTransactionHandler(mockService)

	req := httptest.NewRequest(
		http.MethodDelete,
		"/transactions/abc",
		nil,
	)
	req.SetPathValue("id", "abc")

	rec := httptest.NewRecorder()

	handler.DeleteTransaction(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.JSONEq(
		t,
		`{"message":"Invalid transaction ID"}`,
		rec.Body.String(),
	)
}
