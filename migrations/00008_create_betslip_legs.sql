-- +goose Up
-- +goose StatementBegin
CREATE TABLE betslip_legs (
    id              UUID PRIMARY KEY,
    betslip_id      UUID NOT NULL REFERENCES betslips(id) ON DELETE CASCADE,
    position        INT NOT NULL,
    event_name      VARCHAR(255) NOT NULL,
    market_type     VARCHAR(100) NOT NULL,
    selection       VARCHAR(255) NOT NULL,
    odds            NUMERIC(10, 2) NOT NULL,
    event_starts_at TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT betslip_legs_position_check CHECK (position > 0),
    CONSTRAINT betslip_legs_odds_check CHECK (odds > 0),
    CONSTRAINT betslip_legs_betslip_position_unique UNIQUE (betslip_id, position)
);

CREATE INDEX idx_betslip_legs_betslip_id ON betslip_legs (betslip_id);
CREATE INDEX idx_betslip_legs_event_starts_at ON betslip_legs (event_starts_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS betslip_legs;
-- +goose StatementEnd
