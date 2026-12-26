# syntax=docker/dockerfile:1

# Stage 1: build the static Astro site.
FROM node:26-alpine AS web
# Node 26 no longer bundles corepack.
RUN npm install -g pnpm@10
WORKDIR /src/web
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

# Stage 2: build the static Go binary; the site is embedded from web/dist.
FROM golang:1.26 AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
ARG REVISION=unknown
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X github.com/alvaroofernaandez/familista/internal/app.revision=${REVISION}" -o /out/familista ./cmd/familista \
 && mkdir -p /out/data

# Stage 3: distroless runtime, non-root.
FROM gcr.io/distroless/static-debian12:nonroot
ARG REVISION=unknown
LABEL org.opencontainers.image.title="Familista" \
      org.opencontainers.image.source="https://github.com/alvaroofernaandez/familista" \
      org.opencontainers.image.revision="${REVISION}"
COPY --from=go /out/familista /familista
COPY --from=go --chown=10001:10001 /out/data /data
ENV ADDR=:8080 DATABASE_PATH=/data/familista.sqlite
VOLUME /data
EXPOSE 8080
WORKDIR /
USER 10001:10001
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 CMD ["/familista", "healthcheck"]
ENTRYPOINT ["/familista"]
