# Build stage for Go binaries
FROM golang:alpine AS builder

WORKDIR /app

# Copy dependencies list and download
COPY go.mod go.sum ./
RUN go mod download

# Copy source code and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o ad-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o ad-worker ./cmd/worker

# Build stage for React frontends
FROM node:20-alpine AS frontend-builder
WORKDIR /app

# Copy package descriptors first to leverage Docker cache
COPY web/admin-dashboard/package*.json ./web/admin-dashboard/
RUN cd web/admin-dashboard && npm ci

COPY web/ads-owners/package*.json ./web/ads-owners/
RUN cd web/ads-owners && npm ci

# Copy frontend source code
COPY web/admin-dashboard/ ./web/admin-dashboard/
COPY web/ads-owners/ ./web/ads-owners/

# Build admin-dashboard
RUN cd web/admin-dashboard && npm run build

# Build ads-owners in production mode with mock services disabled
RUN echo "VITE_API_BASE_URL=/py/v1" > web/ads-owners/.env && \
    echo "VITE_ENABLE_MOCK_SERVICES=false" >> web/ads-owners/.env && \
    cd web/ads-owners && npm run build

# Production stage
FROM alpine:3.19

WORKDIR /app

# Install certificates for secure calls
RUN apk --no-cache add ca-certificates tzdata

# Run as non-root user for security
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

# Copy Go binaries
COPY --from=builder /app/ad-api .
COPY --from=builder /app/ad-worker .
COPY migrations ./migrations

# Copy built frontend assets
COPY --from=frontend-builder /app/web/admin-dashboard/dist ./web/admin-dashboard/dist
COPY --from=frontend-builder /app/web/ads-owners/dist ./web/ads-owners/dist

EXPOSE 8080

CMD ["./ad-api"]
