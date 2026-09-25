package model

import (

	"github.com/google/uuid"
)

type RBACCheckRequest struct {
	UserID       uuid.UUID `json:"user_id" validate:"required"`
	ResourceType string    `json:"resource_type" validate:"required"`
	Action       string    `json:"action" validate:"required"`
	ResourceID   string    `json:"resource_id,omitempty"`
	TenantID     uuid.UUID `json:"tenant_id,omitempty"`
}

type RBACCheckResponse struct {
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason,omitempty"`
}

type UserRole struct {
	UserID uuid.UUID `json:"user_id"`
	RoleID uuid.UUID `json:"role_id"`
	Role   Role      `json:"role"`
}

type UserPermission struct {
	UserID     uuid.UUID  `json:"user_id"`
	Permission Permission `json:"permission"`
	Granted    bool       `json:"granted"`
}
