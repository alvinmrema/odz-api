-- +goose Up
-- +goose StatementBegin
ALTER TABLE tipster_earnings
	DROP CONSTRAINT IF EXISTS tipster_earnings_status_check;

CREATE TABLE tipster_payouts (
	id                  UUID PRIMARY KEY,
	tipster_user_id     UUID NOT NULL REFERENCES tipster_profiles(user_id) ON DELETE CASCADE,
	amount              NUMERIC(10, 2) NOT NULL,
	currency            VARCHAR(10) NOT NULL,
	status              VARCHAR(20) NOT NULL DEFAULT 'pending',
	earning_count       INTEGER NOT NULL DEFAULT 0,
	created_by_admin_id UUID REFERENCES admins(id) ON DELETE SET NULL,
	paid_by_admin_id    UUID REFERENCES admins(id) ON DELETE SET NULL,
	paid_at             TIMESTAMPTZ,
	created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	CONSTRAINT tipster_payouts_amount_check CHECK (amount >= 0),
	CONSTRAINT tipster_payouts_earning_count_check CHECK (earning_count >= 0),
	CONSTRAINT tipster_payouts_status_check CHECK (status IN ('pending', 'paid', 'cancelled'))
);

ALTER TABLE tipster_earnings
	ADD COLUMN payout_id UUID REFERENCES tipster_payouts(id) ON DELETE SET NULL,
	ADD CONSTRAINT tipster_earnings_status_check CHECK (status IN ('available', 'pending_payout', 'paid', 'reversed'));

CREATE INDEX idx_tipster_payouts_tipster_user_id ON tipster_payouts (tipster_user_id);
CREATE INDEX idx_tipster_payouts_status ON tipster_payouts (status);
CREATE INDEX idx_tipster_payouts_created_at ON tipster_payouts (created_at);
CREATE INDEX idx_tipster_earnings_payout_id ON tipster_earnings (payout_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_tipster_earnings_payout_id;
DROP INDEX IF EXISTS idx_tipster_payouts_created_at;
DROP INDEX IF EXISTS idx_tipster_payouts_status;
DROP INDEX IF EXISTS idx_tipster_payouts_tipster_user_id;

ALTER TABLE tipster_earnings
	DROP CONSTRAINT IF EXISTS tipster_earnings_status_check,
	DROP COLUMN IF EXISTS payout_id,
	ADD CONSTRAINT tipster_earnings_status_check CHECK (status IN ('available', 'paid', 'reversed'));

DROP TABLE IF EXISTS tipster_payouts;
-- +goose StatementEnd
