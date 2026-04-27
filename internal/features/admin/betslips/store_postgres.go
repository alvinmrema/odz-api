package adminbetslips

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

type PostgresStore struct {
	db *sql.DB
}

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) List(ctx context.Context, filter ListFilter) ([]BetslipRecord, int, error) {
	baseQuery := `
		FROM betslips b
		INNER JOIN tipster_profiles tp ON tp.user_id = b.tipster_user_id
		INNER JOIN bookmakers bk ON bk.id = b.bookmaker_id
		WHERE 1 = 1`

	args := []any{}
	if filter.Query != nil {
		args = append(args, "%"+*filter.Query+"%")
		placeholder := len(args)
		baseQuery += fmt.Sprintf(
			" AND (b.title ILIKE $%d OR COALESCE(b.description, '') ILIKE $%d OR tp.display_name ILIKE $%d OR bk.name ILIKE $%d)",
			placeholder, placeholder, placeholder, placeholder,
		)
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		baseQuery += fmt.Sprintf(" AND b.status = $%d", len(args))
	}
	if filter.ResultStatus != nil {
		args = append(args, *filter.ResultStatus)
		baseQuery += fmt.Sprintf(" AND b.result_status = $%d", len(args))
	}

	countQuery := `SELECT COUNT(*) ` + baseQuery
	listQuery := `
		SELECT b.id, b.tipster_user_id, b.bookmaker_id, b.title, b.description, b.total_odds, b.stake_price,
		       b.risk_level, b.sport, b.status, b.result_status, b.expires_at, b.published_at, b.settled_at,
		       b.settled_by_admin_id, b.created_at, b.updated_at,
		       tp.user_id, tp.display_name,
		       bk.id, bk.name, bk.code ` +
		baseQuery +
		fmt.Sprintf(` ORDER BY b.created_at DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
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

	records := []BetslipRecord{}
	betslipIDs := make([]uuid.UUID, 0)
	for rows.Next() {
		var record BetslipRecord
		if err := rows.Scan(
			&record.Betslip.ID,
			&record.Betslip.TipsterUserID,
			&record.Betslip.BookmakerID,
			&record.Betslip.Title,
			&record.Betslip.Description,
			&record.Betslip.TotalOdds,
			&record.Betslip.StakePrice,
			&record.Betslip.RiskLevel,
			&record.Betslip.Sport,
			&record.Betslip.Status,
			&record.Betslip.ResultStatus,
			&record.Betslip.ExpiresAt,
			&record.Betslip.PublishedAt,
			&record.Betslip.SettledAt,
			&record.Betslip.SettledByAdminID,
			&record.Betslip.CreatedAt,
			&record.Betslip.UpdatedAt,
			&record.Tipster.UserID,
			&record.Tipster.DisplayName,
			&record.Bookmaker.ID,
			&record.Bookmaker.Name,
			&record.Bookmaker.Code,
		); err != nil {
			return nil, 0, err
		}
		records = append(records, record)
		betslipIDs = append(betslipIDs, record.Betslip.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	legsByBetslip, err := s.listLegsForBetslips(ctx, betslipIDs)
	if err != nil {
		return nil, 0, err
	}
	for idx := range records {
		records[idx].Legs = legsByBetslip[records[idx].Betslip.ID]
	}

	return records, total, nil
}

func (s *PostgresStore) GetByID(ctx context.Context, betslipID uuid.UUID) (*BetslipRecord, error) {
	query := `
		SELECT b.id, b.tipster_user_id, b.bookmaker_id, b.title, b.description, b.total_odds, b.stake_price,
		       b.risk_level, b.sport, b.status, b.result_status, b.expires_at, b.published_at, b.settled_at,
		       b.settled_by_admin_id, b.created_at, b.updated_at,
		       tp.user_id, tp.display_name,
		       bk.id, bk.name, bk.code
		FROM betslips b
		INNER JOIN tipster_profiles tp ON tp.user_id = b.tipster_user_id
		INNER JOIN bookmakers bk ON bk.id = b.bookmaker_id
		WHERE b.id = $1`

	var record BetslipRecord
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, betslipID).Scan(
		&record.Betslip.ID,
		&record.Betslip.TipsterUserID,
		&record.Betslip.BookmakerID,
		&record.Betslip.Title,
		&record.Betslip.Description,
		&record.Betslip.TotalOdds,
		&record.Betslip.StakePrice,
		&record.Betslip.RiskLevel,
		&record.Betslip.Sport,
		&record.Betslip.Status,
		&record.Betslip.ResultStatus,
		&record.Betslip.ExpiresAt,
		&record.Betslip.PublishedAt,
		&record.Betslip.SettledAt,
		&record.Betslip.SettledByAdminID,
		&record.Betslip.CreatedAt,
		&record.Betslip.UpdatedAt,
		&record.Tipster.UserID,
		&record.Tipster.DisplayName,
		&record.Bookmaker.ID,
		&record.Bookmaker.Name,
		&record.Bookmaker.Code,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	legsByBetslip, err := s.listLegsForBetslips(ctx, []uuid.UUID{betslipID})
	if err != nil {
		return nil, err
	}
	record.Legs = legsByBetslip[betslipID]

	return &record, nil
}

func (s *PostgresStore) ApplyLegSettlement(ctx context.Context, update SettlementUpdate) (*BetslipRecord, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	legResult, legSettledAt, legSettledBy := settlementColumns(update.ResultStatus, update.SettledAt, update.SettledByAdminID)
	result, err := tx.ExecContext(
		ctx,
		`UPDATE betslip_legs
		 SET result_status = $3, settled_at = $4, settled_by_admin_id = $5
		 WHERE id = $1 AND betslip_id = $2`,
		update.LegID,
		update.BetslipID,
		legResult,
		legSettledAt,
		legSettledBy,
	)
	if err != nil {
		return nil, err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return nil, err
	}
	if rowsAffected == 0 {
		return nil, ErrLegNotFound
	}

	legs, err := listLegsTx(ctx, tx, update.BetslipID)
	if err != nil {
		return nil, err
	}
	if len(legs) == 0 {
		return nil, ErrNotFound
	}

	derived := deriveBetslipSettlement(legs)
	resultStatus, settledAt, settledBy := settlementColumns(derived.ResultStatus, derived.SettledAt, derived.SettledByAdminID)
	if _, err := tx.ExecContext(
		ctx,
		`UPDATE betslips
		 SET result_status = $2, settled_at = $3, settled_by_admin_id = $4, updated_at = $5
		 WHERE id = $1`,
		update.BetslipID,
		resultStatus,
		settledAt,
		settledBy,
		time.Now().UTC(),
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return s.GetByID(ctx, update.BetslipID)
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

func listLegsTx(ctx context.Context, tx *sql.Tx, betslipID uuid.UUID) ([]Leg, error) {
	rows, err := tx.QueryContext(
		ctx,
		`SELECT id, betslip_id, position, event_name, market_type, selection, odds, event_starts_at,
		        result_status, settled_at, settled_by_admin_id, created_at
		 FROM betslip_legs
		 WHERE betslip_id = $1
		 ORDER BY position ASC`,
		betslipID,
	)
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
			&leg.ResultStatus,
			&leg.SettledAt,
			&leg.SettledByAdminID,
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
		SELECT id, betslip_id, position, event_name, market_type, selection, odds, event_starts_at,
		       result_status, settled_at, settled_by_admin_id, created_at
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
			&leg.ResultStatus,
			&leg.SettledAt,
			&leg.SettledByAdminID,
			&leg.CreatedAt,
		); err != nil {
			return nil, err
		}
		legsByBetslip[leg.BetslipID] = append(legsByBetslip[leg.BetslipID], leg)
	}

	return legsByBetslip, rows.Err()
}

func settlementColumns(result ResultStatus, settledAt *time.Time, settledBy *uuid.UUID) (ResultStatus, *time.Time, *uuid.UUID) {
	if result == ResultPending {
		return ResultPending, nil, nil
	}
	return result, settledAt, settledBy
}

func deriveBetslipSettlement(legs []Leg) DerivedSettlement {
	hasWon := false
	hasLost := false
	allVoid := true

	var latestSettledAt *time.Time
	var latestSettledBy *uuid.UUID

	for _, leg := range legs {
		switch leg.ResultStatus {
		case ResultPending:
			return DerivedSettlement{ResultStatus: ResultPending}
		case ResultWon:
			hasWon = true
			allVoid = false
		case ResultLost:
			hasLost = true
			allVoid = false
		case ResultVoid:
		}
		if leg.SettledAt != nil && (latestSettledAt == nil || leg.SettledAt.After(*latestSettledAt)) {
			latestSettledAt = leg.SettledAt
			latestSettledBy = leg.SettledByAdminID
		}
	}

	if allVoid {
		return DerivedSettlement{ResultStatus: ResultVoid, SettledAt: latestSettledAt, SettledByAdminID: latestSettledBy}
	}
	if hasLost {
		return DerivedSettlement{ResultStatus: ResultLost, SettledAt: latestSettledAt, SettledByAdminID: latestSettledBy}
	}
	if hasWon {
		return DerivedSettlement{ResultStatus: ResultWon, SettledAt: latestSettledAt, SettledByAdminID: latestSettledBy}
	}
	return DerivedSettlement{ResultStatus: ResultPending}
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
