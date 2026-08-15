package models

import (
	"time"

	"github.com/google/uuid"
)

type RefreshToken struct {
	ID        int64
	UserID    int
	TokenHash string
	FamilyID  uuid.UUID
	ExpiresAt time.Time
	CreatedAt time.Time
	RevokedAt *time.Time
}
