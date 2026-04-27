-- +goose Up
-- +goose StatementBegin
ALTER TABLE betslips
    ADD COLUMN result_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    ADD COLUMN settled_at TIMESTAMPTZ,
    ADD COLUMN settled_by_admin_id UUID REFERENCES admins(id) ON DELETE SET NULL,
    ADD CONSTRAINT betslips_result_status_check CHECK (result_status IN ('pending', 'won', 'lost', 'void'));

ALTER TABLE betslip_legs
    ADD COLUMN result_status VARCHAR(20) NOT NULL DEFAULT 'pending',
    ADD COLUMN settled_at TIMESTAMPTZ,
    ADD COLUMN settled_by_admin_id UUID REFERENCES admins(id) ON DELETE SET NULL,
    ADD CONSTRAINT betslip_legs_result_status_check CHECK (result_status IN ('pending', 'won', 'lost', 'void'));

CREATE INDEX idx_betslips_result_status ON betslips (result_status);
CREATE INDEX idx_betslip_legs_result_status ON betslip_legs (result_status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_betslip_legs_result_status;
DROP INDEX IF EXISTS idx_betslips_result_status;

ALTER TABLE betslip_legs
    DROP CONSTRAINT IF EXISTS betslip_legs_result_status_check,
    DROP COLUMN IF EXISTS settled_by_admin_id,
    DROP COLUMN IF EXISTS settled_at,
    DROP COLUMN IF EXISTS result_status;

ALTER TABLE betslips
    DROP CONSTRAINT IF EXISTS betslips_result_status_check,
    DROP COLUMN IF EXISTS settled_by_admin_id,
    DROP COLUMN IF EXISTS settled_at,
    DROP COLUMN IF EXISTS result_status;
-- +goose StatementEnd
