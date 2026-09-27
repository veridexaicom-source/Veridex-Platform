package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

type LLMProviderStore struct {
	pool *pgxpool.Pool
}

func NewLLMProviderStore(pool *pgxpool.Pool) *LLMProviderStore {
	return &LLMProviderStore{pool: pool}
}

func (s *LLMProviderStore) Create(ctx context.Context, m *model.LLMProviderModel) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO llm_provider_models (id, provider_type, model_id, display_name, litellm_model_id, added_by, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		m.ID, m.ProviderType, m.ModelID, m.DisplayName, m.LiteLLMModelID, m.AddedBy, m.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("failed to create llm provider model: %w", err)
	}
	return nil
}

func (s *LLMProviderStore) List(ctx context.Context) ([]model.LLMProviderModel, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, provider_type, model_id, display_name, litellm_model_id, added_by, created_at
		 FROM llm_provider_models ORDER BY created_at DESC`,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list llm provider models: %w", err)
	}
	defer rows.Close()

	var out []model.LLMProviderModel
	for rows.Next() {
		var m model.LLMProviderModel
		if err := rows.Scan(&m.ID, &m.ProviderType, &m.ModelID, &m.DisplayName, &m.LiteLLMModelID, &m.AddedBy, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan llm provider model: %w", err)
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate llm provider models: %w", err)
	}
	return out, nil
}

// GetLiteLLMModelID resolves the row's litellm_model_id so Delete can tell
// rag-orchestrator which LiteLLM-side model to remove.
func (s *LLMProviderStore) GetLiteLLMModelID(ctx context.Context, id uuid.UUID) (string, error) {
	var litellmModelID string
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT litellm_model_id FROM llm_provider_models WHERE id = $1`, id,
	).Scan(&litellmModelID)
	if err != nil {
		return "", fmt.Errorf("failed to get llm provider model: %w", err)
	}
	return litellmModelID, nil
}

func (s *LLMProviderStore) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx, `DELETE FROM llm_provider_models WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete llm provider model: %w", err)
	}
	return nil
}
