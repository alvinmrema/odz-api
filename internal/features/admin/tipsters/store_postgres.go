package admintipsters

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

func (s *PostgresStore) GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error) {
	query := `
		SELECT id, username, phone, email, email_verified, status
		FROM users
		WHERE id = $1`

	var user User

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, userID).Scan(
		&user.ID,
		&user.Username,
		&user.Phone,
		&user.Email,
		&user.EmailVerified,
		&user.Status,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (s *PostgresStore) GetByUserID(ctx context.Context, userID uuid.UUID) (*TipsterProfile, error) {
	query := `
		SELECT tp.user_id, tp.display_name, tp.bio, tp.category_slug, tp.verified, tp.status,
		       tp.issued_at, tp.activated_at, tp.created_at, tp.updated_at,
		       u.id, u.username, u.phone, u.email, u.email_verified, u.status
		FROM tipster_profiles tp
		INNER JOIN users u ON u.id = tp.user_id
		WHERE tp.user_id = $1`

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
		&profile.User.ID,
		&profile.User.Username,
		&profile.User.Phone,
		&profile.User.Email,
		&profile.User.EmailVerified,
		&profile.User.Status,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &profile, nil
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
		),
		sales_stats AS (
			SELECT
				COUNT(p.id) AS total_purchases,
				COALESCE(SUM(p.amount), 0)::float8 AS total_revenue
			FROM purchases p
			INNER JOIN betslips b ON b.id = p.betslip_id
			WHERE b.tipster_user_id = $1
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
			)::float8,
			COALESCE(ss.total_purchases, 0),
			COALESCE(ss.total_revenue, 0)
		FROM betslip_stats bs
		CROSS JOIN leg_stats ls
		CROSS JOIN recent_form rf
		CROSS JOIN sales_stats ss`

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
		&performance.TotalPurchases,
		&performance.TotalRevenue,
	); err != nil {
		return nil, err
	}
	performance.RecentForm = splitRecentForm(recentForm)

	return &performance, nil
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

func (s *PostgresStore) CreatePayout(ctx context.Context, payout CreatePayout) (*Payout, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	query := `
		WITH selected AS (
			SELECT id, tipster_amount, currency
			FROM tipster_earnings
			WHERE tipster_user_id = $2 AND status = 'available'
			ORDER BY earned_at ASC
			FOR UPDATE
		),
		inserted AS (
			INSERT INTO tipster_payouts (
				id, tipster_user_id, amount, currency, status, earning_count,
				created_by_admin_id, created_at, updated_at
			)
			SELECT
				$1, $2, COALESCE(SUM(tipster_amount), 0), COALESCE(MAX(currency), ''),
				'pending', COUNT(*), $3, $4, $5
			FROM selected
			HAVING COUNT(*) > 0
			RETURNING id, tipster_user_id, amount, currency, status, earning_count,
			          created_by_admin_id, paid_by_admin_id, paid_at, created_at, updated_at
		),
		updated AS (
			UPDATE tipster_earnings
			SET status = 'pending_payout',
			    payout_id = (SELECT id FROM inserted)
			WHERE id IN (SELECT id FROM selected)
			RETURNING id
		)
		SELECT id, tipster_user_id, amount, currency, status, earning_count,
		       created_by_admin_id, paid_by_admin_id, paid_at, created_at, updated_at
		FROM inserted`

	created, err := scanPayout(tx.QueryRowContext(
		ctx,
		query,
		payout.ID,
		payout.TipsterUserID,
		payout.CreatedByAdminID,
		payout.CreatedAt,
		payout.UpdatedAt,
	))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNoAvailableEarnings
		}
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return created, nil
}

func (s *PostgresStore) GetPayoutByID(ctx context.Context, payoutID uuid.UUID) (*Payout, error) {
	query := `
		SELECT id, tipster_user_id, amount, currency, status, earning_count,
		       created_by_admin_id, paid_by_admin_id, paid_at, created_at, updated_at
		FROM tipster_payouts
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	payout, err := scanPayout(s.db.QueryRowContext(ctx, query, payoutID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPayoutNotFound
		}
		return nil, err
	}
	return payout, nil
}

func (s *PostgresStore) ListPayoutsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Payout, int, error) {
	baseQuery := `FROM tipster_payouts WHERE tipster_user_id = $1`
	countQuery := `SELECT COUNT(*) ` + baseQuery
	listQuery := `
		SELECT id, tipster_user_id, amount, currency, status, earning_count,
		       created_by_admin_id, paid_by_admin_id, paid_at, created_at, updated_at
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
		payout, err := scanPayout(rows)
		if err != nil {
			return nil, 0, err
		}
		payouts = append(payouts, *payout)
	}
	return payouts, total, rows.Err()
}

func (s *PostgresStore) MarkPayoutPaid(ctx context.Context, payoutID, adminID uuid.UUID, paidAt time.Time) (*Payout, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM tipster_payouts WHERE id = $1 FOR UPDATE`, payoutID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPayoutNotFound
		}
		return nil, err
	}
	if status != "pending" {
		return nil, ErrPayoutNotPending
	}

	payout, err := scanPayout(tx.QueryRowContext(ctx, `
		UPDATE tipster_payouts
		SET status = 'paid',
		    paid_by_admin_id = $2,
		    paid_at = $3,
		    updated_at = $3
		WHERE id = $1
		RETURNING id, tipster_user_id, amount, currency, status, earning_count,
		          created_by_admin_id, paid_by_admin_id, paid_at, created_at, updated_at`,
		payoutID,
		adminID,
		paidAt,
	))
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tipster_earnings
		SET status = 'paid'
		WHERE payout_id = $1 AND status = 'pending_payout'`,
		payoutID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return payout, nil
}

func (s *PostgresStore) CancelPayout(ctx context.Context, payoutID uuid.UUID, cancelledAt time.Time) (*Payout, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	var status string
	if err := tx.QueryRowContext(ctx, `SELECT status FROM tipster_payouts WHERE id = $1 FOR UPDATE`, payoutID).Scan(&status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrPayoutNotFound
		}
		return nil, err
	}
	if status != "pending" {
		return nil, ErrPayoutNotPending
	}

	payout, err := scanPayout(tx.QueryRowContext(ctx, `
		UPDATE tipster_payouts
		SET status = 'cancelled',
		    updated_at = $2
		WHERE id = $1
		RETURNING id, tipster_user_id, amount, currency, status, earning_count,
		          created_by_admin_id, paid_by_admin_id, paid_at, created_at, updated_at`,
		payoutID,
		cancelledAt,
	))
	if err != nil {
		return nil, err
	}
	if _, err := tx.ExecContext(ctx, `
		UPDATE tipster_earnings
		SET status = 'available',
		    payout_id = NULL
		WHERE payout_id = $1 AND status = 'pending_payout'`,
		payoutID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return payout, nil
}

func (s *PostgresStore) List(ctx context.Context, filter ListFilter) ([]TipsterProfile, int, error) {
	baseQuery := `
		FROM tipster_profiles tp
		INNER JOIN users u ON u.id = tp.user_id`
	conditions := []string{}
	args := []any{}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		conditions = append(conditions, fmt.Sprintf("tp.status = $%d", len(args)))
	}
	if filter.Query != nil {
		args = append(args, "%"+*filter.Query+"%")
		placeholder := len(args)
		conditions = append(conditions, fmt.Sprintf(
			"(tp.display_name ILIKE $%d OR COALESCE(tp.category_slug, '') ILIKE $%d OR u.username ILIKE $%d OR u.phone ILIKE $%d OR COALESCE(u.email, '') ILIKE $%d)",
			placeholder,
			placeholder,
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
		SELECT tp.user_id, tp.display_name, tp.bio, tp.category_slug, tp.verified, tp.status,
		       tp.issued_at, tp.activated_at, tp.created_at, tp.updated_at,
		       u.id, u.username, u.phone, u.email, u.email_verified, u.status
		` + baseQuery +
		fmt.Sprintf(` ORDER BY tp.created_at DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)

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

	profiles := []TipsterProfile{}
	for rows.Next() {
		var profile TipsterProfile
		if err := rows.Scan(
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
			&profile.User.ID,
			&profile.User.Username,
			&profile.User.Phone,
			&profile.User.Email,
			&profile.User.EmailVerified,
			&profile.User.Status,
		); err != nil {
			return nil, 0, err
		}
		profiles = append(profiles, profile)
	}

	return profiles, total, rows.Err()
}

func (s *PostgresStore) Insert(ctx context.Context, profile CreateProfile) error {
	query := `
		INSERT INTO tipster_profiles (
			user_id,
			display_name,
			bio,
			category_slug,
			verified,
			status,
			issued_at,
			activated_at,
			created_at,
			updated_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(
		ctx,
		query,
		profile.UserID,
		profile.DisplayName,
		profile.Bio,
		profile.CategorySlug,
		profile.Verified,
		profile.Status,
		profile.IssuedAt,
		profile.ActivatedAt,
		profile.CreatedAt,
		profile.UpdatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			switch {
			case pgErr.Code == "23505" && pgErr.ConstraintName == "tipster_profiles_pkey":
				return ErrTipsterAlreadyExists
			case pgErr.Code == "23505" && pgErr.ConstraintName == "tipster_profiles_display_name_key":
				return ErrDisplayNameTaken
			case pgErr.Code == "23503":
				return ErrUserNotFound
			}
		}
		return err
	}

	return nil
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

func nullIfBlank(value *string) *string {
	if value == nil {
		return nil
	}
	if strings.TrimSpace(*value) == "" {
		return nil
	}
	return value
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanPayout(scanner rowScanner) (*Payout, error) {
	var payout Payout
	err := scanner.Scan(
		&payout.ID,
		&payout.TipsterUserID,
		&payout.Amount,
		&payout.Currency,
		&payout.Status,
		&payout.EarningCount,
		&payout.CreatedByAdminID,
		&payout.PaidByAdminID,
		&payout.PaidAt,
		&payout.CreatedAt,
		&payout.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &payout, nil
}

func splitRecentForm(value string) []string {
	if strings.TrimSpace(value) == "" {
		return []string{}
	}
	return strings.Split(value, ",")
}
