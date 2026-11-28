-- +goose Up
CREATE TYPE film_type AS ENUM ('film', 'anime');

CREATE TABLE films (
    id             BIGSERIAL PRIMARY KEY,
    owner          TEXT         NOT NULL,
    name           VARCHAR(255) NOT NULL,
    description    TEXT,
    type           film_type    NOT NULL DEFAULT 'film',
    release_date   DATE,
    end_date       DATE,
    links          TEXT[]       NOT NULL DEFAULT '{}',
    seen           BOOLEAN      NOT NULL DEFAULT FALSE,
    thumbnail      BYTEA,
    thumbnail_mime TEXT,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT films_owner_name_key UNIQUE (owner, name)
);

CREATE INDEX films_owner_idx ON films (owner);

-- +goose Down
DROP TABLE films;
DROP TYPE film_type;
