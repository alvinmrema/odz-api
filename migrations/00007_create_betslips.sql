-- +goose Up
-- +goose StatementBegin
CREATE TABLE betslips (
    id              UUID PRIMARY KEY,
    tipster_user_id UUID NOT NULL REFERENCES tipster_profiles(user_id) ON DELETE CASCADE,
    bookmaker_id    UUID NOT NULL REFERENCES bookmakers(id),
    title           VARCHAR(150) NOT NULL,
    description     TEXT,
    total_odds      NUMERIC(10, 2) NOT NULL,
    stake_price     NUMERIC(10, 2) NOT NULL,
    risk_level      VARCHAR(20) NOT NULL,
    sport           VARCHAR(50) NOT NULL,
    status          VARCHAR(20) NOT NULL DEFAULT 'draft',
    expires_at      TIMESTAMPTZ NOT NULL,
    published_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT betslips_total_odds_check CHECK (total_odds > 0),
    CONSTRAINT betslips_stake_price_check CHECK (stake_price >= 0),
    CONSTRAINT betslips_risk_level_check CHECK (risk_level IN ('low', 'medium', 'high')),
    CONSTRAINT betslips_status_check CHECK (status IN ('draft', 'published', 'expired', 'archived'))
);

CREATE INDEX idx_betslips_tipster_user_id ON betslips (tipster_user_id);
CREATE INDEX idx_betslips_bookmaker_id ON betslips (bookmaker_id);
CREATE INDEX idx_betslips_status ON betslips (status);
CREATE INDEX idx_betslips_expires_at ON betslips (expires_at);
CREATE INDEX idx_betslips_tipster_user_id_status ON betslips (tipster_user_id, status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS betslips;
-- +goose StatementEnd
