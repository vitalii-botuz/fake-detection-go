package transactions

import (
	"fmt"
	"strings"

	"FakeDetectionGo/core/functions"
)

func ValidateAddTransaction(
	userID any,
	orderID any,
	amount any,
	currency any,
	status any,
	description any,
	card any,
) error {

	userIDValue, ok := userID.(float64)
	if !ok || userIDValue <= 0 {
		return fmt.Errorf("invalid user ID")
	}

	orderIDValue, ok := orderID.(float64)
	if !ok || orderIDValue <= 0 {
		return fmt.Errorf("invalid order ID")
	}

	amountValue, ok := amount.(float64)
	if !ok || amountValue <= 0 {
		return fmt.Errorf("invalid amount")
	}

	currencyValue, ok := currency.(string)
	if !ok || len(currencyValue) != 3 {
		return fmt.Errorf("invalid currency")
	}

	statusValue, ok := status.(string)
	if !ok || strings.TrimSpace(statusValue) == "" {
		return fmt.Errorf("invalid status")
	}

	descriptionValue, ok := description.(string)
	if !ok || strings.TrimSpace(descriptionValue) == "" {
		return fmt.Errorf("invalid description")
	}

	cardValue, ok := card.(string)
	if !ok || !functions.ValidateCardNumber(cardValue) {
		return fmt.Errorf(
			"invalid card number: card number must be a valid credit card number",
		)
	}

	return nil
}
