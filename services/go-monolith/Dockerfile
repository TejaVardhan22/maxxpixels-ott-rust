# Build stage
FROM golang:1.25-alpine AS builder
ENV GOTOOLCHAIN=auto
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /monolith ./cmd/all-in-one/main.go

# Runtime stage
FROM alpine:3.19
RUN apk add --no-cache ca-certificates wget postgresql-client tzdata
WORKDIR /app
COPY --from=builder /monolith /app/monolith
EXPOSE 8081
CMD ["/app/monolith"]
