package service

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/auth"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type BulkService struct {
	userStore *store.UserStore
	jobStore  *store.JobStore
}

func NewBulkService(userStore *store.UserStore, jobStore *store.JobStore) *BulkService {
	return &BulkService{userStore: userStore, jobStore: jobStore}
}

type importRow struct {
	Email       string `json:"email"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	TenantID    string `json:"tenant_id"`
	Roles       string `json:"roles,omitempty"`
}

type validationError struct {
	Row   int    `json:"row"`
	Field string `json:"field"`
	Error string `json:"error"`
}

type dryRunResult struct {
	Total     int               `json:"total"`
	Valid     int               `json:"valid"`
	Invalid   int               `json:"invalid"`
	Errors    []validationError `json:"errors"`
}

func (s *BulkService) ImportUsers(ctx context.Context, data []byte, dryRun bool) (*model.AsyncJob, error) {
	rows, err := parseInput(data)
	if err != nil {
		return nil, fmt.Errorf("parse input: %w", err)
	}

	var errors []validationError
	for i, row := range rows {
		rowNum := i + 1
		if row.Email == "" {
			errors = append(errors, validationError{Row: rowNum, Field: "email", Error: "email is required"})
		}
		if !strings.Contains(row.Email, "@") {
			errors = append(errors, validationError{Row: rowNum, Field: "email", Error: "invalid email format"})
		}
		// Same policy as every other password (length 8-72 bytes, upper,
		// lower, digit), not just a minimum length.
		if err := auth.ValidatePasswordStrength(row.Password); err != nil {
			errors = append(errors, validationError{Row: rowNum, Field: "password", Error: err.Error()})
		}
		if row.TenantID == "" {
			errors = append(errors, validationError{Row: rowNum, Field: "tenant_id", Error: "tenant_id is required"})
		} else {
			if _, err := uuid.Parse(row.TenantID); err != nil {
				errors = append(errors, validationError{Row: rowNum, Field: "tenant_id", Error: "invalid tenant_id UUID"})
			}
		}
	}

	if dryRun {
		result := dryRunResult{
			Total:   len(rows),
			Valid:   len(rows) - len(errors),
			Invalid: len(errors),
			Errors:  errors,
		}
		job := &model.AsyncJob{
			ID:        uuid.New(),
			Type:      "bulk_import_dry_run",
			Status:    "completed",
			Params:    map[string]interface{}{"total": len(rows)},
			CreatedAt: time.Now(),
		}
		resultBytes, _ := json.Marshal(result)
		json.Unmarshal(resultBytes, &job.Result)
		completedAt := time.Now()
		job.CompletedAt = &completedAt
		return job, nil
	}

	if len(errors) > 0 {
		return nil, fmt.Errorf("validation failed for %d rows", len(errors))
	}

	job := &model.AsyncJob{
		ID:        uuid.New(),
		Type:      "bulk_import",
		Status:    "pending",
		Params:    map[string]interface{}{"total": len(rows)},
		CreatedAt: time.Now(),
	}

	if err := s.jobStore.Create(ctx, job); err != nil {
		return nil, fmt.Errorf("create job: %w", err)
	}

	// Detached from the request's cancellation but not its scope: the
	// import keeps the platform scope AdminGuard granted (RLS design, 3a).
	go s.processImport(context.WithoutCancel(ctx), job.ID, rows)

	return job, nil
}

func (s *BulkService) processImport(ctx context.Context, jobID uuid.UUID, rows []importRow) {
	job, err := s.jobStore.Get(ctx, jobID)
	if err != nil {
		return
	}

	job.Status = "processing"
	_ = s.jobStore.Update(ctx, job)

	imported := 0
	var errs []string

	for i, row := range rows {
		tenantID, _ := uuid.Parse(row.TenantID)
		req := &model.CreateUserRequest{
			TenantID:    tenantID,
			Email:       row.Email,
			Password:    row.Password,
			DisplayName: row.DisplayName,
		}
		if _, err := s.userStore.Create(ctx, req); err != nil {
			errs = append(errs, fmt.Sprintf("row %d: %v", i+1, err))
			continue
		}
		imported++
	}

	now := time.Now()
	job.Status = "completed"
	job.Result = map[string]interface{}{
		"imported": imported,
		"failed":   len(errs),
	}
	if len(errs) > 0 {
		job.ErrorMessage = strings.Join(errs, "; ")
	}
	job.CompletedAt = &now
	_ = s.jobStore.Update(ctx, job)
}

func (s *BulkService) GetJob(ctx context.Context, id uuid.UUID) (*model.AsyncJob, error) {
	return s.jobStore.Get(ctx, id)
}

func parseInput(data []byte) ([]importRow, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("empty input")
	}

	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil, fmt.Errorf("empty input")
	}

	if trimmed[0] == '{' || trimmed[0] == '[' {
		var rows []importRow
		if err := json.Unmarshal(data, &rows); err != nil {
			return nil, fmt.Errorf("parse JSON: %w", err)
		}
		return rows, nil
	}

	reader := csv.NewReader(strings.NewReader(trimmed))
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("parse CSV: %w", err)
	}

	if len(records) < 2 {
		return nil, fmt.Errorf("CSV must have a header row and at least one data row")
	}

	header := make(map[string]int)
	for i, h := range records[0] {
		header[strings.TrimSpace(h)] = i
	}

	required := []string{"email", "password", "tenant_id"}
	for _, r := range required {
		if _, ok := header[r]; !ok {
			return nil, fmt.Errorf("CSV missing required column: %s", r)
		}
	}

	var rows []importRow
	for i := 1; i < len(records); i++ {
		row := importRow{
			Email:       getCSVField(records[i], header, "email"),
			Password:    getCSVField(records[i], header, "password"),
			DisplayName: getCSVField(records[i], header, "display_name"),
			TenantID:    getCSVField(records[i], header, "tenant_id"),
			Roles:       getCSVField(records[i], header, "roles"),
		}
		rows = append(rows, row)
	}

	return rows, nil
}

func getCSVField(record []string, header map[string]int, field string) string {
	idx, ok := header[field]
	if !ok || idx >= len(record) {
		return ""
	}
	return strings.TrimSpace(record[idx])
}
