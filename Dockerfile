# ===== build stage =====
FROM golang:1.22-alpine AS builder

WORKDIR /src

RUN apk add --no-cache ca-certificates

COPY go.mod ./
# COPY go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags="-s -w" \
  -o /out/dotplus-api ./cmd/dotplus-api


# ===== runtime stage =====
FROM nigdanil/dotplus-cli:1.0.0

WORKDIR /app
COPY --from=builder /out/dotplus-api /app/dotplus-api

# ensure curl exists for HEALTHCHECK (works for both alpine/apk and debian/apt images)
RUN set -eux; \
    if command -v curl >/dev/null 2>&1; then exit 0; fi; \
    if command -v apk >/dev/null 2>&1; then \
      apk add --no-cache curl; \
      exit 0; \
    fi; \
    if command -v apt-get >/dev/null 2>&1; then \
      apt-get update && apt-get install -y --no-install-recommends curl && rm -rf /var/lib/apt/lists/*; \
      exit 0; \
    fi; \
    echo "No package manager found to install curl" >&2; exit 1

# --- locate dotplus binary and expose it as /usr/local/bin/dotplus-cli ---
RUN set -eux; \
    mkdir -p /usr/local/bin; \
    if [ -x /usr/local/bin/dotplus-cli ]; then exit 0; fi; \
    if command -v dotplus-cli >/dev/null 2>&1; then \
      ln -sf "$(command -v dotplus-cli)" /usr/local/bin/dotplus-cli; \
    elif command -v dotplus >/dev/null 2>&1; then \
      ln -sf "$(command -v dotplus)" /usr/local/bin/dotplus-cli; \
    else \
      p="$(find / -type f -perm -111 -name '*dotplus*' 2>/dev/null | grep -v '/app/dotplus-api' | head -n 1)"; \
      test -n "$p"; \
      ln -sf "$p" /usr/local/bin/dotplus-cli; \
    fi; \
    /usr/local/bin/dotplus-cli --help | head -n 5

ENV APP_PORT=8787 \
    MAX_UPLOAD_MB=25 \
    MAX_CONCURRENCY=2 \
    DOTPLUS_BIN=/usr/local/bin/dotplus-cli

EXPOSE 8787
ENTRYPOINT ["/app/dotplus-api"]

HEALTHCHECK --interval=10s --timeout=3s --retries=10 \
  CMD sh -lc 'curl -fsS http://127.0.0.1:8787/health >/dev/null'
