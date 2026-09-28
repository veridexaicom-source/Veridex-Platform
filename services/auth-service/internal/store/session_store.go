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

type SessionStore struct {
	pool *pgxpool.Pool
}

func NewSessionStore(pool *pgxpool.Pool) *SessionStore {
	return &SessionStore{pool: pool}
}

func (s *SessionStore) Create(ctx context.Context, userID uuid.UUID, refreshHash, deviceInfo, ipAddress string, expiresAt time.Time) (*model.UserSession, error) {
	id := uuid.New()
	now := time.Now()

	session := &model.UserSession{
		ID:          id,
		UserID:      userID,
		RefreshHash: refreshHash,
		DeviceInfo:  deviceInfo,
		IPAddress:   ipAddress,
		ExpiresAt:   expiresAt,
		CreatedAt:   now,
	}

	// ip_address is INET; an empty string is not a valid literal for that type,
	// so a missing/unparsed client IP must go in as SQL NULL, not "".
	var ipParam interface{}
	if ipAddress != "" {
		ipParam = ipAddress
	}

	_, err := db(ctx, s.pool).Exec(ctx,
		`INSERT INTO user_sessions (id, user_id, refresh_hash, device_info, ip_address, expires_at, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		session.ID, session.UserID, session.RefreshHash, session.DeviceInfo, ipParam,
		session.ExpiresAt, session.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	return session, nil
}

func (s *SessionStore) Get(ctx context.Context, id uuid.UUID) (*model.UserSession, error) {
	var sess model.UserSession
	var ip *string
	// host(ip_address) both sidesteps pgx v5 having no default binary-format
	// decode path from inet (OID 869) into a Go string/*string, and strips
	// the /32 netmask inet::text would otherwise include -- a session's IP
	// should render as a plain address, not CIDR notation.
	err := db(ctx, s.pool).QueryRow(ctx,
		`SELECT id, user_id, device_info, host(ip_address), expires_at, created_at
		 FROM user_sessions WHERE id = $1`, id,
	).Scan(&sess.ID, &sess.UserID, &sess.DeviceInfo, &ip, &sess.ExpiresAt, &sess.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("session not found")
		}
		return nil, fmt.Errorf("failed to get session: %w", err)
	}
	if ip != nil {
		sess.IPAddress = *ip
	}
	return &sess, nil
}

func (s *SessionStore) ListByUser(ctx context.Context, userID uuid.UUID) ([]model.UserSession, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`SELECT id, user_id, device_info, host(ip_address), expires_at, created_at
		 FROM user_sessions WHERE user_id = $1 ORDER BY created_at DESC`, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list user sessions: %w", err)
	}
	defer rows.Close()

	var sessions []model.UserSession
	for rows.Next() {
		var sess model.UserSession
		var ip *string
		err := rows.Scan(&sess.ID, &sess.UserID, &sess.DeviceInfo, &ip, &sess.ExpiresAt, &sess.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("failed to scan session: %w", err)
		}
		if ip != nil {
			sess.IPAddress = *ip
		}
		sessions = append(sessions, sess)
	}

	return sessions, nil
}

// Revoke deletes the session row and returns the refresh_hash it carried, so
// the caller can also revoke the underlying refresh_tokens row -- deleting
// only the user_sessions row would leave the device's refresh token live,
// making "revoke" cosmetic (the entry disappears from the list but the
// device keeps working).
func (s *SessionStore) Revoke(ctx context.Context, id uuid.UUID) (string, error) {
	var refreshHash string
	err := db(ctx, s.pool).QueryRow(ctx,
		`DELETE FROM user_sessions WHERE id = $1 RETURNING refresh_hash`, id,
	).Scan(&refreshHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("session not found")
		}
		return "", fmt.Errorf("failed to revoke session: %w", err)
	}
	return refreshHash, nil
}

// RevokeForUser is the self-service counterpart to Revoke: it scopes the
// delete to the caller's own user_id so an authenticated user can only ever
// revoke their own sessions, not any session ID they can guess. Admin-facing
// revocation (any user, any session) intentionally keeps using Revoke above.
// Same refresh_hash-return rationale as Revoke.
func (s *SessionStore) RevokeForUser(ctx context.Context, id uuid.UUID, userID uuid.UUID) (string, error) {
	var refreshHash string
	err := db(ctx, s.pool).QueryRow(ctx,
		`DELETE FROM user_sessions WHERE id = $1 AND user_id = $2 RETURNING refresh_hash`, id, userID,
	).Scan(&refreshHash)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", fmt.Errorf("session not found")
		}
		return "", fmt.Errorf("failed to revoke session: %w", err)
	}
	return refreshHash, nil
}

// RevokeAllByUser returns the refresh_hash of every deleted session so the
// caller can revoke each underlying refresh token too (same rationale as
// Revoke/RevokeForUser).
func (s *SessionStore) RevokeAllByUser(ctx context.Context, userID uuid.UUID) ([]string, error) {
	rows, err := db(ctx, s.pool).Query(ctx,
		`DELETE FROM user_sessions WHERE user_id = $1 RETURNING refresh_hash`, userID,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to revoke all user sessions: %w", err)
	}
	defer rows.Close()

	var hashes []string
	for rows.Next() {
		var hash string
		if err := rows.Scan(&hash); err != nil {
			return nil, fmt.Errorf("failed to scan revoked session: %w", err)
		}
		hashes = append(hashes, hash)
	}
	return hashes, nil
}

// DeleteByRefreshHash removes the session row tied to a specific refresh
// token. Called on refresh-token rotation so the old session entry doesn't
// linger after its refresh token has been superseded.
func (s *SessionStore) DeleteByRefreshHash(ctx context.Context, refreshHash string) error {
	_, err := db(ctx, s.pool).Exec(ctx,
		`DELETE FROM user_sessions WHERE refresh_hash = $1`, refreshHash,
	)
	if err != nil {
		return fmt.Errorf("failed to delete session by refresh hash: %w", err)
	}
	return nil
}
