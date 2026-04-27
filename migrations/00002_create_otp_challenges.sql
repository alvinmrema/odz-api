-- +goose Up
-- +goose StatementBegin
CREATE TABLE otp_challenges (
    id           UUID PRIMARY KEY,
    phone        VARCHAR(20) NOT NULL,
    otp_hash     TEXT NOT NULL,
    purpose      VARCHAR(30) NOT NULL,
    attempts     SMALLINT NOT NULL DEFAULT 0,
    max_attempts SMALLINT NOT NULL DEFAULT 5,
    expires_at   TIMESTAMPTZ NOT NULL,
    consumed_at  TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT otp_challenges_purpose_check CHECK (purpose IN ('login', 'signup', 'phone_verification')),
    CONSTRAINT otp_challenges_attempts_check CHECK (attempts >= 0),
    CONSTRAINT otp_challenges_max_attempts_check CHECK (max_attempts > 0),
    CONSTRAINT otp_challenges_phone_purpose_unique UNIQUE (phone, purpose)
);

CREATE INDEX idx_otp_challenges_phone ON otp_challenges (phone);
CREATE INDEX idx_otp_challenges_expires_at ON otp_challenges (expires_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS otp_challenges;
-- +goose StatementEnd
