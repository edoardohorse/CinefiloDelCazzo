-- +goose Up
-- URL slug from the title (CDC-13), unique per owner. Existing rows are backfilled by
-- the API at startup (films.Repo.BackfillSlugs): accents are stripped in Go, since the
-- shared Postgres has no unaccent extension.
ALTER TABLE films ADD COLUMN slug TEXT;
CREATE UNIQUE INDEX films_owner_slug_key ON films (owner, slug);

-- Slugs a film had before a rename, so old URLs keep working.
CREATE TABLE film_slug_aliases (
    owner   TEXT   NOT NULL,
    slug    TEXT   NOT NULL,
    film_id BIGINT NOT NULL REFERENCES films (id) ON DELETE CASCADE,
    PRIMARY KEY (owner, slug)
);

-- +goose Down
DROP TABLE film_slug_aliases;
DROP INDEX films_owner_slug_key;
ALTER TABLE films DROP COLUMN slug;
