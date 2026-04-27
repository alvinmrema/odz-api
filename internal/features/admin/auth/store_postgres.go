package adminauth

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) GetByEmail(ctx context.Context, email string) (*Admin, error) {
	query := `
		SELECT id, email, password_hash, status, failed_login_attempts, locked_at, last_login_at, created_at, updated_at
		FROM admins
		WHERE email = $1`

	var admin Admin

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, email).Scan(
		&admin.ID,
		&admin.Email,
		&admin.PasswordHash,
		&admin.Status,
		&admin.FailedLoginAttempts,
		&admin.LockedAt,
		&admin.LastLoginAt,
		&admin.CreatedAt,
		&admin.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &admin, nil
}

func (s *PostgresStore) GetByID(ctx context.Context, adminID uuid.UUID) (*Admin, error) {
	query := `
		SELECT id, email, password_hash, status, failed_login_attempts, locked_at, last_login_at, created_at, updated_at
		FROM admins
		WHERE id = $1`

	var admin Admin

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, adminID).Scan(
		&admin.ID,
		&admin.Email,
		&admin.PasswordHash,
		&admin.Status,
		&admin.FailedLoginAttempts,
		&admin.LockedAt,
		&admin.LastLoginAt,
		&admin.CreatedAt,
		&admin.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &admin, nil
}

func (s *PostgresStore) UpsertLoginChallenge(ctx context.Context, challenge LoginChallenge) error {
	query := `
		INSERT INTO admin_login_challenges (
			id,
			admin_id,
			email,
			code_hash,
			purpose,
			attempts,
			max_attempts,
			expires_at,
			consumed_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (admin_id, purpose)
		DO UPDATE SET
			id = EXCLUDED.id,
			email = EXCLUDED.email,
			code_hash = EXCLUDED.code_hash,
			attempts = EXCLUDED.attempts,
			max_attempts = EXCLUDED.max_attempts,
			expires_at = EXCLUDED.expires_at,
			consumed_at = EXCLUDED.consumed_at,
			created_at = NOW()`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(
		ctx,
		query,
		challenge.ID,
		challenge.AdminID,
		challenge.Email,
		challenge.CodeHash,
		challenge.Purpose,
		challenge.Attempts,
		challenge.MaxAttempts,
		challenge.ExpiresAt,
		challenge.ConsumedAt,
	)
	return err
}

func (s *PostgresStore) GetLoginChallengeByAdminIDAndPurpose(ctx context.Context, adminID uuid.UUID, purpose ChallengePurpose) (*LoginChallenge, error) {
	query := `
		SELECT id, admin_id, email, code_hash, purpose, attempts, max_attempts, expires_at, consumed_at, created_at
		FROM admin_login_challenges
		WHERE admin_id = $1 AND purpose = $2`

	var challenge LoginChallenge

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, adminID, purpose).Scan(
		&challenge.ID,
		&challenge.AdminID,
		&challenge.Email,
		&challenge.CodeHash,
		&challenge.Purpose,
		&challenge.Attempts,
		&challenge.MaxAttempts,
		&challenge.ExpiresAt,
		&challenge.ConsumedAt,
		&challenge.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &challenge, nil
}

func (s *PostgresStore) IncrementChallengeAttempts(ctx context.Context, challengeID uuid.UUID) error {
	query := `
		UPDATE admin_login_challenges
		SET attempts = attempts + 1
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, challengeID)
	return err
}

func (s *PostgresStore) ConsumeLoginChallenge(ctx context.Context, challengeID uuid.UUID, consumedAt time.Time) error {
	query := `
		UPDATE admin_login_challenges
		SET consumed_at = $2
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, challengeID, consumedAt)
	return err
}

func (s *PostgresStore) RecordFailedPasswordAttempt(ctx context.Context, adminID uuid.UUID, maxAttempts int, lockedAt time.Time) (Status, error) {
	query := `
		UPDATE admins
		SET failed_login_attempts = failed_login_attempts + 1,
			status = CASE
				WHEN failed_login_attempts + 1 >= $2 THEN 'locked'
				ELSE status
			END,
			locked_at = CASE
				WHEN failed_login_attempts + 1 >= $2 THEN $3
				ELSE locked_at
			END,
			updated_at = $3
		WHERE id = $1
		RETURNING status`

	var status Status

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := s.db.QueryRowContext(ctx, query, adminID, maxAttempts, lockedAt).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}

	return status, nil
}

func (s *PostgresStore) UpdateLastLogin(ctx context.Context, adminID uuid.UUID, lastLoginAt time.Time) error {
	query := `
		UPDATE admins
		SET failed_login_attempts = 0,
			locked_at = NULL,
			last_login_at = $2,
			updated_at = $2
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, adminID, lastLoginAt)
	return err
}

func (s *PostgresStore) InsertSession(ctx context.Context, session Session) error {
	query := `
		INSERT INTO admin_sessions (
			id,
			admin_id,
			token_hash,
			device_info,
			ip_address,
			revoked,
			last_active_at,
			expires_at,
			created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(
		ctx,
		query,
		session.ID,
		session.AdminID,
		session.TokenHash,
		session.DeviceInfo,
		session.IPAddress,
		session.Revoked,
		session.LastActiveAt,
		session.ExpiresAt,
		session.CreatedAt,
	)
	return err
}

func (s *PostgresStore) GetSessionByTokenHash(ctx context.Context, tokenHash string) (*Session, error) {
	query := `
		SELECT id, admin_id, token_hash, device_info, ip_address, revoked, last_active_at, expires_at, created_at
		FROM admin_sessions
		WHERE token_hash = $1`

	var session Session

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, tokenHash).Scan(
		&session.ID,
		&session.AdminID,
		&session.TokenHash,
		&session.DeviceInfo,
		&session.IPAddress,
		&session.Revoked,
		&session.LastActiveAt,
		&session.ExpiresAt,
		&session.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &session, nil
}

func (s *PostgresStore) UpdateSession(ctx context.Context, sessionID uuid.UUID, tokenHash string, lastActiveAt, expiresAt time.Time) error {
	query := `
		UPDATE admin_sessions
		SET token_hash = $2,
			last_active_at = $3,
			expires_at = $4
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, sessionID, tokenHash, lastActiveAt, expiresAt)
	return err
}

func (s *PostgresStore) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error {
	query := `
		UPDATE admin_sessions
		SET revoked = TRUE
		WHERE token_hash = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, tokenHash)
	return err
}

func (s *PostgresStore) RevokeAllSessionsByAdminID(ctx context.Context, adminID uuid.UUID) error {
	query := `
		UPDATE admin_sessions
		SET revoked = TRUE
		WHERE admin_id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, adminID)
	return err
}

func (s *PostgresStore) InsertAuditLog(ctx context.Context, auditLog AuditLog) error {
	query := `
		INSERT INTO admin_audit_logs (
			id,
			admin_id,
			action,
			resource_type,
			resource_id,
			details,
			ip_address,
			user_agent,
			created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7, $8, $9)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(
		ctx,
		query,
		auditLog.ID,
		auditLog.AdminID,
		auditLog.Action,
		auditLog.ResourceType,
		auditLog.ResourceID,
		auditLog.Details,
		auditLog.IPAddress,
		auditLog.UserAgent,
		auditLog.CreatedAt,
	)
	return err
}
