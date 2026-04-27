-- +goose Up
-- +goose StatementBegin
CREATE TABLE tipster_profiles (
    user_id      UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    display_name VARCHAR(100) NOT NULL UNIQUE,
    bio          TEXT,
    category_slug VARCHAR(50),
    verified     BOOLEAN NOT NULL DEFAULT FALSE,
    status       VARCHAR(20) NOT NULL DEFAULT 'issued',
    issued_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    activated_at TIMESTAMPTZ,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT tipster_profiles_status_check CHECK (status IN ('issued', 'active', 'suspended', 'revoked'))
);

CREATE INDEX idx_tipster_profiles_status ON tipster_profiles (status);
CREATE INDEX idx_tipster_profiles_category_slug ON tipster_profiles (category_slug);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tipster_profiles;
-- +goose StatementEnd
