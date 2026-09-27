package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

type JobStore struct {
	pool *pgxpool.Pool
}

func NewJobStore(pool *pgxpool.Pool) *JobStore {
	return &JobStore{pool: pool}
}

func (s *JobStore) Create(ctx context.Context, job *model.AsyncJob) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO async_jobs (id, type, status, params, result, error_message, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, NOW())`,
		job.ID, job.Type, job.Status, job.Params, job.Result, job.ErrorMessage,
	)
	if err != nil {
		return fmt.Errorf("failed to create job: %w", err)
	}
	return nil
}

func (s *JobStore) Get(ctx context.Context, id uuid.UUID) (*model.AsyncJob, error) {
	var job model.AsyncJob
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, type, status, params, result, error_message, created_at, completed_at
		 FROM async_jobs WHERE id = $1`, id,
	).Scan(&job.ID, &job.Type, &job.Status, &job.Params, &job.Result, &job.ErrorMessage, &job.CreatedAt, &job.CompletedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("job not found")
		}
		return nil, fmt.Errorf("failed to get job: %w", err)
	}
	return &job, nil
}

func (s *JobStore) Update(ctx context.Context, job *model.AsyncJob) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE async_jobs SET status = $1, result = $2, error_message = $3, completed_at = $4
		 WHERE id = $5`,
		job.Status, job.Result, job.ErrorMessage, job.CompletedAt, job.ID,
	)
	if err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}
	return nil
}
