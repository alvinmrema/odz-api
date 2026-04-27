package tipsters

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

func (s *PostgresStore) GetByUserID(ctx context.Context, userID uuid.UUID) (*Profile, error) {
	query := `
		SELECT tp.user_id, tp.display_name, tp.bio, tp.category_slug, tp.verified, tp.status,
		       u.email_verified, tp.issued_at, tp.activated_at, tp.created_at, tp.updated_at
		FROM tipster_profiles tp
		INNER JOIN users u ON u.id = tp.user_id
		WHERE tp.user_id = $1`

	var profile Profile

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&profile.UserID,
		&profile.DisplayName,
		&profile.Bio,
		&profile.CategorySlug,
		&profile.Verified,
		&profile.Status,
		&profile.EmailVerified,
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

func (s *PostgresStore) GetPublicByUserID(ctx context.Context, userID uuid.UUID) (*Profile, error) {
	query := `
		SELECT tp.user_id, tp.display_name, tp.bio, tp.category_slug, tp.verified, tp.status,
		       u.email_verified, tp.issued_at, tp.activated_at, tp.created_at, tp.updated_at
		FROM tipster_profiles tp
		INNER JOIN users u ON u.id = tp.user_id
		WHERE tp.user_id = $1 AND tp.status = 'active' AND u.email_verified = true`

	var profile Profile

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&profile.UserID,
		&profile.DisplayName,
		&profile.Bio,
		&profile.CategorySlug,
		&profile.Verified,
		&profile.Status,
		&profile.EmailVerified,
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

func (s *PostgresStore) ListPublic(ctx context.Context, filter PublicListFilter) ([]Profile, int, error) {
	baseQuery := `
		FROM tipster_profiles tp
		INNER JOIN users u ON u.id = tp.user_id
		WHERE tp.status = 'active' AND u.email_verified = true`

	args := []any{}
	if filter.Query != nil {
		args = append(args, "%"+*filter.Query+"%")
		placeholder := len(args)
		baseQuery += fmt.Sprintf(
			" AND (tp.display_name ILIKE $%d OR COALESCE(tp.bio, '') ILIKE $%d OR COALESCE(tp.category_slug, '') ILIKE $%d)",
			placeholder, placeholder, placeholder,
		)
	}
	if filter.CategorySlug != nil {
		args = append(args, *filter.CategorySlug)
		baseQuery += fmt.Sprintf(" AND tp.category_slug = $%d", len(args))
	}
	if filter.Verified != nil {
		args = append(args, *filter.Verified)
		baseQuery += fmt.Sprintf(" AND tp.verified = $%d", len(args))
	}

	countQuery := `SELECT COUNT(*) ` + baseQuery
	listQuery := `
		SELECT tp.user_id, tp.display_name, tp.bio, tp.category_slug, tp.verified, tp.status,
		       u.email_verified, tp.issued_at, tp.activated_at, tp.created_at, tp.updated_at
		` + baseQuery + fmt.Sprintf(` ORDER BY tp.verified DESC, tp.display_name ASC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)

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

	profiles := []Profile{}
	for rows.Next() {
		var profile Profile
		if err := rows.Scan(
			&profile.UserID,
			&profile.DisplayName,
			&profile.Bio,
			&profile.CategorySlug,
			&profile.Verified,
			&profile.Status,
			&profile.EmailVerified,
			&profile.IssuedAt,
			&profile.ActivatedAt,
			&profile.CreatedAt,
			&profile.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		profiles = append(profiles, profile)
	}

	return profiles, total, rows.Err()
}

func (s *PostgresStore) GetPerformanceByUserID(ctx context.Context, userID uuid.UUID) (*PerformanceSummary, error) {
	query := `
		WITH betslip_stats AS (
			SELECT
				COUNT(*) FILTER (WHERE published_at IS NOT NULL) AS published_betslips,
				COUNT(*) FILTER (WHERE published_at IS NOT NULL AND result_status IN ('won', 'lost', 'void')) AS settled_betslips,
				COUNT(*) FILTER (WHERE published_at IS NOT NULL AND result_status = 'won') AS won_betslips,
				COUNT(*) FILTER (WHERE published_at IS NOT NULL AND result_status = 'lost') AS lost_betslips,
				COUNT(*) FILTER (WHERE published_at IS NOT NULL AND result_status = 'void') AS void_betslips,
				COUNT(*) FILTER (WHERE published_at IS NOT NULL AND result_status IN ('won', 'lost')) AS decisive_betslips,
				COALESCE(ROUND(AVG(total_odds) FILTER (WHERE published_at IS NOT NULL), 2), 0)::float8 AS average_odds
			FROM betslips
			WHERE tipster_user_id = $1
		),
		leg_stats AS (
			SELECT
				COUNT(*) FILTER (WHERE b.published_at IS NOT NULL AND bl.result_status IN ('won', 'lost', 'void')) AS settled_legs,
				COUNT(*) FILTER (WHERE b.published_at IS NOT NULL AND bl.result_status = 'won') AS won_legs,
				COUNT(*) FILTER (WHERE b.published_at IS NOT NULL AND bl.result_status = 'lost') AS lost_legs,
				COUNT(*) FILTER (WHERE b.published_at IS NOT NULL AND bl.result_status = 'void') AS void_legs,
				COUNT(*) FILTER (WHERE b.published_at IS NOT NULL AND bl.result_status IN ('won', 'lost')) AS decisive_legs
			FROM betslip_legs bl
			INNER JOIN betslips b ON b.id = bl.betslip_id
			WHERE b.tipster_user_id = $1
		),
		recent_form AS (
			SELECT STRING_AGG(result_status, ',' ORDER BY settled_at DESC) AS recent_results
			FROM (
				SELECT result_status, settled_at
				FROM betslips
				WHERE tipster_user_id = $1
				  AND published_at IS NOT NULL
				  AND result_status IN ('won', 'lost', 'void')
				  AND settled_at IS NOT NULL
				ORDER BY settled_at DESC
				LIMIT 10
			) recent
		)
		SELECT
			COALESCE(bs.published_betslips, 0),
			COALESCE(bs.settled_betslips, 0),
			COALESCE(bs.won_betslips, 0),
			COALESCE(bs.lost_betslips, 0),
			COALESCE(bs.void_betslips, 0),
			COALESCE(
				CASE
					WHEN bs.decisive_betslips = 0 THEN 0
					ELSE ROUND((bs.won_betslips::numeric * 100.0) / bs.decisive_betslips, 2)
				END,
				0
			)::float8,
			COALESCE(bs.average_odds, 0),
			COALESCE(rf.recent_results, ''),
			COALESCE(ls.settled_legs, 0),
			COALESCE(ls.won_legs, 0),
			COALESCE(ls.lost_legs, 0),
			COALESCE(ls.void_legs, 0),
			COALESCE(
				CASE
					WHEN ls.decisive_legs = 0 THEN 0
					ELSE ROUND((ls.won_legs::numeric * 100.0) / ls.decisive_legs, 2)
				END,
				0
			)::float8
		FROM betslip_stats bs
		CROSS JOIN leg_stats ls
		CROSS JOIN recent_form rf`

	var performance PerformanceSummary
	var recentForm string

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&performance.PublishedBetslips,
		&performance.SettledBetslips,
		&performance.WonBetslips,
		&performance.LostBetslips,
		&performance.VoidBetslips,
		&performance.BetslipWinRate,
		&performance.AverageOdds,
		&recentForm,
		&performance.SettledLegs,
		&performance.WonLegs,
		&performance.LostLegs,
		&performance.VoidLegs,
		&performance.LegWinRate,
	); err != nil {
		return nil, err
	}
	performance.RecentForm = splitRecentForm(recentForm)

	return &performance, nil
}

func splitRecentForm(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{}
	}
	return strings.Split(value, ",")
}

func (s *PostgresStore) UpdateProfile(ctx context.Context, update ProfileUpdate) error {
	query := `
		UPDATE tipster_profiles
		SET display_name = CASE
				WHEN $2 THEN $3
				ELSE display_name
			END,
			bio = CASE
				WHEN $4 THEN $5
				ELSE bio
			END,
			category_slug = CASE
				WHEN $6 THEN $7
				ELSE category_slug
			END,
			updated_at = $8
		WHERE user_id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(
		ctx,
		query,
		update.UserID,
		update.SetDisplayName,
		update.DisplayName,
		update.SetBio,
		update.Bio,
		update.SetCategorySlug,
		update.CategorySlug,
		update.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "tipster_profiles_display_name_key" {
			return ErrDisplayNameTaken
		}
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

func (s *PostgresStore) GetEarningSummaryByUserID(ctx context.Context, userID uuid.UUID) (*EarningSummary, error) {
	query := `
		SELECT
			$1::uuid,
			COALESCE(MAX(currency), ''),
			COALESCE(SUM(gross_amount), 0)::float8,
			COALESCE(SUM(platform_fee_amount), 0)::float8,
			COALESCE(SUM(tipster_amount), 0)::float8,
			COALESCE(SUM(tipster_amount) FILTER (WHERE status = 'available'), 0)::float8,
			COALESCE(SUM(tipster_amount) FILTER (WHERE status = 'pending_payout'), 0)::float8,
			COALESCE(SUM(tipster_amount) FILTER (WHERE status = 'paid'), 0)::float8,
			COALESCE(SUM(tipster_amount) FILTER (WHERE status = 'reversed'), 0)::float8,
			COUNT(*) FILTER (WHERE status = 'available'),
			COUNT(*) FILTER (WHERE status = 'pending_payout'),
			COUNT(*) FILTER (WHERE status = 'paid'),
			COUNT(*) FILTER (WHERE status = 'reversed')
		FROM tipster_earnings
		WHERE tipster_user_id = $1`

	var summary EarningSummary
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&summary.TipsterUserID,
		&summary.Currency,
		&summary.TotalGross,
		&summary.PlatformFees,
		&summary.TotalEarned,
		&summary.AvailableBalance,
		&summary.PendingPayoutAmount,
		&summary.PaidAmount,
		&summary.ReversedAmount,
		&summary.AvailableEntries,
		&summary.PendingPayoutEntries,
		&summary.PaidEntries,
		&summary.ReversedEntries,
	); err != nil {
		return nil, err
	}
	return &summary, nil
}

func (s *PostgresStore) ListEarningsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]EarningEntry, int, error) {
	baseQuery := `
		FROM tipster_earnings te
		INNER JOIN betslips b ON b.id = te.betslip_id
		INNER JOIN users u ON u.id = te.buyer_user_id
		WHERE te.tipster_user_id = $1`
	countQuery := `SELECT COUNT(*) ` + baseQuery
	listQuery := `
		SELECT te.id, te.tipster_user_id, te.purchase_id, te.purchase_request_id, te.betslip_id,
		       b.title, te.buyer_user_id, u.username, te.gross_amount, te.platform_fee_amount,
		       te.tipster_amount, te.currency, te.status, te.earned_at, te.created_at
		` + baseQuery + ` ORDER BY te.earned_at DESC LIMIT $2 OFFSET $3`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx, listQuery, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	entries := []EarningEntry{}
	for rows.Next() {
		var entry EarningEntry
		if err := rows.Scan(
			&entry.ID,
			&entry.TipsterUserID,
			&entry.PurchaseID,
			&entry.PurchaseRequestID,
			&entry.BetslipID,
			&entry.BetslipTitle,
			&entry.BuyerUserID,
			&entry.BuyerUsername,
			&entry.GrossAmount,
			&entry.PlatformFeeAmount,
			&entry.TipsterAmount,
			&entry.Currency,
			&entry.Status,
			&entry.EarnedAt,
			&entry.CreatedAt,
		); err != nil {
			return nil, 0, err
		}
		entries = append(entries, entry)
	}
	return entries, total, rows.Err()
}

func (s *PostgresStore) ListPayoutsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Payout, int, error) {
	baseQuery := `FROM tipster_payouts WHERE tipster_user_id = $1`
	countQuery := `SELECT COUNT(*) ` + baseQuery
	listQuery := `
		SELECT id, tipster_user_id, amount, currency, status, earning_count, paid_at, created_at, updated_at
		` + baseQuery + ` ORDER BY created_at DESC LIMIT $2 OFFSET $3`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, userID).Scan(&total); err != nil {
		return nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx, listQuery, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	payouts := []Payout{}
	for rows.Next() {
		var payout Payout
		if err := rows.Scan(
			&payout.ID,
			&payout.TipsterUserID,
			&payout.Amount,
			&payout.Currency,
			&payout.Status,
			&payout.EarningCount,
			&payout.PaidAt,
			&payout.CreatedAt,
			&payout.UpdatedAt,
		); err != nil {
			return nil, 0, err
		}
		payouts = append(payouts, payout)
	}
	return payouts, total, rows.Err()
}

func (s *PostgresStore) UpdateStatus(ctx context.Context, update StatusUpdate) error {
	query := `
		UPDATE tipster_profiles
		SET status = $2,
			activated_at = CASE
				WHEN $3 IS NOT NULL THEN $3
				ELSE activated_at
			END,
			updated_at = $4
		WHERE user_id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, update.UserID, update.Status, update.ActivatedAt, update.UpdatedAt)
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
