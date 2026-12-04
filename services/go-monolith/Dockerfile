# Build stage
FROM golang:1.26-alpine AS builder
ENV GOTOOLCHAIN=local
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /monolith ./cmd/all-in-one/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -o /db-backup ./cmd/db-backup

# Runtime stage
FROM alpine:3.24
ARG POSTGRES_CLIENT_MAJOR=16
RUN apk add --no-cache ca-certificates wget "postgresql${POSTGRES_CLIENT_MAJOR}-client" tzdata
RUN addgroup -S -g 10001 maxx && adduser -S -u 10001 -G maxx maxx \
    && install -d -m 0700 -o maxx -g maxx /app/data /app/producer-documents
ENV PRODUCER_DOCUMENTS_DIR=/app/producer-documents
WORKDIR /app
COPY --from=builder /monolith /app/monolith
COPY --from=builder /db-backup /app/db-backup
USER 10001:10001
EXPOSE 8081
CMD ["/app/monolith"]
