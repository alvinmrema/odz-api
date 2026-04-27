package betslips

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

func (s *PostgresStore) GetBookmakerByID(ctx context.Context, bookmakerID uuid.UUID) (*Bookmaker, error) {
	query := `
		SELECT id, name, code, is_active
		FROM bookmakers
		WHERE id = $1`

	var bookmaker Bookmaker
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, bookmakerID).Scan(
		&bookmaker.ID,
		&bookmaker.Name,
		&bookmaker.Code,
		&bookmaker.IsActive,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBookmakerNotFound
		}
		return nil, err
	}

	return &bookmaker, nil
}

func (s *PostgresStore) GetTipsterPerformanceByUserID(ctx context.Context, userID uuid.UUID) (*TipsterPerformance, error) {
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

	var performance TipsterPerformance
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

func (s *PostgresStore) InsertBetslip(ctx context.Context, betslip CreateBetslip) error {
	query := `
		INSERT INTO betslips (
			id, tipster_user_id, bookmaker_id, title, description, total_odds, stake_price,
			risk_level, sport, status, expires_at, published_at, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query,
		betslip.ID,
		betslip.TipsterUserID,
		betslip.BookmakerID,
		betslip.Title,
		betslip.Description,
		betslip.TotalOdds,
		betslip.StakePrice,
		betslip.RiskLevel,
		betslip.Sport,
		betslip.Status,
		betslip.ExpiresAt,
		betslip.PublishedAt,
		betslip.CreatedAt,
		betslip.UpdatedAt,
	)
	return err
}

func (s *PostgresStore) GetBetslipByIDForTipster(ctx context.Context, betslipID, tipsterUserID uuid.UUID) (*Betslip, error) {
	query := `
		SELECT id, tipster_user_id, bookmaker_id, title, description, total_odds, stake_price,
		       risk_level, sport, status, expires_at, published_at, created_at, updated_at
		FROM betslips
		WHERE id = $1 AND tipster_user_id = $2`

	var betslip Betslip
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, betslipID, tipsterUserID).Scan(
		&betslip.ID,
		&betslip.TipsterUserID,
		&betslip.BookmakerID,
		&betslip.Title,
		&betslip.Description,
		&betslip.TotalOdds,
		&betslip.StakePrice,
		&betslip.RiskLevel,
		&betslip.Sport,
		&betslip.Status,
		&betslip.ExpiresAt,
		&betslip.PublishedAt,
		&betslip.CreatedAt,
		&betslip.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	return &betslip, nil
}

func (s *PostgresStore) GetPublishedBetslipByID(ctx context.Context, betslipID uuid.UUID) (*Betslip, *DiscoveryTipster, *DiscoveryBookmaker, error) {
	query := `
		SELECT b.id, b.tipster_user_id, b.bookmaker_id, b.title, b.description, b.total_odds, b.stake_price,
		       b.risk_level, b.sport, b.status, b.expires_at, b.published_at, b.created_at, b.updated_at,
		       tp.user_id, tp.display_name,
		       bk.id, bk.name, bk.code
		FROM betslips b
		INNER JOIN tipster_profiles tp ON tp.user_id = b.tipster_user_id
		INNER JOIN bookmakers bk ON bk.id = b.bookmaker_id
		WHERE b.id = $1 AND b.status = 'published'`

	var betslip Betslip
	var tipster DiscoveryTipster
	var bookmaker DiscoveryBookmaker

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, betslipID).Scan(
		&betslip.ID,
		&betslip.TipsterUserID,
		&betslip.BookmakerID,
		&betslip.Title,
		&betslip.Description,
		&betslip.TotalOdds,
		&betslip.StakePrice,
		&betslip.RiskLevel,
		&betslip.Sport,
		&betslip.Status,
		&betslip.ExpiresAt,
		&betslip.PublishedAt,
		&betslip.CreatedAt,
		&betslip.UpdatedAt,
		&tipster.UserID,
		&tipster.DisplayName,
		&bookmaker.ID,
		&bookmaker.Name,
		&bookmaker.Code,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil, nil, ErrNotFound
		}
		return nil, nil, nil, err
	}

	return &betslip, &tipster, &bookmaker, nil
}

func (s *PostgresStore) HasSuccessfulPurchase(ctx context.Context, userID, betslipID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS (SELECT 1 FROM purchases WHERE user_id = $1 AND betslip_id = $2)`

	var exists bool
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := s.db.QueryRowContext(ctx, query, userID, betslipID).Scan(&exists); err != nil {
		return false, err
	}
	return exists, nil
}

func (s *PostgresStore) ListPublishedBetslips(ctx context.Context, filter DiscoveryFilter) ([]Betslip, map[uuid.UUID][]Leg, map[uuid.UUID]DiscoveryTipster, map[uuid.UUID]DiscoveryBookmaker, int, error) {
	baseQuery := `
		FROM betslips b
		INNER JOIN tipster_profiles tp ON tp.user_id = b.tipster_user_id
		INNER JOIN bookmakers bk ON bk.id = b.bookmaker_id
		WHERE b.status = 'published' AND b.expires_at > $1`

	args := []any{filter.Now}
	if filter.Query != nil {
		args = append(args, "%"+*filter.Query+"%")
		placeholder := len(args)
		baseQuery += fmt.Sprintf(" AND (b.title ILIKE $%d OR COALESCE(b.description, '') ILIKE $%d)", placeholder, placeholder)
	}
	if filter.BookmakerID != nil {
		args = append(args, *filter.BookmakerID)
		baseQuery += fmt.Sprintf(" AND b.bookmaker_id = $%d", len(args))
	}
	if filter.TipsterUserID != nil {
		args = append(args, *filter.TipsterUserID)
		baseQuery += fmt.Sprintf(" AND b.tipster_user_id = $%d", len(args))
	}
	if filter.Sport != nil {
		args = append(args, *filter.Sport)
		baseQuery += fmt.Sprintf(" AND b.sport = $%d", len(args))
	}
	if filter.RiskLevel != nil {
		args = append(args, *filter.RiskLevel)
		baseQuery += fmt.Sprintf(" AND b.risk_level = $%d", len(args))
	}

	countQuery := `SELECT COUNT(*) ` + baseQuery
	listQuery := `
		SELECT b.id, b.tipster_user_id, b.bookmaker_id, b.title, b.description, b.total_odds, b.stake_price,
		       b.risk_level, b.sport, b.status, b.expires_at, b.published_at, b.created_at, b.updated_at,
		       tp.user_id, tp.display_name,
		       bk.id, bk.name, bk.code ` +
		baseQuery +
		fmt.Sprintf(` ORDER BY b.published_at DESC NULLS LAST, b.created_at DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var total int
	if err := s.db.QueryRowContext(ctx, countQuery, args...).Scan(&total); err != nil {
		return nil, nil, nil, nil, 0, err
	}

	rows, err := s.db.QueryContext(ctx, listQuery, append(args, filter.Limit, filter.Offset)...)
	if err != nil {
		return nil, nil, nil, nil, 0, err
	}
	defer rows.Close()

	betslips := []Betslip{}
	tipstersByBetslip := map[uuid.UUID]DiscoveryTipster{}
	bookmakersByBetslip := map[uuid.UUID]DiscoveryBookmaker{}
	betslipIDs := make([]uuid.UUID, 0)

	for rows.Next() {
		var betslip Betslip
		var tipster DiscoveryTipster
		var bookmaker DiscoveryBookmaker
		if err := rows.Scan(
			&betslip.ID,
			&betslip.TipsterUserID,
			&betslip.BookmakerID,
			&betslip.Title,
			&betslip.Description,
			&betslip.TotalOdds,
			&betslip.StakePrice,
			&betslip.RiskLevel,
			&betslip.Sport,
			&betslip.Status,
			&betslip.ExpiresAt,
			&betslip.PublishedAt,
			&betslip.CreatedAt,
			&betslip.UpdatedAt,
			&tipster.UserID,
			&tipster.DisplayName,
			&bookmaker.ID,
			&bookmaker.Name,
			&bookmaker.Code,
		); err != nil {
			return nil, nil, nil, nil, 0, err
		}
		betslips = append(betslips, betslip)
		tipstersByBetslip[betslip.ID] = tipster
		bookmakersByBetslip[betslip.ID] = bookmaker
		betslipIDs = append(betslipIDs, betslip.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, nil, 0, err
	}

	legsByBetslip, err := s.listLegsForBetslips(ctx, betslipIDs)
	if err != nil {
		return nil, nil, nil, nil, 0, err
	}

	return betslips, legsByBetslip, tipstersByBetslip, bookmakersByBetslip, total, nil
}

func (s *PostgresStore) DeleteDraftBetslip(ctx context.Context, betslipID, tipsterUserID uuid.UUID) error {
	query := `DELETE FROM betslips WHERE id = $1 AND tipster_user_id = $2 AND status = 'draft'`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, betslipID, tipsterUserID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotDraft
	}

	return nil
}

func (s *PostgresStore) UpdateBetslipDraft(ctx context.Context, update BetslipUpdate) error {
	query := `
		UPDATE betslips
		SET bookmaker_id = CASE WHEN $3 THEN $4 ELSE bookmaker_id END,
			title = CASE WHEN $5 THEN $6 ELSE title END,
			description = CASE WHEN $7 THEN $8 ELSE description END,
			total_odds = CASE WHEN $9 THEN $10 ELSE total_odds END,
			stake_price = CASE WHEN $11 THEN $12 ELSE stake_price END,
			risk_level = CASE WHEN $13 THEN $14 ELSE risk_level END,
			sport = CASE WHEN $15 THEN $16 ELSE sport END,
			expires_at = CASE WHEN $17 THEN $18 ELSE expires_at END,
			updated_at = $19
		WHERE id = $1 AND tipster_user_id = $2 AND status = 'draft'`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query,
		update.ID,
		update.TipsterUserID,
		update.SetBookmakerID,
		update.BookmakerID,
		update.SetTitle,
		update.Title,
		update.SetDescription,
		update.Description,
		update.SetTotalOdds,
		update.TotalOdds,
		update.SetStakePrice,
		update.StakePrice,
		update.SetRiskLevel,
		update.RiskLevel,
		update.SetSport,
		update.Sport,
		update.SetExpiresAt,
		update.ExpiresAt,
		update.UpdatedAt,
	)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotDraft
	}

	return nil
}

func (s *PostgresStore) PublishBetslip(ctx context.Context, update PublishUpdate) error {
	query := `
		UPDATE betslips
		SET status = $3,
			published_at = $4,
			updated_at = $5
		WHERE id = $1 AND tipster_user_id = $2 AND status = 'draft'`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, update.ID, update.TipsterUserID, update.Status, update.PublishedAt, update.UpdatedAt)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrNotDraft
	}

	return nil
}

func (s *PostgresStore) ListLegs(ctx context.Context, betslipID uuid.UUID) ([]Leg, error) {
	query := `
		SELECT id, betslip_id, position, event_name, market_type, selection, odds, event_starts_at, created_at
		FROM betslip_legs
		WHERE betslip_id = $1
		ORDER BY position ASC`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, query, betslipID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	legs := []Leg{}
	for rows.Next() {
		var leg Leg
		if err := rows.Scan(
			&leg.ID,
			&leg.BetslipID,
			&leg.Position,
			&leg.EventName,
			&leg.MarketType,
			&leg.Selection,
			&leg.Odds,
			&leg.EventStartsAt,
			&leg.CreatedAt,
		); err != nil {
			return nil, err
		}
		legs = append(legs, leg)
	}

	return legs, rows.Err()
}

func (s *PostgresStore) listLegsForBetslips(ctx context.Context, betslipIDs []uuid.UUID) (map[uuid.UUID][]Leg, error) {
	legsByBetslip := make(map[uuid.UUID][]Leg, len(betslipIDs))
	if len(betslipIDs) == 0 {
		return legsByBetslip, nil
	}

	placeholders := make([]string, 0, len(betslipIDs))
	args := make([]any, 0, len(betslipIDs))
	for idx, betslipID := range betslipIDs {
		placeholders = append(placeholders, fmt.Sprintf("$%d", idx+1))
		args = append(args, betslipID)
	}

	query := `
		SELECT id, betslip_id, position, event_name, market_type, selection, odds, event_starts_at, created_at
		FROM betslip_legs
		WHERE betslip_id IN (` + strings.Join(placeholders, ",") + `)
		ORDER BY betslip_id ASC, position ASC`

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var leg Leg
		if err := rows.Scan(
			&leg.ID,
			&leg.BetslipID,
			&leg.Position,
			&leg.EventName,
			&leg.MarketType,
			&leg.Selection,
			&leg.Odds,
			&leg.EventStartsAt,
			&leg.CreatedAt,
		); err != nil {
			return nil, err
		}
		legsByBetslip[leg.BetslipID] = append(legsByBetslip[leg.BetslipID], leg)
	}

	return legsByBetslip, rows.Err()
}

func (s *PostgresStore) CountLegs(ctx context.Context, betslipID uuid.UUID) (int, error) {
	query := `SELECT COUNT(*) FROM betslip_legs WHERE betslip_id = $1`
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var count int
	if err := s.db.QueryRowContext(ctx, query, betslipID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (s *PostgresStore) InsertLeg(ctx context.Context, leg CreateLeg) error {
	query := `
		INSERT INTO betslip_legs (
			id, betslip_id, position, event_name, market_type, selection, odds, event_starts_at, created_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query,
		leg.ID,
		leg.BetslipID,
		leg.Position,
		leg.EventName,
		leg.MarketType,
		leg.Selection,
		leg.Odds,
		leg.EventStartsAt,
		leg.CreatedAt,
	)
	if err != nil {
		return mapLegConstraintError(err)
	}
	return nil
}

func (s *PostgresStore) GetLegByID(ctx context.Context, legID, betslipID uuid.UUID) (*Leg, error) {
	query := `
		SELECT id, betslip_id, position, event_name, market_type, selection, odds, event_starts_at, created_at
		FROM betslip_legs
		WHERE id = $1 AND betslip_id = $2`

	var leg Leg
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, legID, betslipID).Scan(
		&leg.ID,
		&leg.BetslipID,
		&leg.Position,
		&leg.EventName,
		&leg.MarketType,
		&leg.Selection,
		&leg.Odds,
		&leg.EventStartsAt,
		&leg.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrLegNotFound
		}
		return nil, err
	}
	return &leg, nil
}

func (s *PostgresStore) UpdateLeg(ctx context.Context, update LegUpdate) error {
	query := `
		UPDATE betslip_legs
		SET position = CASE WHEN $3 THEN $4 ELSE position END,
			event_name = CASE WHEN $5 THEN $6 ELSE event_name END,
			market_type = CASE WHEN $7 THEN $8 ELSE market_type END,
			selection = CASE WHEN $9 THEN $10 ELSE selection END,
			odds = CASE WHEN $11 THEN $12 ELSE odds END,
			event_starts_at = CASE WHEN $13 THEN $14 ELSE event_starts_at END
		WHERE id = $1 AND betslip_id = $2`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query,
		update.ID,
		update.BetslipID,
		update.SetPosition,
		update.Position,
		update.SetEventName,
		update.EventName,
		update.SetMarketType,
		update.MarketType,
		update.SetSelection,
		update.Selection,
		update.SetOdds,
		update.Odds,
		update.SetEventStartsAt,
		update.EventStartsAt,
	)
	if err != nil {
		return mapLegConstraintError(err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrLegNotFound
	}
	return nil
}

func (s *PostgresStore) DeleteLeg(ctx context.Context, legID, betslipID uuid.UUID) error {
	query := `DELETE FROM betslip_legs WHERE id = $1 AND betslip_id = $2`
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, legID, betslipID)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrLegNotFound
	}
	return nil
}

func mapLegConstraintError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "betslip_legs_betslip_position_unique" {
		return ErrLegPositionTaken
	}
	return err
}
