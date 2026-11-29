-- +goose NO TRANSACTION
-- +goose Up
ALTER TYPE film_type ADD VALUE IF NOT EXISTS 'series';

-- +goose Down
-- Postgres cannot drop an enum value; rows of type 'series' would have to be migrated by hand.
SELECT 1;
