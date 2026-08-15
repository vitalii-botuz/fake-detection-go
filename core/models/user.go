package models

type User struct {
	ID          int
	Email       string
	Username    string
	Password    string
	Avatar      *string
	Status      string
	FirstName   string
	LastName    string
	Age         int
	Gender      string
	Address     string
	PhoneNumber string
}

type UserResponse struct {
	ID          int     `json:"id"`
	Email       string  `json:"email"`
	Username    string  `json:"username"`
	Avatar      *string `json:"avatar"`
	Status      string  `json:"status"`
	FirstName   string  `json:"first_name"`
	LastName    string  `json:"last_name"`
	Age         int     `json:"age"`
	Gender      string  `json:"gender"`
	Address     string  `json:"address"`
	PhoneNumber string  `json:"phone_number"`
}

func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:          u.ID,
		Email:       u.Email,
		Username:    u.Username,
		Avatar:      u.Avatar,
		Status:      u.Status,
		FirstName:   u.FirstName,
		LastName:    u.LastName,
		Age:         u.Age,
		Gender:      u.Gender,
		Address:     u.Address,
		PhoneNumber: u.PhoneNumber,
	}
}
