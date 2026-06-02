ARG BUILD_FROM=ghcr.io/home-assistant/aarch64-base-debian:bookworm

FROM node:20-bookworm-slim AS frontend
WORKDIR /src/ui
COPY ui/package*.json ./
RUN npm ci
COPY ui/ ./
RUN npm run build

FROM golang:1.24-bookworm AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=1 go build -o /out/scryvex ./cmd/scryvex

FROM ${BUILD_FROM}
SHELL ["/bin/bash", "-o", "pipefail", "-c"]

ARG TARGETARCH
ARG GO2RTC_VERSION=1.9.7

RUN apt-get update \
  && apt-get install -y --no-install-recommends \
    ca-certificates \
    curl \
    ffmpeg \
    jq \
  && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=backend /out/scryvex /app/scryvex
COPY --from=frontend /src/ui/dist /app/ui/dist
COPY addons/scryvex/go2rtc.yaml.example /app/go2rtc.yaml.example
COPY addons/scryvex/run.sh /run.sh

RUN case "${TARGETARCH}" in \
    amd64) GO2RTC_ARCH="amd64" ;; \
    arm64) GO2RTC_ARCH="arm64" ;; \
    *) echo "Unsupported architecture: ${TARGETARCH}" >&2; exit 1 ;; \
  esac \
  && curl -fsSL "https://github.com/AlexxIT/go2rtc/releases/download/v${GO2RTC_VERSION}/go2rtc_linux_${GO2RTC_ARCH}" -o /app/go2rtc \
  && chmod +x /app/go2rtc /app/scryvex /run.sh

EXPOSE 1994 1984 8554
CMD ["/run.sh"]
