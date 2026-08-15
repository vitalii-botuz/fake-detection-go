package models

type RegisterUserRequest struct {
	Email       string  `json:"email"`
	Username    string  `json:"username"`
	Password    string  `json:"password"`
	Avatar      *string `json:"avatar"`
	FirstName   string  `json:"first_name"`
	LastName    string  `json:"last_name"`
	Age         int     `json:"age"`
	Gender      string  `json:"gender"`
	Address     string  `json:"address"`
	PhoneNumber string  `json:"phone_number"`
}

type LoginUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type UpdateUserRequest struct {
	Email       *string `json:"email"`
	Username    *string `json:"username"`
	Password    *string `json:"password"`
	Avatar      *string `json:"avatar"`
	FirstName   *string `json:"first_name"`
	LastName    *string `json:"last_name"`
	Age         *int    `json:"age"`
	Gender      *string `json:"gender"`
	Address     *string `json:"address"`
	PhoneNumber *string `json:"phone_number"`
}
