package handlers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"FakeDetectionGo/core/functions"
	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/services"

	transactionValidation "FakeDetectionGo/core/functions/validation/transactions"
)

type TransactionHandler struct {
	service service.TransactionService
}

func NewTransactionHandler(
	service service.TransactionService,
) *TransactionHandler {
	return &TransactionHandler{
		service: service,
	}
}

type PassPaymentRequest struct {
	UserID       int     `json:"user_id"`
	Amount       float64 `json:"amount"`
	Currency     string  `json:"currency"`
	Description  string  `json:"description"`
	Card         string  `json:"card"`
	CardExpMonth string  `json:"card_exp_month"`
	CardExpYear  string  `json:"card_exp_year"`
}

func (h *TransactionHandler) PassPayment(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request PassPaymentRequest

	if err := decodeJSON(r, &request); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	if err := functions.PaymentDataValidation(
		request.Amount,
		request.Currency,
		request.Description,
		request.Card,
		request.CardExpMonth,
		request.CardExpYear,
	); err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	success, err := h.service.PassPayment(
		r.Context(),
		&service.PaymentData{
			UserID:       request.UserID,
			Amount:       request.Amount,
			Currency:     request.Currency,
			Description:  request.Description,
			Card:         request.Card,
			CardExpMonth: request.CardExpMonth,
			CardExpYear:  request.CardExpYear,
		},
	)

	if err != nil {
		fmt.Println("PassPayment:", err)

		writeError(
			w,
			http.StatusBadGateway,
			"Payment service unavailable",
		)

		return
	}

	if success {
		writeJSON(
			w,
			http.StatusOK,
			map[string]any{
				"success": true,
				"message": "Payment successful",
			},
		)

		return
	}

	writeJSON(
		w,
		http.StatusOK,
		map[string]any{
			"success": false,
			"message": "Failed to process payment",
		},
	)
}

func (h *TransactionHandler) GetTransactions(
	w http.ResponseWriter,
	r *http.Request,
) {
	data, err := h.service.GetTransactions(
		r.Context(),
	)

	if err != nil {
		fmt.Println("GetTransactions:", err)

		writeError(
			w,
			http.StatusInternalServerError,
			"Server error",
		)

		return
	}

	writeJSON(
		w,
		http.StatusOK,
		data,
	)
}

func (h *TransactionHandler) GetTransactionByID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(
		r.PathValue("id"),
	)

	if err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			"Invalid transaction ID",
		)

		return
	}

	transaction, err := h.service.GetTransactionByID(
		r.Context(),
		id,
	)

	if errors.Is(err, service.ErrTransactionNotFound) {
		writeMessage(
			w,
			http.StatusNotFound,
			"Transaction not found",
		)

		return
	}

	if err != nil {
		fmt.Println("GetTransactionByID:", err)

		writeError(
			w,
			http.StatusInternalServerError,
			"Server error",
		)

		return
	}

	writeJSON(
		w,
		http.StatusOK,
		transaction,
	)
}

func (h *TransactionHandler) GetTransactionsByUserID(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(
		r.PathValue("id"),
	)

	if err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			"Invalid user ID",
		)

		return
	}

	data, err := h.service.GetTransactionsByUserID(
		r.Context(),
		id,
	)

	if err != nil {
		fmt.Println("GetTransactionsByUserID:", err)

		writeError(
			w,
			http.StatusInternalServerError,
			"Server error",
		)

		return
	}

	writeJSON(
		w,
		http.StatusOK,
		data,
	)
}

type AddTransactionRequest struct {
	UserID      int     `json:"user_id"`
	OrderID     int     `json:"order_id"`
	Amount      float64 `json:"amount"`
	Currency    string  `json:"currency"`
	Status      string  `json:"status"`
	Description string  `json:"description"`
	Card        string  `json:"card"`
}

func (h *TransactionHandler) AddTransaction(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request AddTransactionRequest

	if err := decodeJSON(r, &request); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)

		return
	}

	if err := transactionValidation.ValidateAddTransaction(
		float64(request.UserID),
		float64(request.OrderID),
		request.Amount,
		request.Currency,
		request.Status,
		request.Description,
		request.Card,
	); err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			err.Error(),
		)

		return
	}

	status := request.Status
	description := request.Description
	card := request.Card

	transaction := &models.Transaction{
		UserID:      request.UserID,
		OrderID:     request.OrderID,
		Amount:      request.Amount,
		Currency:    request.Currency,
		Status:      &status,
		Description: &description,
		Card:        &card,
	}

	if err := h.service.AddTransaction(
		r.Context(),
		transaction,
	); err != nil {
		fmt.Println("AddTransaction:", err)

		writeError(
			w,
			http.StatusInternalServerError,
			"Server error",
		)

		return
	}

	writeMessage(
		w,
		http.StatusCreated,
		"Transaction added successfully",
	)
}

func (h *TransactionHandler) UpdateTransaction(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(
		r.PathValue("id"),
	)

	if err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			"Invalid transaction ID",
		)

		return
	}

	var request struct {
		OrderID     *int     `json:"order_id"`
		Amount      *float64 `json:"amount"`
		Currency    *string  `json:"currency"`
		Status      *string  `json:"status"`
		Description *string  `json:"description"`
		Card        *string  `json:"card"`
	}

	if err := decodeJSON(r, &request); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)

		return
	}

	if err := transactionValidation.ValidateUpdateTransaction(
		request.OrderID,
		request.Amount,
		request.Currency,
		request.Status,
		request.Description,
		request.Card,
	); err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			err.Error(),
		)

		return
	}

	transaction := &models.Transaction{
		ID:          id,
		OrderID:     valueOrZero(request.OrderID),
		Amount:      valueOrFloat(request.Amount),
		Currency:    valueOrEmpty(request.Currency),
		Status:      request.Status,
		Description: request.Description,
		Card:        request.Card,
	}

	if err := h.service.UpdateTransaction(
		r.Context(),
		transaction,
	); errors.Is(err, service.ErrTransactionNotFound) {

		writeMessage(
			w,
			http.StatusNotFound,
			"Transaction not found",
		)

		return
	} else if err != nil {
		fmt.Println("UpdateTransaction:", err)

		writeError(
			w,
			http.StatusInternalServerError,
			"Server error",
		)

		return
	}

	writeMessage(
		w,
		http.StatusOK,
		"Transaction updated successfully",
	)
}

func (h *TransactionHandler) DeleteTransaction(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(
		r.PathValue("id"),
	)

	if err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			"Invalid transaction ID",
		)

		return
	}

	err = h.service.DeleteTransaction(
		r.Context(),
		id,
	)

	if errors.Is(err, service.ErrTransactionNotFound) {
		writeMessage(
			w,
			http.StatusNotFound,
			"Transaction not found",
		)

		return
	}

	if err != nil {
		fmt.Println("DeleteTransaction:", err)

		writeError(
			w,
			http.StatusInternalServerError,
			"Server error",
		)

		return
	}

	writeMessage(
		w,
		http.StatusOK,
		"Transaction deleted successfully",
	)
}
