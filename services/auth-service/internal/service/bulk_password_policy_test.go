package service_test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/caribrefresh-source/veridex-platform/services/auth-service/internal/service"
)

// Bulk import used to check only length >= 8, so admins could load
// "password" or "12345678" for every user.
func TestBulkImport_EnforcesPasswordPolicy(t *testing.T) {
	tenant := uuid.NewString()
	rows := []map[string]string{
		{"email": "ok@example.com", "password": "Str0ng-Enough", "tenant_id": tenant},
		{"email": "a@example.com", "password": "password", "tenant_id": tenant},
		{"email": "b@example.com", "password": "12345678", "tenant_id": tenant},
		{"email": "c@example.com", "password": "Aa1" + strings.Repeat("x", 70), "tenant_id": tenant},
	}
	data, _ := json.Marshal(rows)
	job, err := service.NewBulkService(nil, nil).ImportUsers(context.Background(), data, true)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Valid   int `json:"valid"`
		Invalid int `json:"invalid"`
	}
	b, _ := json.Marshal(job.Result)
	json.Unmarshal(b, &result)
	if result.Valid != 1 || result.Invalid != 3 {
		t.Fatalf("valid=%d invalid=%d, want 1 valid and 3 rejected (no upper/digit, digits only, >72 bytes)", result.Valid, result.Invalid)
	}
}
