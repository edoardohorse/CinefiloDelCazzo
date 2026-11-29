# CinefiloDelCazzo: un solo binario Go con il frontend SolidJS incorporato.
FROM node:24-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
# Percorso pubblico dietro il gateway condiviso (https://<dominio>/cinefilodelcazzo/).
ARG CINEFILO_BASE=/cinefilodelcazzo/
# Version shown in the footer (git describe) (.git is not in the build context: make prod-up passes it).
ARG CINEFILO_VERSION=dev
RUN CINEFILO_BASE=$CINEFILO_BASE CINEFILO_VERSION=$CINEFILO_VERSION npm run build

FROM golang:1.26-alpine AS api
WORKDIR /src
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
COPY --from=web /web/dist/client/ ./internal/webui/static/
ARG CINEFILO_VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags="-s -w -X github.com/cinefilodelcazzo/api/internal/version.Version=$CINEFILO_VERSION" \
    -o /out/cinefilo ./cmd/api

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=api /out/cinefilo /usr/local/bin/cinefilo
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/cinefilo"]
