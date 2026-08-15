package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"FakeDetectionGo/core/models"
	"FakeDetectionGo/core/services"
)

type UserHandler struct {
	service     service.UserService
	authService service.AuthService
}

func NewUserHandler(
	service service.UserService,
	authService service.AuthService,
) *UserHandler {
	return &UserHandler{
		service:     service,
		authService: authService,
	}
}

func (h *UserHandler) GetUsers(
	w http.ResponseWriter,
	r *http.Request,
) {

	users, err := h.service.GetUsers(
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

	responses := make(
		[]models.UserResponse,
		0,
		len(users),
	)

	for i := range users {
		responses = append(
			responses,
			users[i].ToResponse(),
		)
	}

	writeJSON(
		w,
		http.StatusOK,
		responses,
	)
}

func (h *UserHandler) GetUserByID(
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

	user, err := h.service.GetUserByID(
		r.Context(),
		id,
	)

	if errors.Is(
		err,
		service.ErrUserNotFound,
	) {
		writeMessage(
			w,
			http.StatusNotFound,
			"User not found",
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
		user.ToResponse(),
	)
}

func (h *UserHandler) GetUserByEmail(
	w http.ResponseWriter,
	r *http.Request,
) {

	email := r.PathValue("email")

	user, err := h.service.GetUserByEmail(
		r.Context(),
		email,
	)

	if errors.Is(
		err,
		service.ErrUserNotFound,
	) {
		writeMessage(
			w,
			http.StatusNotFound,
			"User not found",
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
		user.ToResponse(),
	)
}

func (h *UserHandler) RegisterUser(
	w http.ResponseWriter,
	r *http.Request,
) {
	var request models.RegisterUserRequest

	if err := decodeJSON(
		r,
		&request,
	); err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	user := &models.User{
		Email:       request.Email,
		Username:    request.Username,
		Password:    request.Password,
		Avatar:      request.Avatar,
		Status:      "basic",
		FirstName:   request.FirstName,
		LastName:    request.LastName,
		Age:         request.Age,
		Gender:      request.Gender,
		Address:     request.Address,
		PhoneNumber: request.PhoneNumber,
	}

	user, err := h.service.Register(
		r.Context(),
		user,
	)

	if errors.Is(
		err,
		service.ErrEmailAlreadyExist,
	) {
		writeMessage(
			w,
			http.StatusConflict,
			"Email already exists",
		)
		return
	}

	if err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	auth, err := h.authService.CreateAuthTokens(
		r.Context(),
		user,
	)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"Failed to create authentication tokens",
		)
		return
	}

	writeJSON(
		w,
		http.StatusCreated,
		auth,
	)
}

func (h *UserHandler) LoginUser(
	w http.ResponseWriter,
	r *http.Request,
) {

	var request models.LoginUserRequest

	if err := decodeJSON(
		r,
		&request,
	); err != nil {

		writeMessage(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	user, err := h.service.Login(
		r.Context(),
		request.Email,
		request.Password,
	)

	if errors.Is(
		err,
		service.ErrInvalidCredentials,
	) {
		writeMessage(
			w,
			http.StatusUnauthorized,
			"Invalid email or password",
		)
		return
	}

	if err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			err.Error(),
		)
		return
	}

	auth, err := h.authService.CreateAuthTokens(
		r.Context(),
		user,
	)

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"Failed to create authentication tokens",
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		auth,
	)
}

func (h *UserHandler) RefreshToken(
	w http.ResponseWriter,
	r *http.Request,
) {

	var request models.RefreshTokenRequest

	if err := decodeJSON(
		r,
		&request,
	); err != nil {

		writeMessage(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	auth, err := h.authService.Refresh(
		r.Context(),
		request.RefreshToken,
	)

	if errors.Is(
		err,
		service.ErrRefreshTokenInvalid,
	) ||
		errors.Is(
			err,
			service.ErrRefreshTokenExpired,
		) ||
		errors.Is(
			err,
			service.ErrRefreshTokenRevoked,
		) {

		writeMessage(
			w,
			http.StatusUnauthorized,
			"Invalid or expired refresh token",
		)
		return
	}

	if err != nil {
		writeError(
			w,
			http.StatusInternalServerError,
			"Failed to refresh token",
		)
		return
	}

	writeJSON(
		w,
		http.StatusOK,
		auth,
	)
}

func (h *UserHandler) Logout(
	w http.ResponseWriter,
	r *http.Request,
) {

	var request models.LogoutRequest

	if err := decodeJSON(
		r,
		&request,
	); err != nil {

		writeMessage(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	if err := h.authService.Logout(
		r.Context(),
		request.RefreshToken,
	); err != nil {

		writeError(
			w,
			http.StatusInternalServerError,
			"Failed to logout",
		)
		return
	}

	writeMessage(
		w,
		http.StatusOK,
		"Logged out successfully",
	)
}

func (h *UserHandler) UpdateUser(
	w http.ResponseWriter,
	r *http.Request,
) {
	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			"Invalid user ID",
		)
		return
	}

	var request models.UpdateUserRequest

	if err := decodeJSON(r, &request); err != nil {
		writeMessage(
			w,
			http.StatusBadRequest,
			"Invalid request body",
		)
		return
	}

	user := &models.User{
		ID:          id,
		Email:       valueOrEmpty(request.Email),
		Username:    valueOrEmpty(request.Username),
		Password:    valueOrEmpty(request.Password),
		Avatar:      request.Avatar,
		FirstName:   valueOrEmpty(request.FirstName),
		LastName:    valueOrEmpty(request.LastName),
		Age:         valueOrZero(request.Age),
		Gender:      valueOrEmpty(request.Gender),
		Address:     valueOrEmpty(request.Address),
		PhoneNumber: valueOrEmpty(request.PhoneNumber),
	}

	err = h.service.Update(
		r.Context(),
		user,
	)

	if errors.Is(err, service.ErrUserNotFound) {
		writeMessage(
			w,
			http.StatusNotFound,
			"User does not exist in the database",
		)
		return
	}

	if err != nil {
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
		"User updated successfully",
	)
}

func (h *UserHandler) RemoveUser(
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

	err = h.service.Delete(
		r.Context(),
		id,
	)

	if errors.Is(
		err,
		service.ErrUserNotFound,
	) {
		writeMessage(
			w,
			http.StatusNotFound,
			"User does not exist in the database",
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
		"User removed successfully",
	)
}
