-- +goose Up
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_posts_feed_id;
DROP INDEX IF EXISTS idx_posts_published_at;
CREATE INDEX idx_posts_feed_id_published_at ON posts (feed_id, published_at DESC);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_posts_feed_id_published_at;
CREATE INDEX idx_posts_feed_id ON posts (feed_id);
CREATE INDEX idx_posts_published_at ON posts (published_at);
-- +goose StatementEnd
