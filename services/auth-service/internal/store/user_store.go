package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/veridexaicom-source/veridex-platform/services/auth-service/internal/model"
)

type UserStore struct {
	pool *pgxpool.Pool
}

func NewUserStore(pool *pgxpool.Pool) *UserStore {
	return &UserStore{pool: pool}
}

func (s *UserStore) Create(ctx context.Context, req *model.CreateUserRequest) (*model.User, error) {
	id := uuid.New()
	now := time.Now()

	status := req.Status
	if status == "" {
		status = "active"
	}

	// Email addresses are treated as case-insensitive everywhere else in this
	// store (login, activation, SCIM/SSO provisioning all match on
	// LOWER(email)) -- storing the canonical lowercase form here keeps the
	// UNIQUE(tenant_id, email) constraint meaningful and avoids depending on
	// every caller to normalize input.
	user := &model.User{
		ID:           id,
		TenantID:     req.TenantID,
		Email:        strings.ToLower(strings.TrimSpace(req.Email)),
		DisplayName:  req.DisplayName,
		Status:       status,
		DepartmentID: req.DepartmentID,
		Preferences:  model.JSONB{},
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO users (id, tenant_id, email, password_hash, display_name, status, department_id, preferences, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		user.ID, user.TenantID, user.Email, req.Password, user.DisplayName, user.Status,
		user.DepartmentID, user.Preferences, user.CreatedAt, user.UpdatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return user, nil
}

func (s *UserStore) Get(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, email, password_hash, display_name, status, department_id,
		        pii_clearance, preferences, anonymized_at, created_at, updated_at, deleted_at
		 FROM users WHERE id = $1 AND deleted_at IS NULL`, id,
	).Scan(
		&user.ID, &user.TenantID, &user.Email, &user.PasswordHash, &user.DisplayName,
		&user.Status, &user.DepartmentID, &user.PIIClearance, &user.Preferences,
		&user.AnonymizedAt, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// The sentinel (same text as before), so callers can tell "no such
			// user" -- or one RLS hides -- from a database failure.
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	return &user, nil
}

func (s *UserStore) GetByEmail(ctx context.Context, tenantID uuid.UUID, email string) (*model.User, error) {
	var user model.User
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, email, password_hash, display_name, status, department_id,
		        pii_clearance, preferences, anonymized_at, created_at, updated_at, deleted_at
		 FROM users WHERE tenant_id = $1 AND LOWER(email) = LOWER($2) AND deleted_at IS NULL`, tenantID, email,
	).Scan(
		&user.ID, &user.TenantID, &user.Email, &user.PasswordHash, &user.DisplayName,
		&user.Status, &user.DepartmentID, &user.PIIClearance, &user.Preferences,
		&user.AnonymizedAt, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	return &user, nil
}

// Note: email is only unique per-tenant (UNIQUE(tenant_id, email)), so
// across tenants this resolves ties by "oldest row wins" (ORDER BY
// created_at ASC). An admin-gated invite from one tenant can therefore
// permanently claim an address ahead of a later invite from a different
// tenant for the same email -- pre-existing property of this lookup,
// inherited by GetActivatableByEmailGlobal below, flagged by security
// review as worth a footnote rather than a fix (requires an already-
// privileged tenant-admin actor to trigger deliberately).
// ErrUserNotFound is returned by GetByEmailGlobal when no active user
// matches, so callers can tell "no such account" from a database failure.
var ErrUserNotFound = errors.New("user not found")

func (s *UserStore) GetByEmailGlobal(ctx context.Context, email string) (*model.User, error) {
	// Normalize like Create does (lower + trim), so " Me@x.com " finds the
	// account and matches the per-email limiter keys.
	email = strings.TrimSpace(email)
	var user model.User
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, email, password_hash, display_name, status, department_id,
		        pii_clearance, preferences, anonymized_at, created_at, updated_at, deleted_at
		 FROM users WHERE LOWER(email) = LOWER($1) AND deleted_at IS NULL AND status = 'active'
		 ORDER BY created_at ASC LIMIT 1`, email,
	).Scan(
		&user.ID, &user.TenantID, &user.Email, &user.PasswordHash, &user.DisplayName,
		&user.Status, &user.DepartmentID, &user.PIIClearance, &user.Preferences,
		&user.AnonymizedAt, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	return &user, nil
}

// GetActivatableByEmailGlobal is like GetByEmailGlobal but also matches
// 'invited' accounts -- an invited user must be able to request the
// password-reset link that doubles as their activation link, while
// suspended/inactive accounts must not (same enumeration-safe silent-miss
// behavior on no match).
func (s *UserStore) GetActivatableByEmailGlobal(ctx context.Context, email string) (*model.User, error) {
	// Normalize like Create does (lower + trim), so " Me@x.com " finds the
	// account and matches the per-email limiter keys.
	email = strings.TrimSpace(email)
	var user model.User
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, tenant_id, email, password_hash, display_name, status, department_id,
		        pii_clearance, preferences, anonymized_at, created_at, updated_at, deleted_at
		 FROM users WHERE LOWER(email) = LOWER($1) AND deleted_at IS NULL AND status IN ('active', 'invited')
		 ORDER BY created_at ASC LIMIT 1`, email,
	).Scan(
		&user.ID, &user.TenantID, &user.Email, &user.PasswordHash, &user.DisplayName,
		&user.Status, &user.DepartmentID, &user.PIIClearance, &user.Preferences,
		&user.AnonymizedAt, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("user not found")
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}
	return &user, nil
}

func (s *UserStore) List(ctx context.Context, filter model.UserFilter) ([]model.User, *model.Pagination, error) {
	query := `SELECT id, tenant_id, email, password_hash, display_name, status, department_id,
	                 pii_clearance, preferences, anonymized_at, created_at, updated_at, deleted_at
	          FROM users WHERE deleted_at IS NULL`
	args := []interface{}{}
	argIdx := 1

	if filter.TenantID != nil {
		query += fmt.Sprintf(" AND tenant_id = $%d", argIdx)
		args = append(args, *filter.TenantID)
		argIdx++
	}
	if filter.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, filter.Status)
		argIdx++
	}
	if filter.Search != "" {
		query += fmt.Sprintf(" AND (email ILIKE $%d OR display_name ILIKE $%d)", argIdx, argIdx)
		args = append(args, "%"+filter.Search+"%")
		argIdx++
	}
	if filter.DepartmentID != nil {
		query += fmt.Sprintf(" AND department_id = $%d", argIdx)
		args = append(args, *filter.DepartmentID)
		argIdx++
	}

	query += " ORDER BY created_at DESC"

	limit := 20
	if filter.Limit > 0 && filter.Limit <= 100 {
		limit = filter.Limit
	}
	query += fmt.Sprintf(" LIMIT $%d", argIdx)
	args = append(args, limit)
	argIdx++

	if filter.Cursor != "" {
		query += fmt.Sprintf(" AND created_at < $%d", argIdx)
		args = append(args, filter.Cursor)
	}

	rows, err := db(ctx, s.pool).Query(ctx, query, args...)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []model.User
	for rows.Next() {
		var u model.User
		err := rows.Scan(
			&u.ID, &u.TenantID, &u.Email, &u.PasswordHash, &u.DisplayName,
			&u.Status, &u.DepartmentID, &u.PIIClearance, &u.Preferences,
			&u.AnonymizedAt, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt,
		)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to scan user: %w", err)
		}
		users = append(users, u)
	}

	hasMore := len(users) == limit

	var nextCursor string
	if hasMore && len(users) > 0 {
		nextCursor = users[len(users)-1].CreatedAt.Format(time.RFC3339Nano)
	}

	return users, &model.Pagination{
		NextCursor: nextCursor,
		HasMore:    hasMore,
		Limit:      limit,
	}, nil
}

func (s *UserStore) Update(ctx context.Context, id uuid.UUID, req *model.UpdateUserRequest) (*model.User, error) {
	query := "UPDATE users SET updated_at = NOW()"
	args := []interface{}{}
	argIdx := 1

	if req.DisplayName != nil {
		query += fmt.Sprintf(", display_name = $%d", argIdx)
		args = append(args, *req.DisplayName)
		argIdx++
	}
	if req.Email != nil {
		query += fmt.Sprintf(", email = $%d", argIdx)
		args = append(args, strings.ToLower(strings.TrimSpace(*req.Email)))
		argIdx++
	}
	if req.Status != nil {
		query += fmt.Sprintf(", status = $%d", argIdx)
		args = append(args, *req.Status)
		argIdx++
	}
	if req.DepartmentID != nil {
		query += fmt.Sprintf(", department_id = $%d", argIdx)
		args = append(args, *req.DepartmentID)
		argIdx++
	}
	if req.PIIClearance != nil {
		query += fmt.Sprintf(", pii_clearance = $%d", argIdx)
		args = append(args, *req.PIIClearance)
		argIdx++
	}

	query += fmt.Sprintf(" WHERE id = $%d AND deleted_at IS NULL", argIdx)
	args = append(args, id)

	_, err := db(ctx, s.pool).Exec(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	return s.Get(ctx, id)
}

// UpdateProfile writes only the columns a user may change about themselves.
//
// Separate from Update rather than a flag on it: Update builds its SET clause
// from whichever fields the request carries, so sharing it would mean the
// self-service path's safety depended on the caller having cleared the
// privileged ones. Here the SQL itself can only reach display_name and
// preferences, so no caller can widen it by accident.
func (s *UserStore) UpdateProfile(ctx context.Context, id uuid.UUID, req *model.UpdateProfileRequest) (*model.User, error) {
	query := "UPDATE users SET updated_at = NOW()"
	args := []interface{}{}
	argIdx := 1

	if req.DisplayName != nil {
		query += fmt.Sprintf(", display_name = $%d", argIdx)
		args = append(args, *req.DisplayName)
		argIdx++
	}
	if req.Preferences != nil {
		query += fmt.Sprintf(", preferences = $%d", argIdx)
		args = append(args, req.Preferences)
		argIdx++
	}

	query += fmt.Sprintf(" WHERE id = $%d AND deleted_at IS NULL", argIdx)
	args = append(args, id)

	if _, err := db(ctx, s.pool).Exec(ctx, query, args...); err != nil {
		return nil, fmt.Errorf("failed to update profile: %w", err)
	}
	return s.Get(ctx, id)
}

func (s *UserStore) UpdatePassword(ctx context.Context, id uuid.UUID, passwordHash string) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE users SET password_hash = $1, updated_at = NOW() WHERE id = $2 AND deleted_at IS NULL`,
		passwordHash, id,
	)
	if err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}
	return nil
}

func (s *UserStore) SoftDelete(ctx context.Context, id uuid.UUID) error {
	now := time.Now()
	_, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE users SET deleted_at = $1, updated_at = $1 WHERE id = $2 AND deleted_at IS NULL`,
		now, id,
	)
	if err != nil {
		return fmt.Errorf("failed to soft delete user: %w", err)
	}
	return nil
}

func (s *UserStore) Anonymize(ctx context.Context, id uuid.UUID, data map[string]interface{}) error {
	now := time.Now()
	_, err := db(ctx, s.pool).Exec(ctx,
		`UPDATE users SET email = $1, display_name = $2, password_hash = $3,
		         anonymized_at = $4, updated_at = $4
		 WHERE id = $5 AND deleted_at IS NULL`,
		fmt.Sprintf("anon-%s@deleted.local", id.String()),
		"Anonymized User",
		"",
		now,
		id,
	)
	if err != nil {
		return fmt.Errorf("failed to anonymize user: %w", err)
	}
	return nil
}

// DirectoryEntry is the minimal, non-sensitive projection of a user returned
// by ResolveDirectory. Deliberately narrow: no password hash, no PII
// clearance, no preferences, no department. Phase 16.2/D293.
type DirectoryEntry struct {
	UserID      uuid.UUID `json:"user_id"`
	DisplayName string    `json:"display_name"`
	Email       string    `json:"email"`
	Status      string    `json:"status"`
	Deleted     bool      `json:"deleted"`
}

// ResolveDirectory maps user IDs to display names within a single tenant.
// Phase 16.2/D293: exists so an ordinary member can render "owned by Maya
// Chen" instead of a raw UUID, which /v1/tenant/users cannot serve because it
// is tenant-admin gated.
//
// Resolve-only, never enumerate. The caller must already hold the UUIDs; there
// is no wildcard, no prefix search, and no "list everyone" mode. That is the
// property that makes this safe to expose to ordinary members: possessing a
// user ID already implies having seen a resource that referenced it. A listing
// endpoint would be a different decision with a different threat model.
//
// tenantID is always the caller's JWT tenant (never a client-supplied value --
// see the handler), and it is applied in SQL rather than filtered in Go, so a
// foreign ID returns no row instead of a redacted one.
//
// Soft-deleted users ARE returned, with Deleted=true, unlike Get/GetByEmail
// above which filter them out. A departed user who still owns documents must
// keep rendering as a name; dropping them would silently turn historical
// attribution into "unknown" precisely where an audit trail matters most.
//
// Anonymized users need no special handling here, and that is a property of
// Anonymize() rather than an oversight: it overwrites email and display_name
// in place ("Anonymized User" / anon-<id>@deleted.local), so an anonymized row
// holds no PII to leak. If Anonymize() ever becomes flag-only, this query must
// gain an explicit anonymized_at branch.
func (s *UserStore) ResolveDirectory(ctx context.Context, tenantID uuid.UUID, ids []uuid.UUID) ([]DirectoryEntry, error) {
	if len(ids) == 0 {
		return []DirectoryEntry{}, nil
	}
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, display_name, email, status, (deleted_at IS NOT NULL) AS deleted
		 FROM users
		 WHERE tenant_id = $1 AND id = ANY($2::uuid[])`,
		tenantID, ids,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve directory entries: %w", err)
	}
	defer rows.Close()

	out := make([]DirectoryEntry, 0, len(ids))
	for rows.Next() {
		var e DirectoryEntry
		if err := rows.Scan(&e.UserID, &e.DisplayName, &e.Email, &e.Status, &e.Deleted); err != nil {
			return nil, fmt.Errorf("failed to scan directory entry: %w", err)
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// PrincipalRef identifies one ACL principal to validate. Type is USER, GROUP
// or ROLE; Key is a UUID string for USER/GROUP and a role NAME for ROLE,
// matching how document_acl_grants stores principal_key in file-manager.
type PrincipalRef struct {
	Type string `json:"type"`
	Key  string `json:"key"`
}

const (
	PrincipalReasonEligible    = "eligible"
	PrincipalReasonNotMember   = "not_a_member"
	PrincipalReasonDeactivated = "deactivated"
	PrincipalReasonInvalid     = "invalid"
)

type PrincipalValidationResult struct {
	Valid  bool   `json:"valid"`
	Reason string `json:"reason"`
}

// ValidatePrincipals reports which of the given principals actually exist in
// the given tenant. Phase: cross-service principal validation.
//
// Why this lives in auth-service: users, groups and roles are auth-service's
// tables, in auth-service's database (authdb). file-manager -- which is what
// needs the answer, when replacing a document ACL -- runs against a different
// Postgres instance entirely (dipdb) and cannot see them. It previously tried
// to validate them with local SQL against relations that do not exist there,
// which could never succeed; this endpoint is the fix, and identity questions
// belonging to the identity service is the reason it is shaped this way
// rather than by replicating these tables.
//
// Semantics are preserved exactly from that original (broken) SQL, so the fix
// changes reachability without quietly changing the rules:
//   - USER  -> must exist in the tenant, status='active', not soft-deleted.
//   - GROUP -> must exist in the tenant.
//   - ROLE  -> must exist in the tenant, matched case-insensitively by name.
//
// Returns one result per input, in input order, so a caller can name exactly
// which principal was rejected. Unknown Type values are returned invalid
// rather than erroring the batch: one malformed entry should not deny the
// caller a verdict on the rest.
func (s *UserStore) ValidatePrincipals(ctx context.Context, tenantID uuid.UUID, principals []PrincipalRef) ([]bool, error) {
	detailed, err := s.ValidatePrincipalResults(ctx, tenantID, principals)
	if err != nil {
		return nil, err
	}
	results := make([]bool, len(detailed))
	for i := range detailed {
		results[i] = detailed[i].Valid
	}
	return results, nil
}

// ValidatePrincipalResults preserves the refusal reason needed by ownership
// transfer while ValidatePrincipals remains the stable bool projection used by
// ACL and bulk callers. User lookups are tenant-scoped, so a foreign-tenant or
// nonexistent UUID is deliberately indistinguishable as not_a_member.
func classifyUserPrincipal(status string, deleted bool) PrincipalValidationResult {
	if !deleted && status == "active" {
		return PrincipalValidationResult{Valid: true, Reason: PrincipalReasonEligible}
	}
	return PrincipalValidationResult{Reason: PrincipalReasonDeactivated}
}
func (s *UserStore) ValidatePrincipalResults(ctx context.Context, tenantID uuid.UUID, principals []PrincipalRef) ([]PrincipalValidationResult, error) {
	results := make([]PrincipalValidationResult, len(principals))
	for i := range results {
		results[i] = PrincipalValidationResult{Reason: PrincipalReasonInvalid}
	}
	if len(principals) == 0 {
		return results, nil
	}

	userIDs, groupIDs := []uuid.UUID{}, []uuid.UUID{}
	roleNames := []string{}
	for _, p := range principals {
		switch strings.ToUpper(p.Type) {
		case "USER":
			if id, err := uuid.Parse(p.Key); err == nil {
				userIDs = append(userIDs, id)
			}
		case "GROUP":
			if id, err := uuid.Parse(p.Key); err == nil {
				groupIDs = append(groupIDs, id)
			}
		case "ROLE":
			roleNames = append(roleNames, strings.ToLower(p.Key))
		}
	}

	userStates := map[uuid.UUID]PrincipalValidationResult{}
	if len(userIDs) > 0 {
		rows, err := db(ctx, s.pool).Query(ctx,
			`SELECT id, status, (deleted_at IS NOT NULL) FROM users WHERE tenant_id=$1 AND id = ANY($2::uuid[])`,
			tenantID, userIDs)
		if err != nil {
			return nil, fmt.Errorf("validate user principals: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var id uuid.UUID
			var status string
			var deleted bool
			if err := rows.Scan(&id, &status, &deleted); err != nil {
				return nil, fmt.Errorf("scan user principal: %w", err)
			}
			userStates[id] = classifyUserPrincipal(status, deleted)

		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("iterate user principals: %w", err)
		}
	}

	validGroups, err := s.existingIDs(ctx,
		`SELECT id FROM groups WHERE tenant_id=$1 AND id = ANY($2::uuid[])`,
		tenantID, groupIDs)
	if err != nil {
		return nil, fmt.Errorf("validate group principals: %w", err)
	}

	validRoles := map[string]bool{}
	if len(roleNames) > 0 {
		rows, err := db(ctx, s.pool).Query(ctx,
			`SELECT lower(name) FROM roles WHERE tenant_id=$1 AND lower(name) = ANY($2::text[])`,
			tenantID, roleNames)
		if err != nil {
			return nil, fmt.Errorf("validate role principals: %w", err)
		}
		defer rows.Close()
		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				return nil, fmt.Errorf("scan role principal: %w", err)
			}
			validRoles[name] = true
		}
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("iterate role principals: %w", err)
		}
	}

	for i, p := range principals {
		switch strings.ToUpper(p.Type) {
		case "USER":
			id, err := uuid.Parse(p.Key)
			if err != nil {
				continue
			}
			if state, found := userStates[id]; found {
				results[i] = state
			} else {
				results[i] = PrincipalValidationResult{Reason: PrincipalReasonNotMember}
			}
		case "GROUP":
			id, err := uuid.Parse(p.Key)
			if err == nil && validGroups[id] {
				results[i] = PrincipalValidationResult{Valid: true, Reason: PrincipalReasonEligible}
			}
		case "ROLE":
			if validRoles[strings.ToLower(p.Key)] {
				results[i] = PrincipalValidationResult{Valid: true, Reason: PrincipalReasonEligible}
			}
		}
	}
	return results, nil
}
func (s *UserStore) existingIDs(ctx context.Context, query string, tenantID uuid.UUID, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	found := map[uuid.UUID]bool{}
	if len(ids) == 0 {
		return found, nil
	}
	rows, err := db(ctx, s.pool).Query(ctx, query, tenantID, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id uuid.UUID
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		found[id] = true
	}
	return found, rows.Err()
}
