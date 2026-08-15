package subscriptions

import (
	"fmt"
	"time"
)

func ValidateUpdateSubscription(
	startDate *time.Time,
	endDate *time.Time,
) error {

	if startDate != nil && startDate.IsZero() {
		return fmt.Errorf("invalid start date")
	}

	if endDate != nil && endDate.IsZero() {
		return fmt.Errorf("invalid end date")
	}

	return nil
}
