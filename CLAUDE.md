# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Overview

Per-user film/anime watchlist web app, served at `https://edoardohorse.ovh/cinefilodelcazzo` behind the shared infrastructure in the **edoardohorse_infra** repo (Caddy gateway with HTTPS, Authelia + LLDAP login, Postgres 18). This repo holds only the app:

- `api/`: Go 1.26 REST API (chi, pgx/v5, goose migrations embedded in the binary). The SolidJS build is embedded too (`internal/webui`), so production is one container.
- `web/`: SolidJS **2** SPA (Vite, `@solidjs/router` 2 with file routes, solid-ui components, ky, valibot).
- `Dockerfile`: builds web with `CINEFILO_BASE=/cinefilodelcazzo/`, copies `dist/client` into `api/internal/webui/static/`, then builds Go.
- `docker-compose.yml` (prod: the `cinefilo` service only, on the external network `infra_cinefilo` (shared only with the gateway and Postgres)) and `docker-compose.dev.yml` (Postgres for dev and tests).

Deploy steps are in `docs/deploy.md`.

## Commands

Everything goes through `make` (`make help` lists targets). Go is **not** installed locally: Go commands run in the `golang:1.26-alpine` image with a shared module cache volume (`cinefilo-gomod`).

```bash
make dev         # dev-api + dev-web together
make dev-api     # dev Postgres + Go API on :8080 (no auth, trusts Remote-User from localhost)
make dev-web     # Vite on :3000, proxies /api to :8080 as user "dev" (override with DEV_USER=name)
make test        # go test (integration tests use the cinefilo_test DB) + vitest
make lint        # gofmt, go vet, tsc, oxlint
make prod-up     # build the image and run it behind the infra (needs .env with DATABASE_URL)
```

Run a single test:
- Go: `docker run --rm -v $PWD/api:/src -w /src -v cinefilo-gomod:/go/pkg/mod golang:1.26-alpine go test ./internal/ -run TestCRUDAndIsolation`. Repo integration tests run only when `TEST_DATABASE_URL` is set.
- Web: `cd web && npx vitest run src/lib/schema.test.ts`

## Architecture

- **Auth (forward-auth, in the infra repo):** the gateway asks Authelia about every `/cinefilodelcazzo/*` request. Only LLDAP group `cinefilo` is allowed. The gateway copies `Remote-User/Email/Name`, overwriting anything the client sent, strips `/cinefilodelcazzo` and proxies to `cinefilo:8080`. The API (`api/internal/auth`) trusts those headers **only** when the TCP peer is in `TRUSTED_PROXY`, the gateway's fixed IP `172.31.12.10` on `infra_cinefilo`. Do not add chi's `RealIP` middleware: it would let `X-Forwarded-For` bypass this check. `DEV_USER` bypasses auth and is for local dev only.
- **Base path:** the app lives under `/cinefilodelcazzo`.
  - Vite `base` and the router `base` come from `CINEFILO_BASE` (`/` in dev).
  - In-app links and `navigate()` must use the typed `paths` proxy from `web/src/router.ts`, never strings starting with `/`, because the router does not add the base to those.
  - ky uses `${BASE_URL}api/`.
  - The API prefixes `thumbnailUrl` with `PUBLIC_BASE_PATH`.
  - Logout goes to `${origin}/auth/logout` (`VITE_AUTH_URL` overrides it).
- **Data is per user:** every query in `api/internal/films/repo.go` is scoped by `owner = Remote-User`. Another user's film returns 404, not 403. Names are unique per owner. Sorting uses a whitelist (`sortColumns`) because the column is interpolated into SQL.
- **Slugs:** page URLs are `/films/<slug>` (`films.Slugify`: lowercase ASCII, accents stripped, `-`; collisions get `-2`, `-3`). `GET /api/films/{ref}` (`Repo.GetByRef`) resolves the current slug, then an old one from `film_slug_aliases` (filled on rename), then a numeric id. Every other endpoint keeps the numeric id. Rows without a slug are backfilled at startup (`Repo.BackfillSlugs`). In the web app, links use `film.slug`, and `useCanonicalSlug` (`web/src/lib/canonical.ts`) rewrites an old URL to the current one.
- **Thumbnails:** stored as `bytea` with `thumbnail_mime`. JSON responses carry `thumbnailUrl` (`/api/films/{id}/thumbnail?v=<updatedAt>`) and never the bytes. The endpoint sets an ETag. Uploads arrive as multipart (`thumbnail` field, max 20MB, MIME detected from content: jpeg/png/webp). On update, no file keeps the existing image and `removeThumbnail=true` clears it.
- **TMDB title autocomplete:** `api/internal/tmdb` proxies TMDB so the token stays server-side. It uses `TMDB_API_TOKEN`, the v4 "API Read Access Token" (the v3 API key is not used), with `language=it-IT`. `GET /api/lookup?q=` returns suggestions over movies and series. `GET /api/lookup/{movie|tv}/{id}` returns prefill data:
  - for movies, the Italian theatrical release date (type 3, then 2, else the world date);
  - for series, first and last air date, the last only when the series has ended;
  - `anime` = genre 16 plus Japanese origin;
  - IMDb and TMDB links, and a poster URL.
  - `platforms`: Italian subscription services from `watch/providers` (JustWatch data, credited in the footer), with names normalised by `providerNames`. They are stored on the film (`platforms TEXT[]`) and edited in the form against the `PLATFORMS` list in `web/src/lib/api.ts`. A film picked from TMDB stores `tmdb_id`/`tmdb_type`; `GET /api/films/{id}` then re-reads its platforms (`films.PlatformChecker`, 3s timeout, TMDB cache 1h) and saves them if they changed, overwriting manual edits. On TMDB errors the stored list is served.

  When no file is uploaded, `posterUrl` on create/update is downloaded by `FetchPoster` and stored as the thumbnail. Only URLs under `ImageBase` are accepted, and redirects to other hosts are blocked (SSRF). Without the token, lookup returns 503 and the web form (`TitleSearch.tsx`) falls back to a plain title input. The footer carries the attribution TMDB requires.
- **Watch queue:** `queue_pos` orders the unseen films of each type (`/queue` page, `PUT /api/queue/{type}` with `{"ids": [...]}` in order, `Repo.Reorder` in one transaction). NULL means not ordered and sorts last. Marking a film seen or changing its type clears the position.
- **Push notifications (CDC-14):** `api/internal/push`. `push.Job` runs in a goroutine (every 5 min, acts once a day after 9:00 Europe/Rome; `time/tzdata` is embedded because distroless has no zoneinfo). It announces unseen films released in 7 days to owners with a subscription: one notification per owner (the film, or a summary). `push_sent` prevents duplicates; `push_runs.last_day` lets it catch up days missed while the container was down; a failed delivery leaves the day open for the next tick. Subscriptions that answer 404/410 are deleted. Routes: `GET /api/push/key`, `POST`/`DELETE /api/push/subscribe`, `POST /api/push/test`; without `VAPID_*` keys they answer 503 and the job does not start. Web: `web/src/lib/push.ts` and the user menu; `public/sw.js` shows the notification and opens `url` on tap. Integration tests share the test DB, hence `go test -p 1`.
- **Migrations:** `api/migrations/*.sql` (goose annotations) are embedded and applied on startup by `internal.OpenDB`. Add a new numbered file; do not edit applied ones.
- **Handlers vs store:** `films.Handler` depends on the `films.Store` interface. `internal/server_test.go` tests the routes with an in-memory store, and `films/repo_test.go` tests the real SQL.
- **Frontend data flow:** `web/src/lib/api.ts` defines router `query()`s (`getFilms`, `getFilm`, `getMe`). Pages read them through `createMemo` under the `<Loading>`/`<Errored>` boundaries in `App.tsx`. Mutations are plain async functions that call ky and then `revalidate()` the query keys. A 401 reloads the page so Caddy redirects to Authelia. Form validation lives in `web/src/lib/schema.ts` (valibot), which also builds the multipart body (links become repeated `links` fields).
- **Solid 2 is not 1.x.** Read `web/AGENTS.md` before writing Solid code: no prop destructuring, two-argument `createEffect`, `<Loading>`/`<Errored>` instead of Suspense/ErrorBoundary, imports from `@solidjs/web`. Kobalte, TanStack Query and modular-forms do not support Solid 2, so they are not used.
- **solid-ui** components in `web/src/components/ui/` are generated by `npx solidui-cli@latest add <name>`, built on `@ui-sdk/solid` (beta). Docs for the underlying parts are in `web/node_modules/@ui-sdk/solid/docs/`. Dark mode uses the `.dark` class, set from `prefers-color-scheme` in `src/Document.tsx`.
- **Static serving:** `api/internal/webui` serves the embedded build, with an `index.html` fallback for SPA routes and immutable caching of `assets/`. In a plain checkout `static/` holds only `.gitkeep`, and the handler answers 404.

## Config

- **`.env`** (git-ignored, template `.env.default`): `DATABASE_URL`, `PUBLIC_BASE_PATH`, `TMDB_API_TOKEN` and the optional `VAPID_PUBLIC_KEY`/`VAPID_PRIVATE_KEY`/`VAPID_SUBJECT` (generate once with `make vapid`; new keys invalidate every subscription).
- **`DATABASE_URL`** comes from `make db-url NOME=cinefilo` in the infra repo, plus `&pool_max_conns=3`, because the shared Postgres allows only a few connections for all apps.
- **Users, gateway routes and access rules** live in the infra repo (`caddy/sites/cinefilo.caddy`, `authelia/configuration.yml`).

## Commits

Whenever a commit is requested, make it with **better-commits** (config in `.better-commits.json`), never with plain `git commit`. Stage the files first, then run it non-interactively:

```bash
better-commits --no-interactive --type <feat|fix|docs|refactor|perf|test|build|ci|chore> \
  --scope <web|api|db|deploy|docs> --ticket <CDC-NN> --title "<imperative summary>" \
  --body "<why>" --custom-footer "Co-Authored-By: ..."
```

- The result looks like `feat(web): [CDC-02] add header searchbox`.
- `--ticket` is the `status.md` ID. Leave it out when the change belongs to no ticket.
- `--dry-run` previews the message.
- When a commit closes a ticket, set it to `FATTO` in `status.md` in the same commit.
