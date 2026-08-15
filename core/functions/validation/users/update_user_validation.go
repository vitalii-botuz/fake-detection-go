package users

import (
	"fmt"
	"unicode/utf8"
)

func ValidateUpdateUser(
	username string,
	password string,
	status string,
	firstName string,
	lastName string,
	age int,
	gender string,
	address string,
) error {

	if username != "" &&
		utf8.RuneCountInString(username) > 64 {
		return fmt.Errorf("invalid username")
	}

	if password != "" &&
		utf8.RuneCountInString(password) > 64 {
		return fmt.Errorf("invalid password")
	}

	if status != "" &&
		utf8.RuneCountInString(status) > 5 {
		return fmt.Errorf("invalid status")
	}

	if firstName != "" &&
		utf8.RuneCountInString(firstName) > 30 {
		return fmt.Errorf("invalid first name")
	}

	if lastName != "" &&
		utf8.RuneCountInString(lastName) > 30 {
		return fmt.Errorf("invalid last name")
	}

	if age != 0 && age <= 0 {
		return fmt.Errorf("invalid age")
	}

	if gender != "" &&
		utf8.RuneCountInString(gender) != 1 {
		return fmt.Errorf("invalid gender")
	}

	if address != "" &&
		utf8.RuneCountInString(address) > 64 {
		return fmt.Errorf("invalid address")
	}

	return nil
}
