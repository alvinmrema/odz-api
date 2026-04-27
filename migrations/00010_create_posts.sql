-- +goose Up
-- +goose StatementBegin
CREATE TABLE posts (
    id              UUID PRIMARY KEY,
    tipster_user_id UUID NOT NULL REFERENCES tipster_profiles(user_id) ON DELETE CASCADE,
    betslip_id      UUID REFERENCES betslips(id) ON DELETE SET NULL,
    content         TEXT NOT NULL,
    image_url       TEXT,
    post_type       VARCHAR(20) NOT NULL,
    status          VARCHAR(20) NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT posts_post_type_check CHECK (post_type IN ('general', 'tip')),
    CONSTRAINT posts_status_check CHECK (status IN ('draft', 'published'))
);

CREATE INDEX idx_posts_tipster_user_id ON posts (tipster_user_id);
CREATE INDEX idx_posts_betslip_id ON posts (betslip_id);
CREATE INDEX idx_posts_status ON posts (status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS posts;
-- +goose StatementEnd
