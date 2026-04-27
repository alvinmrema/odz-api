package adminfinance

import (
	"context"
	"database/sql"
	"time"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) GetSummary(ctx context.Context, filter DateRangeFilter) (*Summary, error) {
	query := `
		WITH earnings AS (
			SELECT
				COALESCE(SUM(gross_amount), 0)::float8 AS gross_sales,
				COALESCE(SUM(platform_fee_amount), 0)::float8 AS platform_fees,
				COALESCE(SUM(tipster_amount), 0)::float8 AS tipster_earnings,
				COALESCE(SUM(tipster_amount) FILTER (WHERE status = 'available'), 0)::float8 AS available_balance,
				COALESCE(SUM(tipster_amount) FILTER (WHERE status = 'pending_payout'), 0)::float8 AS pending_payout_amount,
				COALESCE(SUM(tipster_amount) FILTER (WHERE status = 'reversed'), 0)::float8 AS reversed_amount,
				COUNT(DISTINCT purchase_id) AS purchase_count,
				COUNT(*) AS earning_entry_count
			FROM tipster_earnings
			WHERE ($1::timestamptz IS NULL OR earned_at >= $1)
			  AND ($2::timestamptz IS NULL OR earned_at <= $2)
		),
		payouts AS (
			SELECT
				COALESCE(SUM(amount) FILTER (
					WHERE status = 'paid'
					  AND paid_at IS NOT NULL
					  AND ($1::timestamptz IS NULL OR paid_at >= $1)
					  AND ($2::timestamptz IS NULL OR paid_at <= $2)
				), 0)::float8 AS paid_payout_amount,
				COUNT(*) FILTER (
					WHERE status = 'pending'
					  AND ($1::timestamptz IS NULL OR created_at >= $1)
					  AND ($2::timestamptz IS NULL OR created_at <= $2)
				) AS pending_payout_count,
				COUNT(*) FILTER (
					WHERE status = 'paid'
					  AND paid_at IS NOT NULL
					  AND ($1::timestamptz IS NULL OR paid_at >= $1)
					  AND ($2::timestamptz IS NULL OR paid_at <= $2)
				) AS paid_payout_count
			FROM tipster_payouts
		)
		SELECT
			earnings.gross_sales,
			earnings.platform_fees,
			earnings.tipster_earnings,
			earnings.available_balance,
			earnings.pending_payout_amount,
			payouts.paid_payout_amount,
			earnings.reversed_amount,
			earnings.purchase_count,
			earnings.earning_entry_count,
			payouts.pending_payout_count,
			payouts.paid_payout_count
		FROM earnings
		CROSS JOIN payouts`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var summary Summary
	if err := s.db.QueryRowContext(ctx, query, filter.From, filter.To).Scan(
		&summary.GrossSales,
		&summary.PlatformFees,
		&summary.TipsterEarnings,
		&summary.AvailableBalance,
		&summary.PendingPayoutAmount,
		&summary.PaidPayoutAmount,
		&summary.ReversedAmount,
		&summary.PurchaseCount,
		&summary.EarningEntryCount,
		&summary.PendingPayoutCount,
		&summary.PaidPayoutCount,
	); err != nil {
		return nil, err
	}
	return &summary, nil
}

func (s *PostgresStore) ListTopTipsters(ctx context.Context, filter TopTipstersFilter) ([]TopTipster, error) {
	query := `
		WITH earning_stats AS (
			SELECT
				tipster_user_id,
				COALESCE(SUM(gross_amount), 0)::float8 AS gross_sales,
				COALESCE(SUM(platform_fee_amount), 0)::float8 AS platform_fees,
				COALESCE(SUM(tipster_amount), 0)::float8 AS tipster_earnings,
				COUNT(DISTINCT purchase_id) AS purchase_count,
				COALESCE(SUM(tipster_amount) FILTER (WHERE status = 'available'), 0)::float8 AS available_balance,
				COALESCE(SUM(tipster_amount) FILTER (WHERE status = 'pending_payout'), 0)::float8 AS pending_payout_amount,
				COALESCE(SUM(tipster_amount) FILTER (WHERE status = 'paid'), 0)::float8 AS paid_amount
			FROM tipster_earnings
			WHERE ($1::timestamptz IS NULL OR earned_at >= $1)
			  AND ($2::timestamptz IS NULL OR earned_at <= $2)
			GROUP BY tipster_user_id
		),
		betslip_stats AS (
			SELECT
				tipster_user_id,
				COUNT(*) FILTER (WHERE published_at IS NOT NULL AND result_status IN ('won', 'lost', 'void')) AS settled_betslips,
				COUNT(*) FILTER (WHERE published_at IS NOT NULL AND result_status = 'won') AS won_betslips,
				COUNT(*) FILTER (WHERE published_at IS NOT NULL AND result_status = 'lost') AS lost_betslips,
				COUNT(*) FILTER (WHERE published_at IS NOT NULL AND result_status = 'void') AS void_betslips,
				COUNT(*) FILTER (WHERE published_at IS NOT NULL AND result_status IN ('won', 'lost')) AS decisive_betslips
			FROM betslips
			GROUP BY tipster_user_id
		)
		SELECT
			es.tipster_user_id,
			tp.display_name,
			u.username,
			es.gross_sales,
			es.platform_fees,
			es.tipster_earnings,
			es.purchase_count,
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
			es.available_balance,
			es.pending_payout_amount,
			es.paid_amount
		FROM earning_stats es
		INNER JOIN tipster_profiles tp ON tp.user_id = es.tipster_user_id
		INNER JOIN users u ON u.id = es.tipster_user_id
		LEFT JOIN betslip_stats bs ON bs.tipster_user_id = es.tipster_user_id
		ORDER BY es.tipster_earnings DESC, es.gross_sales DESC
		LIMIT $3`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, query, filter.From, filter.To, filter.Limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tipsters := []TopTipster{}
	for rows.Next() {
		var tipster TopTipster
		if err := rows.Scan(
			&tipster.TipsterUserID,
			&tipster.DisplayName,
			&tipster.Username,
			&tipster.GrossSales,
			&tipster.PlatformFees,
			&tipster.TipsterEarnings,
			&tipster.PurchaseCount,
			&tipster.SettledBetslips,
			&tipster.WonBetslips,
			&tipster.LostBetslips,
			&tipster.VoidBetslips,
			&tipster.BetslipWinRate,
			&tipster.AvailableBalance,
			&tipster.PendingPayoutAmount,
			&tipster.PaidAmount,
		); err != nil {
			return nil, err
		}
		tipsters = append(tipsters, tipster)
	}
	return tipsters, rows.Err()
}
