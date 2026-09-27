package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

type DepartmentStore struct {
	pool *pgxpool.Pool
}

func NewDepartmentStore(pool *pgxpool.Pool) *DepartmentStore {
	return &DepartmentStore{pool: pool}
}

func (s *DepartmentStore) Create(ctx context.Context, tenantID uuid.UUID, req *model.CreateDepartmentRequest) (*model.Department, error) {
	id := uuid.New()
	now := time.Now()

	dept := &model.Department{
		ID:        id,
		TenantID:  tenantID,
		Name:      req.Name,
		ParentID:  req.ParentID,
		CreatedAt: now,
		UpdatedAt: now,
	}

	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO departments (id, tenant_id, name, parent_id, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		dept.ID, dept.TenantID, dept.Name, dept.ParentID, dept.CreatedAt, dept.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create department: %w", err)
	}

	return dept, nil
}

func (s *DepartmentStore) Get(ctx context.Context, id uuid.UUID) (*model.Department, error) {
	var d model.Department
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, name, parent_id, created_at, updated_at
		 FROM departments WHERE id = $1`, id,
	).Scan(&d.ID, &d.TenantID, &d.Name, &d.ParentID, &d.CreatedAt, &d.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("department not found")
		}
		return nil, fmt.Errorf("failed to get department: %w", err)
	}
	return &d, nil
}

func (s *DepartmentStore) GetByTenant(ctx context.Context, tenantID uuid.UUID) ([]model.Department, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, tenant_id, name, parent_id, created_at, updated_at
		 FROM departments WHERE tenant_id = $1 ORDER BY name`, tenantID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get departments by tenant: %w", err)
	}
	defer rows.Close()

	var departments []model.Department
	for rows.Next() {
		var d model.Department
		err := rows.Scan(&d.ID, &d.TenantID, &d.Name, &d.ParentID, &d.CreatedAt, &d.UpdatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan department: %w", err)
		}
		departments = append(departments, d)
	}

	return departments, nil
}

func (s *DepartmentStore) List(ctx context.Context, tenantID uuid.UUID) ([]model.Department, error) {
	return s.GetByTenant(ctx, tenantID)
}

func (s *DepartmentStore) Update(ctx context.Context, id uuid.UUID, req *model.UpdateDepartmentRequest) (*model.Department, error) {
	query := "UPDATE departments SET updated_at = NOW()"
	args := []interface{}{}
	argIdx := 1

	if req.Name != nil {
		query += fmt.Sprintf(", name = $%d", argIdx)
		args = append(args, *req.Name)
		argIdx++
	}
	if req.ParentID != nil {
		query += fmt.Sprintf(", parent_id = $%d", argIdx)
		args = append(args, *req.ParentID)
		argIdx++
	}

	query += fmt.Sprintf(" WHERE id = $%d", argIdx)
	args = append(args, id)

	_, err := db(ctx, s.pool).Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update department: %w", err)
	}

	return s.Get(ctx, id)
}

func (s *DepartmentStore) Delete(ctx context.Context, id uuid.UUID) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE users SET department_id = NULL WHERE department_id = $1`, id,
	)
	if err != nil {
		return fmt.Errorf("failed to reassign users before department deletion: %w", err)
	}

	_, err = db(ctx, s.pool).Exec(ctx,
		`DELETE FROM departments WHERE id = $1`, id,
	)
	if err != nil {
		return fmt.Errorf("failed to delete department: %w", err)
	}

	return nil
}
