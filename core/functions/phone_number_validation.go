package functions

import "regexp"

var phonePattern = regexp.MustCompile(
	`^\d{10}$`,
)

func ValidatePhoneNumber(phoneNumber string) bool {
	return phonePattern.MatchString(phoneNumber)
}
