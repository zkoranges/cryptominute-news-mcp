# Build stage
FROM golang:1.23-bookworm AS builder
WORKDIR /app
COPY go.mod ./
COPY *.go ./
COPY schemas/ ./schemas/
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /cryptominute-news-mcp .

# Runtime stage
FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /cryptominute-news-mcp /app/cryptominute-news-mcp
RUN groupadd --system appgroup && adduser --system --ingroup appgroup --no-create-home mcpuser
RUN chown -R mcpuser:appgroup /app
USER mcpuser
EXPOSE 8088
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8088/health || exit 1
ENTRYPOINT ["/app/cryptominute-news-mcp"]
LABEL org.opencontainers.image.source="https://github.com/zkoranges/cryptominute-news-mcp"
