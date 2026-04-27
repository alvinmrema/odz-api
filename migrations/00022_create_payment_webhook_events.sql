-- +goose Up
-- +goose StatementBegin
CREATE TABLE payment_webhook_events (
    id                  UUID PRIMARY KEY,
    provider            VARCHAR(50) NOT NULL,
    provider_event_id   VARCHAR(100),
    provider_reference  VARCHAR(100),
    purchase_request_id UUID REFERENCES purchase_requests(id) ON DELETE SET NULL,
    signature           TEXT,
    payload             JSONB NOT NULL,
    received_at         TIMESTAMPTZ NOT NULL,
    processed_at        TIMESTAMPTZ,
    processing_error    TEXT,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_payment_webhook_events_provider ON payment_webhook_events (provider);
CREATE INDEX idx_payment_webhook_events_provider_reference ON payment_webhook_events (provider_reference);
CREATE INDEX idx_payment_webhook_events_purchase_request_id ON payment_webhook_events (purchase_request_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS payment_webhook_events;
-- +goose StatementEnd
