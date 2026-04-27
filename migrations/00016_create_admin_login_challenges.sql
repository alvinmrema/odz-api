-- +goose Up
-- +goose StatementBegin
CREATE TABLE admin_login_challenges (
    id UUID PRIMARY KEY,
    admin_id UUID NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
    email VARCHAR(255) NOT NULL,
    code_hash TEXT NOT NULL,
    purpose VARCHAR(30) NOT NULL,
    attempts SMALLINT NOT NULL DEFAULT 0,
    max_attempts SMALLINT NOT NULL DEFAULT 5,
    expires_at TIMESTAMPTZ NOT NULL,
    consumed_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT admin_login_challenges_purpose_check CHECK (purpose IN ('login')),
    CONSTRAINT admin_login_challenges_attempts_check CHECK (attempts >= 0),
    CONSTRAINT admin_login_challenges_max_attempts_check CHECK (max_attempts > 0),
    CONSTRAINT admin_login_challenges_admin_purpose_key UNIQUE (admin_id, purpose)
);

CREATE INDEX idx_admin_login_challenges_expires_at ON admin_login_challenges (expires_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS admin_login_challenges;
-- +goose StatementEnd
