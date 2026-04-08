-- +goose Up
-- +goose StatementBegin
ALTER TABLE users
    ADD COLUMN github_token TEXT NULL,
    ADD COLUMN github_login VARCHAR(255) NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users
    DROP COLUMN github_token,
    DROP COLUMN github_login;
-- +goose StatementEnd
