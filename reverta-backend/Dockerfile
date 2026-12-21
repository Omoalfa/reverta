# syntax=docker/dockerfile:1

# Reverta backend: the Go binary that serves the API, the admin and the landing page.
#
# Three stages. Only the last one ships:
#   assets  builds the admin and landing CSS/JS into public/build
#   build   compiles the Go binary
#   runtime the binary, public/ and a writable storage/ on Alpine, as a non-root user (uid 10001)
#
# The first two stages run on the machine doing the build ($BUILDPLATFORM) and cross-compile, so an
# arm64 image builds quickly on an amd64 CI runner without emulating anything.
#
# Build:   docker buildx build --platform linux/amd64,linux/arm64 -t reverta-backend .
# Run:     the image serves by default. The same image runs the other processes:
#            migrate --force   apply migrations (run once, before a release starts serving)
#            schedule:work     the scheduler (exactly one copy: it charges rent)

ARG GO_VERSION=1.27
ARG NODE_VERSION=24
ARG ALPINE_VERSION=3.23

# ---- assets ---------------------------------------------------------------------------------
# Debian-based Node, not Alpine: Vite's native bundler ships prebuilt binaries for glibc first.
FROM --platform=$BUILDPLATFORM node:${NODE_VERSION}-slim AS assets
WORKDIR /src

# Dependencies first, so this layer stays cached until the lockfile changes.
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci

COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

# ---- build ----------------------------------------------------------------------------------
FROM --platform=$BUILDPLATFORM golang:${GO_VERSION}-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

# TARGETOS/TARGETARCH come from buildx (--platform). CGO off gives a static binary that needs no
# C libraries at runtime. -trimpath and -s -w drop local paths and debug symbols. The timetzdata tag
# embeds the time-zone database in the binary, so rent and deadline dates are right without tzdata.
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -tags timetzdata -ldflags="-s -w" -o /out/reverta .

# ---- runtime --------------------------------------------------------------------------------
FROM alpine:${ALPINE_VERSION} AS runtime

# No RUN steps here on purpose: nothing executes as the target architecture, so an arm64 image
# builds on an amd64 machine without QEMU. Alpine already ships the CA certificates that HTTPS calls
# (Paystack) need, and the time zones are inside the binary.

# The framework reads public/ and storage/ from the directory it starts in, so everything lives here.
WORKDIR /app

COPY --from=build /out/reverta ./reverta
COPY --from=assets /src/public ./public
# storage/ is the only place the app writes (uploads, local logs). Mount a volume here, or uploads
# are lost when the container is replaced.
COPY --chown=10001:10001 storage ./storage

# A numeric non-root user: it needs no entry in /etc/passwd, so no adduser step.
USER 10001:10001

# Safe production defaults. Everything else (APP_KEY, APP_URL, DATABASE_URL, ...) comes from the
# environment at run time: nothing secret is baked into the image.
ENV APP_ENV=production \
    APP_DEBUG=false \
    LOG_CHANNEL=stderr \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=8000

EXPOSE 8000

ENTRYPOINT ["/app/reverta"]
