package models

import "time"

type Subscription struct {
	ID        int       `json:"id"`
	UserID    int       `json:"user_id"`
	StartDate time.Time `json:"start_date"`
	EndDate   time.Time `json:"end_date"`
}
