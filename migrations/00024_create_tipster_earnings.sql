-- +goose Up
-- +goose StatementBegin
CREATE TABLE tipster_earnings (
    id                  UUID PRIMARY KEY,
    tipster_user_id     UUID NOT NULL REFERENCES tipster_profiles(user_id) ON DELETE CASCADE,
    purchase_id         UUID NOT NULL UNIQUE REFERENCES purchases(id) ON DELETE CASCADE,
    purchase_request_id UUID UNIQUE REFERENCES purchase_requests(id) ON DELETE SET NULL,
    betslip_id          UUID NOT NULL REFERENCES betslips(id) ON DELETE CASCADE,
    buyer_user_id       UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    gross_amount        NUMERIC(10, 2) NOT NULL,
    platform_fee_amount NUMERIC(10, 2) NOT NULL,
    tipster_amount      NUMERIC(10, 2) NOT NULL,
    currency            VARCHAR(10) NOT NULL,
    status              VARCHAR(20) NOT NULL DEFAULT 'available',
    earned_at           TIMESTAMPTZ NOT NULL,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT tipster_earnings_amounts_check CHECK (
        gross_amount >= 0
        AND platform_fee_amount >= 0
        AND tipster_amount >= 0
        AND gross_amount = platform_fee_amount + tipster_amount
    ),
    CONSTRAINT tipster_earnings_status_check CHECK (status IN ('available', 'paid', 'reversed'))
);

CREATE INDEX idx_tipster_earnings_tipster_user_id ON tipster_earnings (tipster_user_id);
CREATE INDEX idx_tipster_earnings_status ON tipster_earnings (status);
CREATE INDEX idx_tipster_earnings_earned_at ON tipster_earnings (earned_at);
CREATE INDEX idx_tipster_earnings_tipster_status ON tipster_earnings (tipster_user_id, status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tipster_earnings;
-- +goose StatementEnd
