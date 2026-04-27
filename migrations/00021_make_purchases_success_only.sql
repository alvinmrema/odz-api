-- +goose Up
-- +goose StatementBegin
ALTER TABLE purchases
    ADD COLUMN purchase_request_id UUID UNIQUE REFERENCES purchase_requests(id) ON DELETE SET NULL;

DROP INDEX IF EXISTS idx_purchases_status;

ALTER TABLE purchases
    DROP CONSTRAINT IF EXISTS purchases_status_check;

ALTER TABLE purchases
    DROP COLUMN IF EXISTS status;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE purchases
    ADD COLUMN status VARCHAR(20) NOT NULL DEFAULT 'paid';

ALTER TABLE purchases
    ADD CONSTRAINT purchases_status_check CHECK (status IN ('pending', 'paid', 'failed', 'refunded'));

CREATE INDEX idx_purchases_status ON purchases (status);

ALTER TABLE purchases
    DROP COLUMN IF EXISTS purchase_request_id;
-- +goose StatementEnd
