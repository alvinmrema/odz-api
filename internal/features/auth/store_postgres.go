package auth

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

func (s *PostgresStore) Insert(ctx context.Context, challenge OTPChallenge) error {
	query := `
		INSERT INTO otp_challenges (
			id,
			phone,
			otp_hash,
			purpose,
			attempts,
			max_attempts,
			expires_at,
			consumed_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (phone, purpose)
		DO UPDATE SET
			id = EXCLUDED.id,
			otp_hash = EXCLUDED.otp_hash,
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
		challenge.Phone,
		challenge.OTPHash,
		challenge.Purpose,
		challenge.Attempts,
		challenge.MaxAttempts,
		challenge.ExpiresAt,
		challenge.ConsumedAt,
	)
	return err
}

func (s *PostgresStore) GetByPhoneAndPurpose(ctx context.Context, phone string, purpose OTPPurpose) (*OTPChallenge, error) {
	query := `
		SELECT id, phone, otp_hash, purpose, attempts, max_attempts, expires_at, consumed_at, created_at
		FROM otp_challenges
		WHERE phone = $1 AND purpose = $2`

	var challenge OTPChallenge

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, phone, purpose).Scan(
		&challenge.ID,
		&challenge.Phone,
		&challenge.OTPHash,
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

func (s *PostgresStore) IncrementAttempts(ctx context.Context, challengeID uuid.UUID) error {
	query := `
		UPDATE otp_challenges
		SET attempts = attempts + 1
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, challengeID)
	return err
}

func (s *PostgresStore) ConsumeChallenge(ctx context.Context, challengeID uuid.UUID, consumedAt time.Time) error {
	query := `
		UPDATE otp_challenges
		SET consumed_at = $2
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, challengeID, consumedAt)
	return err
}

func (s *PostgresStore) GetUserByPhone(ctx context.Context, phone string) (*User, error) {
	query := `
		SELECT id, username, phone, phone_verified, email, email_verified, status, avatar_url, last_login_at, created_at, updated_at
		FROM users
		WHERE phone = $1`

	var user User

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, phone).Scan(
		&user.ID,
		&user.Username,
		&user.Phone,
		&user.PhoneVerified,
		&user.Email,
		&user.EmailVerified,
		&user.Status,
		&user.AvatarURL,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (s *PostgresStore) GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error) {
	query := `
		SELECT id, username, phone, phone_verified, email, email_verified, status, avatar_url, last_login_at, created_at, updated_at
		FROM users
		WHERE id = $1`

	var user User

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&user.ID,
		&user.Username,
		&user.Phone,
		&user.PhoneVerified,
		&user.Email,
		&user.EmailVerified,
		&user.Status,
		&user.AvatarURL,
		&user.LastLoginAt,
		&user.CreatedAt,
		&user.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (s *PostgresStore) GetTipsterProfileByUserID(ctx context.Context, userID uuid.UUID) (*TipsterProfile, error) {
	query := `
		SELECT user_id, display_name, bio, category_slug, verified, status, issued_at, activated_at, created_at, updated_at
		FROM tipster_profiles
		WHERE user_id = $1`

	var profile TipsterProfile

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&profile.UserID,
		&profile.DisplayName,
		&profile.Bio,
		&profile.CategorySlug,
		&profile.Verified,
		&profile.Status,
		&profile.IssuedAt,
		&profile.ActivatedAt,
		&profile.CreatedAt,
		&profile.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &profile, nil
}

func (s *PostgresStore) InsertUser(ctx context.Context, user User) error {
	query := `
		INSERT INTO users (
			id,
			username,
			phone,
			phone_verified,
			email,
			email_verified,
			status,
			avatar_url,
			last_login_at,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(
		ctx,
		query,
		user.ID,
		user.Username,
		user.Phone,
		user.PhoneVerified,
		user.Email,
		user.EmailVerified,
		user.Status,
		user.AvatarURL,
		user.LastLoginAt,
		user.CreatedAt,
		user.UpdatedAt,
	)

	return err
}

func (s *PostgresStore) MarkUserPhoneVerified(ctx context.Context, userID uuid.UUID, verifiedAt time.Time) error {
	query := `
		UPDATE users
		SET phone_verified = TRUE,
			updated_at = $2,
			last_login_at = $2
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, userID, verifiedAt)
	return err
}

func (s *PostgresStore) InsertSession(ctx context.Context, session Session) error {
	query := `
		INSERT INTO sessions (
			id,
			user_id,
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
		session.UserID,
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
		SELECT id, user_id, token_hash, device_info, ip_address, revoked, last_active_at, expires_at, created_at
		FROM sessions
		WHERE token_hash = $1`

	var session Session

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, tokenHash).Scan(
		&session.ID,
		&session.UserID,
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
		UPDATE sessions
		SET token_hash = $2,
			last_active_at = $3,
			expires_at = $4
		WHERE id = $1 AND revoked = FALSE`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, sessionID, tokenHash, lastActiveAt, expiresAt)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *PostgresStore) RevokeSessionByTokenHash(ctx context.Context, tokenHash string) error {
	query := `
		UPDATE sessions
		SET revoked = TRUE
		WHERE token_hash = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, tokenHash)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *PostgresStore) RevokeAllSessionsByUserID(ctx context.Context, userID uuid.UUID) error {
	query := `
		UPDATE sessions
		SET revoked = TRUE
		WHERE user_id = $1 AND revoked = FALSE`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, userID)
	return err
}

func (s *PostgresStore) UpsertEmailVerification(ctx context.Context, verification EmailVerification) error {
	query := `
		WITH deleted AS (
			DELETE FROM email_verifications
			WHERE user_id = $1
		)
		INSERT INTO email_verifications (
			id,
			user_id,
			token_hash,
			expires_at,
			consumed_at,
			created_at
		)
		VALUES ($2, $1, $3, $4, $5, $6)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(
		ctx,
		query,
		verification.UserID,
		verification.ID,
		verification.TokenHash,
		verification.ExpiresAt,
		verification.ConsumedAt,
		verification.CreatedAt,
	)
	return err
}

func (s *PostgresStore) GetEmailVerificationByUserID(ctx context.Context, userID uuid.UUID) (*EmailVerification, error) {
	query := `
		SELECT id, user_id, token_hash, expires_at, consumed_at, created_at
		FROM email_verifications
		WHERE user_id = $1`

	var verification EmailVerification

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&verification.ID,
		&verification.UserID,
		&verification.TokenHash,
		&verification.ExpiresAt,
		&verification.ConsumedAt,
		&verification.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &verification, nil
}

func (s *PostgresStore) ConsumeEmailVerification(ctx context.Context, verificationID uuid.UUID, consumedAt time.Time) error {
	query := `
		UPDATE email_verifications
		SET consumed_at = $2
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, verificationID, consumedAt)
	return err
}

func (s *PostgresStore) MarkUserEmailVerified(ctx context.Context, userID uuid.UUID, verifiedAt time.Time) error {
	query := `
		UPDATE users
		SET email_verified = TRUE,
			updated_at = $2
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, userID, verifiedAt)
	return err
}
