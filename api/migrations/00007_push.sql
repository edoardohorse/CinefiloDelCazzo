-- +goose Up
-- Web Push subscriptions (CDC-14), one per browser/device.
CREATE TABLE push_subscriptions (
    endpoint   TEXT        PRIMARY KEY,
    owner      TEXT        NOT NULL,
    p256dh     TEXT        NOT NULL,
    auth       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX push_subscriptions_owner_idx ON push_subscriptions (owner);

-- Films already announced, so restarts and catch-up runs never notify twice.
CREATE TABLE push_sent (
    film_id BIGINT      NOT NULL PRIMARY KEY REFERENCES films (id) ON DELETE CASCADE,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Last day the daily job completed (single row), to catch up days the container was down.
CREATE TABLE push_runs (
    id       BOOLEAN PRIMARY KEY DEFAULT TRUE CHECK (id),
    last_day DATE    NOT NULL
);

-- +goose Down
DROP TABLE push_runs;
DROP TABLE push_sent;
DROP TABLE push_subscriptions;
