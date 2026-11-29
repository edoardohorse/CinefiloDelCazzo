-- +goose Up
ALTER TABLE films
    ADD COLUMN in_library BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN platforms  TEXT[]  NOT NULL DEFAULT '{}';

-- +goose Down
ALTER TABLE films DROP COLUMN in_library, DROP COLUMN platforms;
