package service

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/store"
)

type DSARService struct {
	userStore    *store.UserStore
	sessionStore *store.SessionStore
	auditStore   *store.AuditStore
	apiKeyStore  *store.APIKeyStore
}

func NewDSARService(
	userStore *store.UserStore,
	sessionStore *store.SessionStore,
	auditStore *store.AuditStore,
	apiKeyStore *store.APIKeyStore,
) *DSARService {
	return &DSARService{
		userStore:    userStore,
		sessionStore: sessionStore,
		auditStore:   auditStore,
		apiKeyStore:  apiKeyStore,
	}
}

func (s *DSARService) AccessExport(ctx context.Context, userID uuid.UUID) (*model.DSARResult, error) {
	user, err := s.userStore.Get(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user: %w", err)
	}

	sessions, err := s.sessionStore.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list sessions: %w", err)
	}

	apiKeys, err := s.apiKeyStore.List(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("list api keys: %w", err)
	}

	auditQuery := model.AuditQuery{
		UserID: &userID,
		Limit:  1000,
	}
	auditEntries, _, err := s.auditStore.Query(ctx, auditQuery)
	if err != nil {
		return nil, fmt.Errorf("query audit log: %w", err)
	}

	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	writeJSONToZip(zw, "user.json", user)
	writeJSONToZip(zw, "sessions.json", sessions)
	writeJSONToZip(zw, "api_keys.json", apiKeys)
	writeJSONToZip(zw, "audit_log.json", auditEntries)

	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("close zip: %w", err)
	}

	return &model.DSARResult{
		Filename:    fmt.Sprintf("user-data-%s.zip", userID.String()),
		ContentType: "application/zip",
		Data:        buf.Bytes(),
	}, nil
}

func (s *DSARService) Erase(ctx context.Context, userID uuid.UUID) error {
	data := map[string]interface{}{}
	if err := s.userStore.Anonymize(ctx, userID, data); err != nil {
		return fmt.Errorf("anonymize user: %w", err)
	}

	_, _ = s.sessionStore.RevokeAllByUser(ctx, userID)

	return nil
}

func (s *DSARService) SetClearance(ctx context.Context, userID uuid.UUID, level int) error {
	if level < 0 || level > 4 {
		return fmt.Errorf("clearance level must be between 0 and 4")
	}

	_, err := s.userStore.Get(ctx, userID)
	if err != nil {
		return fmt.Errorf("get user: %w", err)
	}

	_, err = s.userStore.Update(ctx, userID, &model.UpdateUserRequest{
		PIIClearance: &level,
	})
	if err != nil {
		return fmt.Errorf("update user clearance: %w", err)
	}

	return nil
}

func writeJSONToZip(zw *zip.Writer, name string, v interface{}) {
	fw, err := zw.Create(name)
	if err != nil {
		return
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return
	}
	fw.Write(data)
}
