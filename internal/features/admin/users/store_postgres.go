package adminusers

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) List(ctx context.Context, filter ListFilter) ([]User, int, error) {
	baseQuery := `
		FROM users`
	conditions := []string{}
	args := []any{}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		conditions = append(conditions, fmt.Sprintf("status = $%d", len(args)))
	}
	if filter.Query != nil {
		args = append(args, "%"+*filter.Query+"%")
		placeholder := len(args)
		conditions = append(conditions, fmt.Sprintf(
			"(username ILIKE $%d OR phone ILIKE $%d OR COALESCE(email, '') ILIKE $%d)",
			placeholder,
			placeholder,
			placeholder,
		))
	}
	if len(conditions) > 0 {
		baseQuery += ` WHERE ` + strings.Join(conditions, " AND ")
	}

	countQuery := `SELECT COUNT(*) ` + baseQuery
	listQuery := `
		SELECT id, username, phone, phone_verified, email, email_verified, status, avatar_url, last_login_at, created_at, updated_at ` +
		baseQuery +
		fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx, listQuery, append(args, filter.Limit, filter.Offset)...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	users := []User{}
	for rows.Next() {
		var user User
		if err := rows.Scan(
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
		); err != nil {
			return nil, 0, err
		}
		users = append(users, user)
	}

	return users, total, rows.Err()
}

func (s *PostgresStore) GetByID(ctx context.Context, userID uuid.UUID) (*User, error) {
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

func (s *PostgresStore) Insert(ctx context.Context, user CreateUser) error {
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
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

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
		user.CreatedAt,
		user.UpdatedAt,
	)
	if err != nil {
		return mapConstraintError(err)
	}

	return nil
}

func (s *PostgresStore) Update(ctx context.Context, update UserUpdate) error {
	query := `
		UPDATE users
		SET username = CASE
				WHEN $2 THEN $3
				ELSE username
			END,
			phone = CASE
				WHEN $4 THEN $5
				ELSE phone
			END,
			email = CASE
				WHEN $6 THEN $7
				ELSE email
			END,
			email_verified = CASE
				WHEN $6 AND ($7 IS NULL OR $7 <> email) THEN FALSE
				ELSE email_verified
			END,
			avatar_url = CASE
				WHEN $8 THEN $9
				ELSE avatar_url
			END,
			status = CASE
				WHEN $10 THEN $11
				ELSE status
			END,
			updated_at = $12
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(
		ctx,
		query,
		update.UserID,
		update.SetUsername,
		update.Username,
		update.SetPhone,
		update.Phone,
		update.SetEmail,
		update.Email,
		update.SetAvatarURL,
		update.AvatarURL,
		update.SetStatus,
		update.Status,
		update.UpdatedAt,
	)
	if err != nil {
		return mapConstraintError(err)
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

func (s *PostgresStore) Delete(ctx context.Context, userID uuid.UUID) error {
	query := `DELETE FROM users WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, userID)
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
		nullIfBlank(auditLog.Details),
		auditLog.IPAddress,
		auditLog.UserAgent,
		auditLog.CreatedAt,
	)
	return err
}

func mapConstraintError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "users_username_key":
			return ErrUsernameTaken
		case "users_email_key":
			return ErrEmailTaken
		case "users_phone_key":
			return ErrPhoneTaken
		}
	}
	return err
}

func nullIfBlank(value *string) *string {
	if value == nil {
		return nil
	}
	if strings.TrimSpace(*value) == "" {
		return nil
	}
	return value
}
