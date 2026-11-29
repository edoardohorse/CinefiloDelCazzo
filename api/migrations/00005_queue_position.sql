-- +goose Up
-- Position in the owner's watch queue for this type; NULL = not ordered (goes last).
ALTER TABLE films ADD COLUMN queue_pos INTEGER;
CREATE INDEX films_queue_idx ON films (owner, type, queue_pos);

-- +goose Down
DROP INDEX films_queue_idx;
ALTER TABLE films DROP COLUMN queue_pos;
