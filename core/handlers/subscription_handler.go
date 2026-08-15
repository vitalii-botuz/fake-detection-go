package handlers

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"FakeDetectionGo/core/models"
	service "FakeDetectionGo/core/services"
)

type SubscriptionHandler struct {
	service service.SubscriptionService
}

func NewSubscriptionHandler(
	service service.SubscriptionService,
) *SubscriptionHandler {
	return &SubscriptionHandler{
		service: service,
	}
}

type AddSubscriptionRequest struct {
	UserID    int       `json:"user_id"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}

type UpdateSubscriptionRequest struct {
	StartDate *time.Time `json:"start_date"`
	EndDate   *time.Time `json:"end_date"`
}

func (h *SubscriptionHandler) GetSubscriptions(
	w http.ResponseWriter,
	r *http.Request,
) {
	subscriptions, err := h.service.GetSubscriptions(
		r.Context(),
	)

	if err != nil {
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
		subscriptions,
	)
}

func (h *SubscriptionHandler) GetSubscriptionByID(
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
			"Invalid subscription ID",
		)
		return
	}

	subscription, err := h.service.GetSubscriptionByID(
		r.Context(),
		id,
	)

	if errors.Is(err, service.ErrSubscriptionNotFound) {
		writeMessage(
			w,
			http.StatusNotFound,
			"Subscription not found",
		)
		return
	}

	if err != nil {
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
		subscription,
	)
}

func (h *SubscriptionHandler) GetSubscriptionsByUserID(
	w http.ResponseWriter,
	r *http.Request,
) {
	userID, err := strconv.Atoi(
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

	subscriptions, err := h.service.GetSubscriptionsByUserID(
		r.Context(),
		userID,
	)

	if err != nil {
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
		subscriptions,
	)
}

func (h *SubscriptionHandler) AddSubscription(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request AddSubscriptionRequest

	if err := decodeJSON(r, &request); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	subscription := &models.Subscription{
		UserID:    request.UserID,
		StartDate: request.StartDate,
		EndDate:   request.EndDate,
	}

	err := h.service.CreateSubscription(
		r.Context(),
		subscription,
	)

	if errors.Is(err, service.ErrInvalidSubscription) {
		writeMessage(
			w,
			http.StatusBadRequest,
			"Invalid subscription data",
		)
		return
	}

	if err != nil {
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
		"Subscription added successfully",
	)
}

func (h *SubscriptionHandler) UpdateSubscription(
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
			"Invalid subscription ID",
		)
		return
	}

	var request UpdateSubscriptionRequest

	if err := decodeJSON(r, &request); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	existing, err := h.service.GetSubscriptionByID(
		r.Context(),
		id,
	)

	if errors.Is(err, service.ErrSubscriptionNotFound) {
		writeMessage(
			w,
			http.StatusNotFound,
			"Subscription not found",
		)
		return
	}

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"Server error",
		)
		return
	}

	if request.StartDate != nil {
		existing.StartDate = *request.StartDate
	}

	if request.EndDate != nil {
		existing.EndDate = *request.EndDate
	}

	err = h.service.UpdateSubscription(
		r.Context(),
		existing,
	)

	if errors.Is(err, service.ErrSubscriptionNotFound) {
		writeMessage(
			w,
			http.StatusNotFound,
			"Subscription not found",
		)
		return
	}

	if errors.Is(err, service.ErrInvalidSubscription) {
		writeMessage(
			w,
			http.StatusBadRequest,
			"Invalid subscription dates",
		)
		return
	}

	if err != nil {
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
		"Subscription updated successfully",
	)
}

func (h *SubscriptionHandler) DeleteSubscription(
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
			"Invalid subscription ID",
		)
		return
	}

	err = h.service.DeleteSubscription(
		r.Context(),
		id,
	)

	if errors.Is(err, service.ErrSubscriptionNotFound) {
		writeMessage(
			w,
			http.StatusNotFound,
			"Subscription not found",
		)
		return
	}

	if err != nil {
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
		"Subscription deleted successfully",
	)
}
