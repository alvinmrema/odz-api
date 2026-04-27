package adminbookmakers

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

func (s *PostgresStore) List(ctx context.Context, filter ListFilter) ([]Bookmaker, int, error) {
	baseQuery := ` FROM bookmakers`
	conditions := []string{}
	args := []any{}
	if filter.IsActive != nil {
		args = append(args, *filter.IsActive)
		conditions = append(conditions, fmt.Sprintf("is_active = $%d", len(args)))
	}
	if filter.Query != nil {
		args = append(args, "%"+*filter.Query+"%")
		placeholder := len(args)
		conditions = append(conditions, fmt.Sprintf("(name ILIKE $%d OR code ILIKE $%d)", placeholder, placeholder))
	}
	if len(conditions) > 0 {
		baseQuery += ` WHERE ` + strings.Join(conditions, " AND ")
	}

	countQuery := `SELECT COUNT(*)` + baseQuery
	listQuery := `SELECT id, name, code, website_url, logo_url, is_active, created_at, updated_at` +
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

	bookmakers := []Bookmaker{}
	for rows.Next() {
		var bookmaker Bookmaker
		if err := rows.Scan(
			&bookmaker.ID,
			&bookmaker.Name,
			&bookmaker.Code,
			&bookmaker.WebsiteURL,
			&bookmaker.LogoURL,
			&bookmaker.IsActive,
			&bookmaker.CreatedAt,
			&bookmaker.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		bookmakers = append(bookmakers, bookmaker)
	}

	return bookmakers, total, rows.Err()
}

func (s *PostgresStore) GetByID(ctx context.Context, bookmakerID uuid.UUID) (*Bookmaker, error) {
	query := `
		SELECT id, name, code, website_url, logo_url, is_active, created_at, updated_at
		FROM bookmakers
		WHERE id = $1`

	var bookmaker Bookmaker

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, bookmakerID).Scan(
		&bookmaker.ID,
		&bookmaker.Name,
		&bookmaker.Code,
		&bookmaker.WebsiteURL,
		&bookmaker.LogoURL,
		&bookmaker.IsActive,
		&bookmaker.CreatedAt,
		&bookmaker.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &bookmaker, nil
}

func (s *PostgresStore) Insert(ctx context.Context, bookmaker CreateBookmaker) error {
	query := `
		INSERT INTO bookmakers (
			id,
			name,
			code,
			website_url,
			logo_url,
			is_active,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(
		ctx,
		query,
		bookmaker.ID,
		bookmaker.Name,
		bookmaker.Code,
		bookmaker.WebsiteURL,
		bookmaker.LogoURL,
		bookmaker.IsActive,
		bookmaker.CreatedAt,
		bookmaker.UpdatedAt,
	)
	if err != nil {
		return mapConstraintError(err)
	}

	return nil
}

func (s *PostgresStore) Update(ctx context.Context, update BookmakerUpdate) error {
	query := `
		UPDATE bookmakers
		SET name = CASE
				WHEN $2 THEN $3
				ELSE name
			END,
			code = CASE
				WHEN $4 THEN $5
				ELSE code
			END,
			website_url = CASE
				WHEN $6 THEN $7
				ELSE website_url
			END,
			logo_url = CASE
				WHEN $8 THEN $9
				ELSE logo_url
			END,
			is_active = CASE
				WHEN $10 THEN $11
				ELSE is_active
			END,
			updated_at = $12
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(
		ctx,
		query,
		update.ID,
		update.SetName,
		update.Name,
		update.SetCode,
		update.Code,
		update.SetWebsiteURL,
		update.WebsiteURL,
		update.SetLogoURL,
		update.LogoURL,
		update.SetIsActive,
		update.IsActive,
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

func (s *PostgresStore) Delete(ctx context.Context, bookmakerID uuid.UUID) error {
	query := `DELETE FROM bookmakers WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, bookmakerID)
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
		case "bookmakers_name_key":
			return ErrNameTaken
		case "bookmakers_code_key":
			return ErrCodeTaken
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
