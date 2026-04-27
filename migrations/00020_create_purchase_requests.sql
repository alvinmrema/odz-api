-- +goose Up
-- +goose StatementBegin
CREATE TABLE purchase_requests (
    id                      UUID PRIMARY KEY,
    user_id                 UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    betslip_id              UUID NOT NULL REFERENCES betslips(id) ON DELETE CASCADE,
    phone_number            VARCHAR(20) NOT NULL,
    mno                     VARCHAR(20) NOT NULL,
    amount                  NUMERIC(10, 2) NOT NULL,
    currency                VARCHAR(10) NOT NULL,
    status                  VARCHAR(30) NOT NULL,
    provider                VARCHAR(50) NOT NULL,
    provider_reference      VARCHAR(100) NOT NULL UNIQUE,
    provider_transaction_id VARCHAR(100),
    failure_reason          TEXT,
    requested_at            TIMESTAMPTZ NOT NULL,
    confirmed_at            TIMESTAMPTZ,
    failed_at               TIMESTAMPTZ,
    expires_at              TIMESTAMPTZ NOT NULL,
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at              TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT purchase_requests_amount_check CHECK (amount >= 0),
    CONSTRAINT purchase_requests_status_check CHECK (
        status IN ('created', 'pending_provider', 'pending_customer', 'confirmed', 'failed', 'expired', 'cancelled')
    ),
    CONSTRAINT purchase_requests_currency_check CHECK (char_length(currency) > 0)
);

CREATE INDEX idx_purchase_requests_user_id ON purchase_requests (user_id);
CREATE INDEX idx_purchase_requests_betslip_id ON purchase_requests (betslip_id);
CREATE INDEX idx_purchase_requests_status ON purchase_requests (status);
CREATE INDEX idx_purchase_requests_provider_reference ON purchase_requests (provider_reference);
CREATE INDEX idx_purchase_requests_expires_at ON purchase_requests (expires_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS purchase_requests;
-- +goose StatementEnd
