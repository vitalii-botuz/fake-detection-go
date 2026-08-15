package handlers

import (
	"net/http"

	"FakeDetectionGo/core/middleware"
	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/services"
)

type SiteTokenHandler struct {
	service service.SiteTokenService
}

func NewSiteTokenHandler(
	service service.SiteTokenService,
) *SiteTokenHandler {
	return &SiteTokenHandler{
		service: service,
	}
}

func (h *SiteTokenHandler) SaveToken(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request models.SaveTokenRequest

	if err := decodeJSON(r, &request); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	userIDValue := r.Context().Value(
		middleware.UserIDContextKey,
	)

	userID, ok := userIDValue.(int)

	if !ok {
		writeError(
			w,
			http.StatusUnauthorized,
			"Authentication required",
		)
		return
	}

	if request.Token == "" {
		writeMessage(
			w,
			http.StatusBadRequest,
			"Token is required",
		)
		return
	}

	err := h.service.SaveToken(
		r.Context(),
		userID,
		request.Token,
	)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"Failed to save token",
		)
		return
	}

	writeMessage(
		w,
		http.StatusOK,
		"Token saved successfully",
	)
}
