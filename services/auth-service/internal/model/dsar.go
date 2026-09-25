package model

import (
	"github.com/google/uuid"
)

type DSARRequest struct {
	UserID uuid.UUID `json:"user_id" validate:"required"`
}

type DSARResult struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Data        []byte `json:"data"`
}

type ClearanceRequest struct {
	UserID uuid.UUID `json:"user_id" validate:"required"`
	Level  int       `json:"level" validate:"min=0,max=4"`
}
