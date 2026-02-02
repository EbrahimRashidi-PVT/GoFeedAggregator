-- +goose Up
-- +goose StatementBegin
CREATE INDEX idx_posts_feed_id ON posts (feed_id);
CREATE INDEX idx_posts_published_at ON posts (published_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX idx_posts_feed_id;
DROP INDEX idx_posts_published_at;
-- +goose StatementEnd
