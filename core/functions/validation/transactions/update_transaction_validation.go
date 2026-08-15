package transactions

import (
	"fmt"
	"strings"

	"FakeDetectionGo/core/functions"
)

func ValidateUpdateTransaction(
	orderID *int,
	amount *float64,
	currency *string,
	status *string,
	description *string,
	card *string,
) error {
	if orderID != nil && *orderID <= 0 {
		return fmt.Errorf("invalid order ID")
	}

	if amount != nil && *amount <= 0 {
		return fmt.Errorf("invalid amount")
	}

	if currency != nil && len(*currency) != 3 {
		return fmt.Errorf("invalid currency")
	}

	if status != nil && strings.TrimSpace(*status) == "" {
		return fmt.Errorf("invalid status")
	}

	if description != nil && strings.TrimSpace(*description) == "" {
		return fmt.Errorf("invalid description")
	}

	if card != nil && !functions.ValidateCardNumber(*card) {
		return fmt.Errorf(
			"invalid card number: card number must be a valid credit card number",
		)
	}

	return nil
}
