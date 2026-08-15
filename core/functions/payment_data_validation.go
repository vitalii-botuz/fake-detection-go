package functions

import (
	"fmt"
	"regexp"
	"strings"
)

var cardExpirationMonthPattern = regexp.MustCompile(`^(0[1-9]|1[0-2])$`)
var cardExpirationYearPattern = regexp.MustCompile(`^[0-9]{2}$`)

func PaymentDataValidation(
	amount any,
	currency any,
	description any,
	card any,
	cardExpMonth any,
	cardExpYear any,
) error {

	// amount
	amountValue, ok := amount.(float64)
	if !ok || amountValue <= 0 {
		return fmt.Errorf("invalid amount")
	}

	// currency
	currencyValue, ok := currency.(string)
	if !ok || len(currencyValue) != 3 {
		return fmt.Errorf(
			"invalid currency: currency must be exactly 3 characters long",
		)
	}

	// description
	descriptionValue, ok := description.(string)
	if !ok || strings.TrimSpace(descriptionValue) == "" {
		return fmt.Errorf(
			"invalid description: description cannot be empty",
		)
	}

	// card
	cardValue, ok := card.(string)
	if !ok || !ValidateCardNumber(cardValue) {
		return fmt.Errorf(
			"invalid card number: card number must be a valid credit card number",
		)
	}

	// expiration month
	cardExpMonthValue, ok := cardExpMonth.(string)
	if !ok || !cardExpirationMonthPattern.MatchString(cardExpMonthValue) {
		return fmt.Errorf(
			"invalid card expiration month: must be in 'MM' format (01-12)",
		)
	}

	// expiration year
	cardExpYearValue, ok := cardExpYear.(string)
	if !ok || !cardExpirationYearPattern.MatchString(cardExpYearValue) {
		return fmt.Errorf(
			"invalid card expiration year: must be in 'YY' format",
		)
	}

	return nil
}

func ValidateCardNumber(cardNumber string) bool {
	cardNumber = strings.ReplaceAll(cardNumber, " ", "")
	cardNumber = strings.ReplaceAll(cardNumber, "-", "")

	if len(cardNumber) < 12 || len(cardNumber) > 19 {
		return false
	}

	for _, char := range cardNumber {
		if char < '0' || char > '9' {
			return false
		}
	}

	sum := 0
	double := false

	for i := len(cardNumber) - 1; i >= 0; i-- {
		digit := int(cardNumber[i] - '0')

		if double {
			digit *= 2

			if digit > 9 {
				digit -= 9
			}
		}

		sum += digit
		double = !double
	}

	return sum%10 == 0
}
