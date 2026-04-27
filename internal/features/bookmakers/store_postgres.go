package bookmakers

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) ListActive(ctx context.Context, filter ListFilter) ([]Bookmaker, int, error) {
	baseQuery := ` FROM bookmakers WHERE is_active = TRUE`
	args := []any{}
	if filter.Query != nil {
		args = append(args, "%"+*filter.Query+"%")
		placeholder := len(args)
		baseQuery += fmt.Sprintf(" AND (name ILIKE $%d OR code ILIKE $%d)", placeholder, placeholder)
	}
	countQuery := `SELECT COUNT(*)` + baseQuery
	listQuery := `SELECT id, name, code, website_url, logo_url, is_active, created_at, updated_at` +
		baseQuery +
		fmt.Sprintf(` ORDER BY name ASC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)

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
