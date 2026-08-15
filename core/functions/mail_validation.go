package functions

import "regexp"

var emailPattern = regexp.MustCompile(
	`^[^\s@]+@[^\s@]+\.[^\s@]+$`,
)

func ValidateEmail(email string) bool {
	return emailPattern.MatchString(email)
}
