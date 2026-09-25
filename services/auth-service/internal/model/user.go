package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID              uuid.UUID  `json:"id"`
	TenantID        uuid.UUID  `json:"tenant_id"`
	Email           string     `json:"email"`
	PasswordHash    string     `json:"-"`
	DisplayName     string     `json:"display_name"`
	Status          string     `json:"status"`
	DepartmentID    *uuid.UUID `json:"department_id,omitempty"`
	PIIClearance    int        `json:"pii_clearance"`
	Preferences     JSONB      `json:"preferences"`
	AnonymizedAt    *time.Time `json:"anonymized_at,omitempty"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at,omitempty"`
}

type UserProfile struct {
	ID           uuid.UUID  `json:"id"`
	Email        string     `json:"email"`
	DisplayName  string     `json:"display_name"`
	DepartmentID *uuid.UUID `json:"department_id,omitempty"`
	Preferences  JSONB      `json:"preferences"`
	Timezone     string     `json:"timezone,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
}

type CreateUserRequest struct {
	TenantID     uuid.UUID   `json:"tenant_id" validate:"required"`
	Email        string      `json:"email" validate:"required,email"`
	Password     string      `json:"password" validate:"required,min=8"`
	DisplayName  string      `json:"display_name"`
	// Status defaults to "active" in UserStore.Create when empty. Set to
	// "invited" by TenantAdminHandler.InviteUser only.
	Status       string      `json:"status,omitempty"`
	DepartmentID *uuid.UUID  `json:"department_id,omitempty"`
	Roles        []uuid.UUID `json:"roles,omitempty"`
}

type UpdateUserRequest struct {
	DisplayName  *string    `json:"display_name,omitempty"`
	Email        *string    `json:"email,omitempty"`
	Status       *string    `json:"status,omitempty"`
	DepartmentID *uuid.UUID `json:"department_id,omitempty"`
	PIIClearance *int       `json:"pii_clearance,omitempty"`
	Roles        []uuid.UUID `json:"roles,omitempty"`
}

// UpdateProfileRequest is what a user may change about themselves.
//
// Deliberately its own type rather than a reuse of UpdateUserRequest with the
// privileged fields nilled out. UpdateUserRequest carries status,
// department_id, pii_clearance, email and roles; PUT /v1/user/profile passed
// it straight through to the store, so any authenticated user could raise
// their own pii_clearance -- which token_service stamps into the JWT and
// forward_auth propagates as X-PII-Clearance to every downstream service.
// The same request could also flip their own status or department.
//
// The tenant-admin path already nils PIIClearance and Roles, so the hazard was
// understood; the self-service path simply never got the same treatment. A
// list of fields to nil is the wrong shape for that: it must be updated every
// time UpdateUserRequest grows a field, and forgetting is silent. A separate
// struct cannot leak a field it does not have.
type UpdateProfileRequest struct {
	DisplayName *string `json:"display_name,omitempty"`
	// Free-form per-user UI state (D3G-29): theme, view mode, density, sort.
	// Server-side so preferences follow the user across devices and sessions.
	Preferences JSONB `json:"preferences,omitempty"`
}

type AssignUserRoleRequest struct {
	RoleID uuid.UUID `json:"role_id" validate:"required"`
}

type UserFilter struct {
	TenantID     *uuid.UUID `json:"tenant_id,omitempty"`
	Status       string     `json:"status,omitempty"`
	Search       string     `json:"search,omitempty"`
	DepartmentID *uuid.UUID `json:"department_id,omitempty"`
	Cursor       string     `json:"cursor,omitempty"`
	Limit        int        `json:"limit,omitempty"`
}
