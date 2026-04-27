-- +goose Up
-- +goose StatementBegin
CREATE TABLE purchases (
    id           UUID PRIMARY KEY,
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    betslip_id   UUID NOT NULL REFERENCES betslips(id) ON DELETE CASCADE,
    amount       NUMERIC(10, 2) NOT NULL,
    status       VARCHAR(20) NOT NULL,
    purchased_at TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT purchases_amount_check CHECK (amount >= 0),
    CONSTRAINT purchases_status_check CHECK (status IN ('pending', 'paid', 'failed', 'refunded')),
    CONSTRAINT purchases_user_betslip_unique UNIQUE (user_id, betslip_id)
);

CREATE INDEX idx_purchases_user_id ON purchases (user_id);
CREATE INDEX idx_purchases_betslip_id ON purchases (betslip_id);
CREATE INDEX idx_purchases_status ON purchases (status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS purchases;
-- +goose StatementEnd
