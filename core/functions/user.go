package functions

import (
	"fmt"
	"unicode/utf8"

	"FakeDetectionGo/core/models"
)

func ValidateCreateUser(req models.RegisterUserRequest) error {
	if utf8.RuneCountInString(req.Username) > 64 {
		return fmt.Errorf("invalid username")
	}

	if utf8.RuneCountInString(req.Password) > 64 {
		return fmt.Errorf("invalid password")
	}

	if utf8.RuneCountInString(req.FirstName) > 30 {
		return fmt.Errorf("invalid first name")
	}

	if utf8.RuneCountInString(req.LastName) > 30 {
		return fmt.Errorf("invalid last name")
	}

	if req.Age <= 0 {
		return fmt.Errorf("invalid age")
	}

	if utf8.RuneCountInString(req.Gender) != 1 {
		return fmt.Errorf("invalid gender")
	}

	if utf8.RuneCountInString(req.Address) > 64 {
		return fmt.Errorf("invalid address")
	}

	return nil
}

func ValidateUpdateUser(req models.UpdateUserRequest) error {
	if req.Username != nil &&
		utf8.RuneCountInString(*req.Username) > 64 {
		return fmt.Errorf("invalid username")
	}

	if req.Password != nil &&
		utf8.RuneCountInString(*req.Password) > 64 {
		return fmt.Errorf("invalid password")
	}

	if req.FirstName != nil &&
		utf8.RuneCountInString(*req.FirstName) > 30 {
		return fmt.Errorf("invalid first name")
	}

	if req.LastName != nil &&
		utf8.RuneCountInString(*req.LastName) > 30 {
		return fmt.Errorf("invalid last name")
	}

	if req.Age != nil && *req.Age <= 0 {
		return fmt.Errorf("invalid age")
	}

	if req.Gender != nil &&
		utf8.RuneCountInString(*req.Gender) != 1 {
		return fmt.Errorf("invalid gender")
	}

	if req.Address != nil &&
		utf8.RuneCountInString(*req.Address) > 64 {
		return fmt.Errorf("invalid address")
	}

	return nil
}
