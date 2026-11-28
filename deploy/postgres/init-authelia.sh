#!/bin/sh
# Creates the separate database and role used by Authelia (first boot only).
set -eu
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<SQL
CREATE ROLE authelia LOGIN PASSWORD '${AUTHELIA_DB_PASSWORD}';
CREATE DATABASE authelia OWNER authelia;
SQL
