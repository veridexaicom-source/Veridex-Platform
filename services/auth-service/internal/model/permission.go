package model

import (
	"time"

	"github.com/google/uuid"
)

type Permission struct {
	ID           uuid.UUID `json:"id"`
	TenantID     uuid.UUID `json:"tenant_id"`
	ResourceType string    `json:"resource_type"`
	Action       string    `json:"action"`
	Name         string    `json:"name"`
	Description  string    `json:"description"`
	Granted      bool      `json:"granted"`
	CreatedAt    time.Time `json:"created_at"`
}

type CreatePermissionRequest struct {
	ResourceType string `json:"resource_type" validate:"required"`
	Action       string `json:"action" validate:"required"`
	Name         string `json:"name" validate:"required"`
}
