package adminpayments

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

func (s *PostgresStore) ListPurchaseRequests(ctx context.Context, filter ListPurchaseRequestsFilter) ([]PurchaseRequest, int, error) {
	baseQuery, args := purchaseRequestBaseQuery(filter)
	countQuery := `SELECT COUNT(*) ` + baseQuery
	listQuery := purchaseRequestSelectQuery() + baseQuery + fmt.Sprintf(` ORDER BY pr.created_at DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)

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

func (s *PostgresStore) GetPurchaseRequestByID(ctx context.Context, purchaseRequestID uuid.UUID) (*PurchaseRequest, error) {
	query := purchaseRequestSelectQuery() + `
		FROM purchase_requests pr
		INNER JOIN users u ON u.id = pr.user_id
		INNER JOIN betslips b ON b.id = pr.betslip_id
		WHERE pr.id = $1`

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

func (s *PostgresStore) ListPurchases(ctx context.Context, filter ListPurchasesFilter) ([]Purchase, int, error) {
	baseQuery, args := purchaseBaseQuery(filter)
	countQuery := `SELECT COUNT(*) ` + baseQuery
	listQuery := purchaseSelectQuery() + baseQuery + fmt.Sprintf(` ORDER BY p.purchased_at DESC LIMIT $%d OFFSET $%d`, len(args)+1, len(args)+2)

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

func (s *PostgresStore) GetPurchaseByID(ctx context.Context, purchaseID uuid.UUID) (*Purchase, error) {
	query := purchaseSelectQuery() + `
		FROM purchases p
		INNER JOIN users u ON u.id = p.user_id
		INNER JOIN betslips b ON b.id = p.betslip_id
		WHERE p.id = $1`

	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	record, err := scanPurchase(s.db.QueryRowContext(ctx, query, purchaseID))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return record, nil
}

func (s *PostgresStore) InsertAuditLog(ctx context.Context, auditLog AuditLog) error {
	query := `
		INSERT INTO admin_audit_logs (
			id, admin_id, action, resource_type, resource_id, details, ip_address, user_agent, created_at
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

func purchaseRequestBaseQuery(filter ListPurchaseRequestsFilter) (string, []any) {
	baseQuery := `
		FROM purchase_requests pr
		INNER JOIN users u ON u.id = pr.user_id
		INNER JOIN betslips b ON b.id = pr.betslip_id`
	conditions := []string{}
	args := []any{}

	if filter.Query != nil {
		args = append(args, "%"+*filter.Query+"%")
		placeholder := len(args)
		conditions = append(conditions, fmt.Sprintf("(u.username ILIKE $%d OR u.phone ILIKE $%d OR u.email ILIKE $%d OR b.title ILIKE $%d OR pr.provider_reference ILIKE $%d OR pr.provider_transaction_id ILIKE $%d)", placeholder, placeholder, placeholder, placeholder, placeholder, placeholder))
	}
	if filter.Status != nil {
		args = append(args, *filter.Status)
		conditions = append(conditions, fmt.Sprintf("pr.status = $%d", len(args)))
	}
	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		conditions = append(conditions, fmt.Sprintf("pr.user_id = $%d", len(args)))
	}
	if filter.BetslipID != nil {
		args = append(args, *filter.BetslipID)
		conditions = append(conditions, fmt.Sprintf("pr.betslip_id = $%d", len(args)))
	}
	if filter.ProviderReference != nil {
		args = append(args, *filter.ProviderReference)
		conditions = append(conditions, fmt.Sprintf("pr.provider_reference = $%d", len(args)))
	}
	if filter.RequestedFrom != nil {
		args = append(args, *filter.RequestedFrom)
		conditions = append(conditions, fmt.Sprintf("pr.requested_at >= $%d", len(args)))
	}
	if filter.RequestedTo != nil {
		args = append(args, *filter.RequestedTo)
		conditions = append(conditions, fmt.Sprintf("pr.requested_at <= $%d", len(args)))
	}
	if len(conditions) > 0 {
		baseQuery += ` WHERE ` + strings.Join(conditions, " AND ")
	}
	return baseQuery, args
}

func purchaseBaseQuery(filter ListPurchasesFilter) (string, []any) {
	baseQuery := `
		FROM purchases p
		INNER JOIN users u ON u.id = p.user_id
		INNER JOIN betslips b ON b.id = p.betslip_id`
	conditions := []string{}
	args := []any{}

	if filter.Query != nil {
		args = append(args, "%"+*filter.Query+"%")
		placeholder := len(args)
		conditions = append(conditions, fmt.Sprintf("(u.username ILIKE $%d OR u.phone ILIKE $%d OR u.email ILIKE $%d OR b.title ILIKE $%d)", placeholder, placeholder, placeholder, placeholder))
	}
	if filter.UserID != nil {
		args = append(args, *filter.UserID)
		conditions = append(conditions, fmt.Sprintf("p.user_id = $%d", len(args)))
	}
	if filter.BetslipID != nil {
		args = append(args, *filter.BetslipID)
		conditions = append(conditions, fmt.Sprintf("p.betslip_id = $%d", len(args)))
	}
	if filter.PurchasedFrom != nil {
		args = append(args, *filter.PurchasedFrom)
		conditions = append(conditions, fmt.Sprintf("p.purchased_at >= $%d", len(args)))
	}
	if filter.PurchasedTo != nil {
		args = append(args, *filter.PurchasedTo)
		conditions = append(conditions, fmt.Sprintf("p.purchased_at <= $%d", len(args)))
	}
	if len(conditions) > 0 {
		baseQuery += ` WHERE ` + strings.Join(conditions, " AND ")
	}
	return baseQuery, args
}

func purchaseRequestSelectQuery() string {
	return `
		SELECT pr.id, pr.user_id, u.username, u.phone, u.email, pr.betslip_id, b.title,
		       pr.phone_number, pr.mno, pr.amount, pr.currency, pr.status, pr.provider,
		       pr.provider_reference, pr.provider_transaction_id, pr.failure_reason,
		       pr.requested_at, pr.confirmed_at, pr.failed_at, pr.expires_at,
		       pr.last_reconciled_at, pr.reconciliation_attempts, pr.reconciliation_error,
		       pr.created_at, pr.updated_at`
}

func purchaseSelectQuery() string {
	return `
		SELECT p.id, p.user_id, u.username, u.phone, u.email, p.betslip_id, b.title,
		       p.purchase_request_id, p.amount, p.purchased_at, p.created_at`
}

type scanner interface {
	Scan(dest ...any) error
}

func scanPurchaseRequest(scanner scanner) (*PurchaseRequest, error) {
	var record PurchaseRequest
	err := scanner.Scan(
		&record.ID,
		&record.UserID,
		&record.Username,
		&record.UserPhone,
		&record.UserEmail,
		&record.BetslipID,
		&record.BetslipTitle,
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

func scanPurchase(scanner scanner) (*Purchase, error) {
	var record Purchase
	err := scanner.Scan(
		&record.ID,
		&record.UserID,
		&record.Username,
		&record.UserPhone,
		&record.UserEmail,
		&record.BetslipID,
		&record.BetslipTitle,
		&record.PurchaseRequestID,
		&record.Amount,
		&record.PurchasedAt,
		&record.CreatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

func nullIfBlank(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		return nil
	}
	return value
}
