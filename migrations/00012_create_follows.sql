-- +goose Up
-- +goose StatementBegin
CREATE TABLE follows (
    id              UUID PRIMARY KEY,
    follower_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    tipster_user_id UUID NOT NULL REFERENCES tipster_profiles(user_id) ON DELETE CASCADE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT follows_follower_tipster_unique UNIQUE (follower_user_id, tipster_user_id),
    CONSTRAINT follows_no_self_follow_check CHECK (follower_user_id <> tipster_user_id)
);

CREATE INDEX idx_follows_follower_user_id ON follows (follower_user_id);
CREATE INDEX idx_follows_tipster_user_id ON follows (tipster_user_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS follows;
-- +goose StatementEnd
