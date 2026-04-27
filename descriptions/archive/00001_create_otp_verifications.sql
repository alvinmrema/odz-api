-- +goose Up
-- +goose StatementBegin
CREATE TABLE otps (
    id           UUID PRIMARY KEY,
    phone_number VARCHAR(20) NOT NULL UNIQUE,
    hash         TEXT NOT NULL,
    attempts     SMALLINT NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    expires_at   TIMESTAMPTZ NOT NULL
);

-- Indexing for performance: We usually query by phone_number
CREATE INDEX idx_otps_phone_number ON otps(phone_number);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS otps;
-- +goose StatementEnd
