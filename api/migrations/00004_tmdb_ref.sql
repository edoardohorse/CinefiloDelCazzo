-- +goose Up
-- TMDB title the film was picked from, used to refresh its streaming platforms.
ALTER TABLE films
    ADD COLUMN tmdb_id   BIGINT,
    ADD COLUMN tmdb_type TEXT CHECK (tmdb_type IN ('movie', 'tv')),
    ADD CONSTRAINT films_tmdb_ref CHECK ((tmdb_id IS NULL) = (tmdb_type IS NULL));

-- +goose Down
ALTER TABLE films DROP CONSTRAINT films_tmdb_ref, DROP COLUMN tmdb_id, DROP COLUMN tmdb_type;
