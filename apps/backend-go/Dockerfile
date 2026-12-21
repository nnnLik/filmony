# Align with go.mod; override: docker build --build-arg GO_VERSION=1.26.12
ARG GO_VERSION=1.26.12
ARG DEBIAN_VERSION=bookworm
# Override in CI (e.g. public.ecr.aws/docker/library/golang:1.26.12-bookworm) to avoid Docker Hub rate limits.
ARG GO_IMAGE=golang:${GO_VERSION}-${DEBIAN_VERSION}
ARG DEBIAN_IMAGE=debian:${DEBIAN_VERSION}-slim

# -----------------------------------------------------------------------------
# Shared Go toolchain (builder + dev-live)
# -----------------------------------------------------------------------------
FROM ${GO_IMAGE} AS go-base
WORKDIR /src
ENV CGO_ENABLED=0 \
    GOTOOLCHAIN=local \
    PATH="/usr/local/go/bin:${PATH}"
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates git postgresql-client \
    && rm -rf /var/lib/apt/lists/*

# -----------------------------------------------------------------------------
# Dependencies — layer cache busts only on go.mod / go.sum changes
# -----------------------------------------------------------------------------
FROM go-base AS deps
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

# CLI/tests in compose (backend-go-tool): modules baked in — not BuildKit-only cache.
FROM go-base AS tool
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

# -----------------------------------------------------------------------------
# Compile binaries (mod + go build caches via BuildKit)
# -----------------------------------------------------------------------------
FROM deps AS builder
ARG TARGETOS=linux
ARG TARGETARCH
ENV GOFLAGS=-trimpath
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    mkdir -p /out \
    && GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" \
       go build -ldflags="-s -w" -o /out/filmony-api ./cmd/filmony-api \
    && GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" \
       go build -ldflags="-s -w" -o /out/filmony-worker ./cmd/filmony-worker \
    && GOOS="${TARGETOS}" GOARCH="${TARGETARCH}" \
       go build -ldflags="-s -w" -o /out/filmony-cli ./cmd/filmony-cli

# -----------------------------------------------------------------------------
# dev — local compose: curl healthchecks, same image for api / worker / cli
#   docker build --target dev -t filmony-go:dev .
# -----------------------------------------------------------------------------
FROM ${DEBIAN_IMAGE} AS dev
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*
COPY --from=builder /out/filmony-api /usr/local/bin/filmony-api
COPY --from=builder /out/filmony-worker /usr/local/bin/filmony-worker
COPY --from=builder /out/filmony-cli /usr/local/bin/filmony-cli
WORKDIR /opt/filmony
ENV HTTP_ADDR=:8080
EXPOSE 8080
CMD ["filmony-api"]

# -----------------------------------------------------------------------------
# dev-live — mount ./backend-go → /src; recompile on start without image rebuild
#   docker run --rm -v "$PWD:/src" -p 8080:8080 filmony-go:dev-live
# -----------------------------------------------------------------------------
FROM go-base AS dev-live
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
WORKDIR /src
ENV HTTP_ADDR=:8080
EXPOSE 8080
CMD ["go", "run", "./cmd/filmony-api"]

# -----------------------------------------------------------------------------
# prod — static binaries plus curl for the compose healthcheck.
# Listen address comes from PORT (prod 6949) when HTTP_ADDR is unset.
# -----------------------------------------------------------------------------
FROM ${DEBIAN_IMAGE} AS prod
RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*
COPY --from=builder /out/filmony-api /usr/local/bin/filmony-api
COPY --from=builder /out/filmony-worker /usr/local/bin/filmony-worker
COPY --from=builder /out/filmony-cli /usr/local/bin/filmony-cli
COPY db/migrations /opt/filmony/db/migrations
WORKDIR /opt/filmony
ENV MIGRATIONS_DIR=/opt/filmony/db/migrations
EXPOSE 8080
CMD ["filmony-api"]
