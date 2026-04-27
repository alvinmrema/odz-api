-- +goose Up
-- +goose StatementBegin
ALTER TABLE purchase_requests
	ADD COLUMN last_reconciled_at timestamptz,
	ADD COLUMN reconciliation_attempts integer NOT NULL DEFAULT 0,
	ADD COLUMN reconciliation_error text;

CREATE INDEX idx_purchase_requests_reconciliation
	ON purchase_requests (status, last_reconciled_at, updated_at)
	WHERE status IN ('created', 'pending_provider', 'pending_customer');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_purchase_requests_reconciliation;

ALTER TABLE purchase_requests
	DROP COLUMN IF EXISTS reconciliation_error,
	DROP COLUMN IF EXISTS reconciliation_attempts,
	DROP COLUMN IF EXISTS last_reconciled_at;
-- +goose StatementEnd
