-- +goose Up
-- +goose StatementBegin
ALTER TABLE users ADD COLUMN api_key VARCHAR(64) UNIQUE NOT NULL DEFAULT (
    encode(sha256(random()::text::bytea), 'hex')        -- generate a random api key of 64 characters  of hex characters

);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users DROP COLUMN api_key;
-- +goose StatementEnd      

