package model

import (
	"time"

	"github.com/google/uuid"
)

type AsyncJob struct {
	ID           uuid.UUID              `json:"id"`
	Type         string                 `json:"type"`
	Status       string                 `json:"status"`
	Params       map[string]interface{} `json:"params"`
	Result       map[string]interface{} `json:"result,omitempty"`
	ErrorMessage string                 `json:"error_message,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	CompletedAt  *time.Time             `json:"completed_at,omitempty"`
}
