package model

import (
	"time"

	"github.com/google/uuid"
)

type UserSession struct {
	ID          uuid.UUID  `json:"id"`
	UserID      uuid.UUID  `json:"user_id"`
	RefreshHash string     `json:"-"`
	DeviceInfo  string     `json:"device_info,omitempty"`
	IPAddress   string     `json:"ip_address,omitempty"`
	ExpiresAt   time.Time  `json:"expires_at"`
	CreatedAt   time.Time  `json:"created_at"`
}
