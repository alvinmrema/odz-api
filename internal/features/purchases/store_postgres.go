package purchases

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type PostgresStore struct {
	db *sql.DB
}

const purchaseRequestSelectColumns = `
	id, user_id, betslip_id, phone_number, mno, amount, currency, status, provider,
	provider_reference, provider_transaction_id, failure_reason, requested_at, confirmed_at,
	failed_at, expires_at, last_reconciled_at, reconciliation_attempts, reconciliation_error,
	created_at, updated_at`

func NewPostgresStore(db *sql.DB) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) GetUserByID(ctx context.Context, userID uuid.UUID) (*User, error) {
	query := `SELECT id, status FROM users WHERE id = $1`

	var user User
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, userID).Scan(&user.ID, &user.Status)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &user, nil
}

func (s *PostgresStore) GetPurchasableBetslipByID(ctx context.Context, betslipID uuid.UUID, now time.Time) (*Betslip, error) {
	query := `
		SELECT id, title, stake_price, expires_at
		FROM betslips
		WHERE id = $1 AND status = 'published' AND expires_at > $2`

	var betslip Betslip
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	err := s.db.QueryRowContext(ctx, query, betslipID, now).Scan(
		&betslip.ID,
		&betslip.Title,
		&betslip.StakePrice,
		&betslip.ExpiresAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrBetslipNotAvailable
		}
		return nil, err
	}
	return &betslip, nil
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

func (s *PostgresStore) InsertPurchaseRequest(ctx context.Context, request CreatePurchaseRequest) error {
	query := `
		INSERT INTO purchase_requests (
			id, user_id, betslip_id, phone_number, mno, amount, currency, status, provider,
			provider_reference, requested_at, expires_at, created_at, updated_at
		)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(
		ctx,
		query,
		request.ID,
		request.UserID,
		request.BetslipID,
		request.PhoneNumber,
		request.MNO,
		request.Amount,
		request.Currency,
		request.Status,
		request.Provider,
		request.ProviderReference,
		request.RequestedAt,
		request.ExpiresAt,
		request.CreatedAt,
		request.UpdatedAt,
	)
	return err
}

func (s *PostgresStore) GetPurchaseRequestByIDForUser(ctx context.Context, purchaseRequestID, userID uuid.UUID) (*PurchaseRequest, error) {
	query := `SELECT ` + purchaseRequestSelectColumns + `
		FROM purchase_requests
		WHERE id = $1 AND user_id = $2`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	record, err := scanPurchaseRequest(s.db.QueryRowContext(ctx, query, purchaseRequestID, userID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return record, nil
}

func (s *PostgresStore) GetPurchaseRequestByID(ctx context.Context, purchaseRequestID uuid.UUID) (*PurchaseRequest, error) {
	query := `SELECT ` + purchaseRequestSelectColumns + `
		FROM purchase_requests
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	record, err := scanPurchaseRequest(s.db.QueryRowContext(ctx, query, purchaseRequestID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return record, nil
}

func (s *PostgresStore) GetPurchaseRequestByProviderReference(ctx context.Context, providerReference string) (*PurchaseRequest, error) {
	query := `SELECT ` + purchaseRequestSelectColumns + `
		FROM purchase_requests
		WHERE provider_reference = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	record, err := scanPurchaseRequest(s.db.QueryRowContext(ctx, query, providerReference))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return record, nil
}

func (s *PostgresStore) ListPurchaseRequestsByUserID(ctx context.Context, userID uuid.UUID, filter ListFilter) ([]PurchaseRequest, int, error) {
	baseQuery := `FROM purchase_requests WHERE user_id = $1`
	args := []any{userID}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		baseQuery += fmt.Sprintf(" AND status = $%d", len(args))
	}

	countQuery := `SELECT COUNT(*) ` + baseQuery
	listQuery := `
		SELECT ` + purchaseRequestSelectColumns + `
		` + baseQuery + fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)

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

	records := []PurchaseRequest{}
	for rows.Next() {
		record, err := scanPurchaseRequest(rows)
		if err != nil {
			return nil, 0, err
		}
		records = append(records, *record)
	}
	return records, total, rows.Err()
}

func (s *PostgresStore) ListReconciliationCandidates(ctx context.Context, staleBefore time.Time, limit int) ([]PurchaseRequest, error) {
	query := `SELECT ` + purchaseRequestSelectColumns + `
		FROM purchase_requests
		WHERE status IN ('created', 'pending_provider', 'pending_customer')
		  AND (last_reconciled_at IS NULL OR last_reconciled_at <= $1)
		ORDER BY COALESCE(last_reconciled_at, requested_at), requested_at
		LIMIT $2`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	rows, err := s.db.QueryContext(ctx, query, staleBefore, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	records := []PurchaseRequest{}
	for rows.Next() {
		record, err := scanPurchaseRequest(rows)
		if err != nil {
			return nil, err
		}
		records = append(records, *record)
	}
	return records, rows.Err()
}

func (s *PostgresStore) GetPurchaseByIDForUser(ctx context.Context, purchaseID, userID uuid.UUID) (*Purchase, error) {
	query := `
		SELECT p.id, p.user_id, p.betslip_id, p.purchase_request_id, p.amount, p.purchased_at, p.created_at,
		       b.id, b.title, b.description, b.total_odds, b.stake_price, b.risk_level, b.sport, b.expires_at, b.published_at,
		       tp.user_id, tp.display_name,
		       bk.id, bk.name, bk.code
		FROM purchases p
		INNER JOIN betslips b ON b.id = p.betslip_id
		INNER JOIN tipster_profiles tp ON tp.user_id = b.tipster_user_id
		INNER JOIN bookmakers bk ON bk.id = b.bookmaker_id
		WHERE p.id = $1 AND p.user_id = $2`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	record, err := scanPurchase(s.db.QueryRowContext(ctx, query, purchaseID, userID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return record, nil
}

func (s *PostgresStore) ListPurchasesByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Purchase, int, error) {
	baseQuery := `
		FROM purchases p
		INNER JOIN betslips b ON b.id = p.betslip_id
		INNER JOIN tipster_profiles tp ON tp.user_id = b.tipster_user_id
		INNER JOIN bookmakers bk ON bk.id = b.bookmaker_id
		WHERE p.user_id = $1`

	countQuery := `SELECT COUNT(*) ` + baseQuery
	listQuery := `
		SELECT p.id, p.user_id, p.betslip_id, p.purchase_request_id, p.amount, p.purchased_at, p.created_at,
		       b.id, b.title, b.description, b.total_odds, b.stake_price, b.risk_level, b.sport, b.expires_at, b.published_at,
		       tp.user_id, tp.display_name,
		       bk.id, bk.name, bk.code
		` + baseQuery + ` ORDER BY p.purchased_at DESC LIMIT $2 OFFSET $3`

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

	records := []Purchase{}
	for rows.Next() {
		record, err := scanPurchase(rows)
		if err != nil {
			return nil, 0, err
		}
		records = append(records, *record)
	}

	return records, total, rows.Err()
}

func (s *PostgresStore) GetPurchasedBetslipByIDForUser(ctx context.Context, betslipID, userID uuid.UUID) (*PurchasedBetslip, error) {
	query := `
		SELECT b.id, b.title, b.description, b.total_odds, b.stake_price, b.risk_level, b.sport, b.expires_at, b.published_at,
		       tp.user_id, tp.display_name,
		       bk.id, bk.name, bk.code
		FROM purchases p
		INNER JOIN betslips b ON b.id = p.betslip_id
		INNER JOIN tipster_profiles tp ON tp.user_id = b.tipster_user_id
		INNER JOIN bookmakers bk ON bk.id = b.bookmaker_id
		WHERE p.user_id = $1 AND p.betslip_id = $2`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	record, err := scanPurchasedBetslip(s.db.QueryRowContext(ctx, query, userID, betslipID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}

	legs, err := s.listPurchasedBetslipLegs(ctx, betslipID)
	if err != nil {
		return nil, err
	}
	record.Legs = legs

	return record, nil
}

func (s *PostgresStore) ListPurchasedBetslipsByUserID(ctx context.Context, userID uuid.UUID, limit, offset int) ([]PurchasedBetslip, int, error) {
	baseQuery := `
		FROM purchases p
		INNER JOIN betslips b ON b.id = p.betslip_id
		INNER JOIN tipster_profiles tp ON tp.user_id = b.tipster_user_id
		INNER JOIN bookmakers bk ON bk.id = b.bookmaker_id
		WHERE p.user_id = $1`

	countQuery := `SELECT COUNT(*) ` + baseQuery
	listQuery := `
		SELECT b.id, b.title, b.description, b.total_odds, b.stake_price, b.risk_level, b.sport, b.expires_at, b.published_at,
		       tp.user_id, tp.display_name,
		       bk.id, bk.name, bk.code
		` + baseQuery + ` ORDER BY p.purchased_at DESC LIMIT $2 OFFSET $3`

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

	records := []PurchasedBetslip{}
	for rows.Next() {
		record, err := scanPurchasedBetslip(rows)
		if err != nil {
			return nil, 0, err
		}
		records = append(records, *record)
	}

	return records, total, rows.Err()
}

func (s *PostgresStore) MarkPurchaseRequestInitiated(ctx context.Context, purchaseRequestID uuid.UUID, providerTransactionID string, status Status, updatedAt time.Time) error {
	query := `
		UPDATE purchase_requests
		SET provider_transaction_id = $2,
		    status = $3,
		    updated_at = $4
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, purchaseRequestID, providerTransactionID, status, updatedAt)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM purchase_requests WHERE id = $1)`, purchaseRequestID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
	}
	return nil
}

func (s *PostgresStore) MarkPurchaseRequestFailed(ctx context.Context, purchaseRequestID uuid.UUID, status Status, reason string, failedAt time.Time) error {
	query := `
		UPDATE purchase_requests
		SET status = $2,
		    failure_reason = $3,
		    failed_at = $4,
		    updated_at = $4
		WHERE id = $1 AND status <> 'confirmed'`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, purchaseRequestID, status, reason, failedAt)
	if err != nil {
		return err
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		var exists bool
		if err := s.db.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM purchase_requests WHERE id = $1)`, purchaseRequestID).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return ErrNotFound
		}
	}
	return nil
}

func (s *PostgresStore) ConfirmPurchaseRequest(ctx context.Context, purchaseRequestID uuid.UUID, providerTransactionID string, confirmedAt time.Time, platformCommissionBPS int) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var request PurchaseRequest
	err = tx.QueryRowContext(ctx, `SELECT `+purchaseRequestSelectColumns+`
		FROM purchase_requests
		WHERE id = $1
		FOR UPDATE`,
		purchaseRequestID,
	).Scan(
		&request.ID,
		&request.UserID,
		&request.BetslipID,
		&request.PhoneNumber,
		&request.MNO,
		&request.Amount,
		&request.Currency,
		&request.Status,
		&request.Provider,
		&request.ProviderReference,
		&request.ProviderTransactionID,
		&request.FailureReason,
		&request.RequestedAt,
		&request.ConfirmedAt,
		&request.FailedAt,
		&request.ExpiresAt,
		&request.LastReconciledAt,
		&request.ReconciliationAttempts,
		&request.ReconciliationError,
		&request.CreatedAt,
		&request.UpdatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	if request.Status == StatusConfirmed {
		return tx.Commit()
	}

	if _, err := tx.ExecContext(ctx, `
		UPDATE purchase_requests
		SET status = $2,
		    provider_transaction_id = CASE WHEN $3 <> '' THEN $3 ELSE provider_transaction_id END,
		    confirmed_at = $4,
		    updated_at = $4
		WHERE id = $1`,
		purchaseRequestID,
		StatusConfirmed,
		providerTransactionID,
		confirmedAt,
	); err != nil {
		return err
	}

	var purchaseExists bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM purchases WHERE purchase_request_id = $1)`, purchaseRequestID).Scan(&purchaseExists); err != nil {
		return err
	}
	if !purchaseExists {
		purchaseID, err := uuid.NewV7()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO purchases (id, user_id, betslip_id, purchase_request_id, amount, purchased_at, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $6)`,
			purchaseID,
			request.UserID,
			request.BetslipID,
			request.ID,
			request.Amount,
			confirmedAt,
		); err != nil {
			return err
		}
		earningID, err := uuid.NewV7()
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO tipster_earnings (
				id, tipster_user_id, purchase_id, purchase_request_id, betslip_id, buyer_user_id,
				gross_amount, platform_fee_amount, tipster_amount, currency, status, earned_at, created_at
			)
			SELECT
				$1, b.tipster_user_id, $2, $3, b.id, $4,
				$5,
				ROUND(($5::numeric * $6::numeric) / 10000, 2),
				$5 - ROUND(($5::numeric * $6::numeric) / 10000, 2),
				$7, 'available', $8, $8
			FROM betslips b
			WHERE b.id = $9
			ON CONFLICT (purchase_id) DO NOTHING`,
			earningID,
			purchaseID,
			request.ID,
			request.UserID,
			request.Amount,
			platformCommissionBPS,
			request.Currency,
			confirmedAt,
			request.BetslipID,
		); err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (s *PostgresStore) RecordReconciliationAttempt(ctx context.Context, purchaseRequestID uuid.UUID, reconciledAt time.Time, reconciliationError *string) error {
	query := `
		UPDATE purchase_requests
		SET last_reconciled_at = $2,
		    reconciliation_attempts = reconciliation_attempts + 1,
		    reconciliation_error = $3,
		    updated_at = $2
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	result, err := s.db.ExecContext(ctx, query, purchaseRequestID, reconciledAt, reconciliationError)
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

type purchaseScanner interface {
	Scan(dest ...any) error
}

func scanPurchaseRequest(scanner purchaseScanner) (*PurchaseRequest, error) {
	var record PurchaseRequest
	err := scanner.Scan(
		&record.ID,
		&record.UserID,
		&record.BetslipID,
		&record.PhoneNumber,
		&record.MNO,
		&record.Amount,
		&record.Currency,
		&record.Status,
		&record.Provider,
		&record.ProviderReference,
		&record.ProviderTransactionID,
		&record.FailureReason,
		&record.RequestedAt,
		&record.ConfirmedAt,
		&record.FailedAt,
		&record.ExpiresAt,
		&record.LastReconciledAt,
		&record.ReconciliationAttempts,
		&record.ReconciliationError,
		&record.CreatedAt,
		&record.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func scanPurchase(scanner purchaseScanner) (*Purchase, error) {
	var record Purchase
	err := scanner.Scan(
		&record.ID,
		&record.UserID,
		&record.BetslipID,
		&record.PurchaseRequestID,
		&record.Amount,
		&record.PurchasedAt,
		&record.CreatedAt,
		&record.Betslip.ID,
		&record.Betslip.Title,
		&record.Betslip.Description,
		&record.Betslip.TotalOdds,
		&record.Betslip.StakePrice,
		&record.Betslip.RiskLevel,
		&record.Betslip.Sport,
		&record.Betslip.ExpiresAt,
		&record.Betslip.PublishedAt,
		&record.Betslip.TipsterUserID,
		&record.Betslip.TipsterDisplayName,
		&record.Betslip.BookmakerID,
		&record.Betslip.BookmakerName,
		&record.Betslip.BookmakerCode,
	)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func scanPurchasedBetslip(scanner purchaseScanner) (*PurchasedBetslip, error) {
	var record PurchasedBetslip
	err := scanner.Scan(
		&record.ID,
		&record.Title,
		&record.Description,
		&record.TotalOdds,
		&record.StakePrice,
		&record.RiskLevel,
		&record.Sport,
		&record.ExpiresAt,
		&record.PublishedAt,
		&record.TipsterUserID,
		&record.TipsterDisplayName,
		&record.BookmakerID,
		&record.BookmakerName,
		&record.BookmakerCode,
	)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func (s *PostgresStore) listPurchasedBetslipLegs(ctx context.Context, betslipID uuid.UUID) ([]PurchasedLeg, error) {
	query := `
		SELECT id, betslip_id, position, event_name, market_type, selection, odds, event_starts_at, created_at
		FROM betslip_legs
		WHERE betslip_id = $1
		ORDER BY position ASC, created_at ASC`

	rows, err := s.db.QueryContext(ctx, query, betslipID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	legs := []PurchasedLeg{}
	for rows.Next() {
		var leg PurchasedLeg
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

func (s *PostgresStore) InsertWebhookEvent(ctx context.Context, event PaymentWebhookEvent) error {
	query := `
		INSERT INTO payment_webhook_events (
			id, provider, provider_event_id, provider_reference, purchase_request_id, signature,
			payload, received_at, processed_at, processing_error, created_at
		)
		VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8, $9, $10, $11)`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(
		ctx,
		query,
		event.ID,
		event.Provider,
		event.ProviderEventID,
		event.ProviderReference,
		event.PurchaseRequestID,
		event.Signature,
		event.Payload,
		event.ReceivedAt,
		event.ProcessedAt,
		event.ProcessingError,
		event.CreatedAt,
	)
	return err
}

func (s *PostgresStore) MarkWebhookEventProcessed(ctx context.Context, eventID uuid.UUID, processedAt time.Time, processingError *string) error {
	query := `
		UPDATE payment_webhook_events
		SET processed_at = $2,
		    processing_error = $3
		WHERE id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	_, err := s.db.ExecContext(ctx, query, eventID, processedAt, processingError)
	return err
}
