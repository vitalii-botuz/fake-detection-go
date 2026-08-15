package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/services"
)

type CheckHandler struct {
	service service.CheckService
}

func NewCheckHandler(
	service service.CheckService,
) *CheckHandler {
	return &CheckHandler{
		service: service,
	}
}

type PassCheckRequest struct {
	UserID    int    `json:"user_id"`
	UserInput string `json:"user_input"`
}

type AddCheckRequest struct {
	UserID      int    `json:"user_id"`
	UserInput   string `json:"user_input"`
	CheckResult string `json:"check_result"`
}

type UpdateCheckRequest struct {
	UserInput   *string `json:"user_input"`
	CheckResult *string `json:"check_result"`
}

func (h *CheckHandler) PassCheck(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request PassCheckRequest

	if err := decodeJSON(
		r,
		&request,
	); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	result, err := h.service.PassCheck(
		r.Context(),
		request.UserID,
		request.UserInput,
	)

	if err != nil {
		writeError(
			w,
			http.StatusBadGateway,
			"Failed to process check",
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		map[string]string{
			"check_result": result,
		},
	)
}

func (h *CheckHandler) GetChecks(
	w http.ResponseWriter,
	r *http.Request,
) {
	checks, err := h.service.GetChecks(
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
		checks,
	)
}

func (h *CheckHandler) GetCheckByID(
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
			"Invalid check ID",
		)
		return
	}

	check, err := h.service.GetCheckByID(
		r.Context(),
		id,
	)

	if errors.Is(
		err,
		service.ErrCheckNotFound,
	) {
		writeMessage(
			w,
			http.StatusNotFound,
			"Check not found",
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
		check,
	)
}

func (h *CheckHandler) GetChecksByUserID(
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

	checks, err := h.service.GetChecksByUserID(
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
		checks,
	)
}

func (h *CheckHandler) AddCheck(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request AddCheckRequest

	if err := decodeJSON(
		r,
		&request,
	); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	check := &models.Check{
		UserID:      request.UserID,
		UserInput:   request.UserInput,
		CheckResult: request.CheckResult,
	}

	if err := h.service.AddCheck(
		r.Context(),
		check,
	); err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	writeMessage(
		w,
		http.StatusCreated,
		"Check was added successfully",
	)
}

func (h *CheckHandler) UpdateCheck(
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
			"Invalid check ID",
		)
		return
	}

	var request UpdateCheckRequest

	if err := decodeJSON(
		r,
		&request,
	); err != nil {
		writeError(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	check := &models.Check{
		ID: id,
	}

	if request.UserInput != nil {
		check.UserInput = *request.UserInput
	}

	if request.CheckResult != nil {
		check.CheckResult = *request.CheckResult
	}

	if err := h.service.UpdateCheck(
		r.Context(),
		check,
	); errors.Is(
		err,
		service.ErrCheckNotFound,
	) {
		writeMessage(
			w,
			http.StatusNotFound,
			"No check found",
		)
		return
	} else if err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	writeMessage(
		w,
		http.StatusOK,
		"Check was updated successfully",
	)
}

func (h *CheckHandler) RemoveCheck(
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
			"Invalid check ID",
		)
		return
	}

	if err := h.service.DeleteCheck(
		r.Context(),
		id,
	); errors.Is(
		err,
		service.ErrCheckNotFound,
	) {
		writeMessage(
			w,
			http.StatusNotFound,
			"No check found",
		)
		return
	} else if err != nil {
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
		"Check removed successfully",
	)
}
