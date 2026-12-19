# google-console-seo-geo — SEO, Google Search Console & GEO auditor
# Configuration: config/default.env (built in) + optional custom.env, see there.

# --- Stage 1: Go backend ---
FROM golang:1.26-alpine AS go-builder

RUN apk add --no-cache gcc musl-dev

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

ARG VERSION=dev
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w -X main.version=${VERSION}" -o /app/server ./cmd/server

# --- Stage 2: Astro frontend ---
FROM node:22-alpine AS web-builder

WORKDIR /web

COPY web/package.json web/package-lock.json ./
RUN npm ci --ignore-scripts

COPY web/ ./

# Built with a placeholder base; the entrypoint replaces it with BASE_PATH at
# start, so one image works at "/" and under any subpath.
ENV BASE_PATH=/__SEO_BASE_PATH__
RUN npm run build && npm prune --omit=dev

# --- Stage 3: runtime ---
FROM alpine:3.22

ARG VERSION=dev
LABEL org.opencontainers.image.title="google-console-seo-geo" \
      org.opencontainers.image.description="Self-hosted SEO, Google Search Console and GEO / AI readiness auditor" \
      org.opencontainers.image.source="https://github.com/henosch/google-console-seo-geo" \
      org.opencontainers.image.url="https://github.com/henosch/google-console-seo-geo" \
      org.opencontainers.image.authors="henosch@github" \
      org.opencontainers.image.licenses="MIT" \
      org.opencontainers.image.version="${VERSION}"
ENV APP_VERSION=${VERSION}

RUN apk add --no-cache ca-certificates nodejs tini su-exec \
 && addgroup -S -g 10001 app && adduser -S -D -H -u 10001 -G app -h /app app

WORKDIR /app

COPY --from=go-builder /app/server ./server
COPY --from=web-builder /web/dist ./web/dist.template
COPY --from=web-builder /web/node_modules ./web/node_modules
COPY --from=web-builder /web/package.json ./web/package.json
COPY config/default.env ./config/default.env
COPY docker-entrypoint.sh docker-healthcheck.sh ./

RUN chmod +x docker-entrypoint.sh docker-healthcheck.sh \
 && mkdir -p /app/data && chown app:app /app/data /app/web

VOLUME /app/data
EXPOSE 9911 9980

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
  CMD ["/app/docker-healthcheck.sh"]

ENTRYPOINT ["/sbin/tini", "--", "/app/docker-entrypoint.sh"]
