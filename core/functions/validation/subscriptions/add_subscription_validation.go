package subscriptions

import (
	"fmt"
	"time"
)

func ValidateAddSubscription(
	startDate time.Time,
	endDate time.Time,
) error {

	if startDate.IsZero() {
		return fmt.Errorf("invalid start date")
	}

	if endDate.IsZero() {
		return fmt.Errorf("invalid end date")
	}

	return nil
}
