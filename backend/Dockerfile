# syntax=docker/dockerfile:1.7

# ---- Build stage: workspace-aware Go compile ----
FROM golang:1.25-alpine AS builder

WORKDIR /src

# Copy workspace + every module's go.mod (so go.work is satisfiable) BEFORE
# copying any source. Lets Docker cache `go mod download` across source edits.
COPY go.work ./
COPY lib/go.mod ./lib/
COPY backend/go.mod ./backend/
COPY cli/go.mod ./cli/

# Download dependencies for the module we actually build.
RUN cd backend && go mod download

# Now copy sources. cli/ is referenced by go.work but not built here, so a stub
# package suffices — copy only its go.mod (already above).
COPY lib ./lib
COPY backend ./backend

# Produce a static, stripped binary for the runtime stage.
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" \
    -o /out/api ./backend

# ---- Runtime stage: tiny image, non-root, healthcheck-ready ----
FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget \
    && addgroup -S goose && adduser -S -G goose goose \
    && mkdir -p /data && chown goose:goose /data

WORKDIR /app
COPY --from=builder /out/api /app/api

USER goose

EXPOSE 8080
VOLUME ["/data"]

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://127.0.0.1:8080/health || exit 1

ENTRYPOINT ["/app/api"]
CMD ["--data", "/data/catalog.json", "--addr", ":8080"]
