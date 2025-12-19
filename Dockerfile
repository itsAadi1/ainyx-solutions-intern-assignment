# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod ./
COPY go.sum* ./
RUN go mod download

# Copy source code
COPY . .

# Generate SQLC code
# RUN go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0
RUN apk add --no-cache curl \
 && curl -L https://github.com/sqlc-dev/sqlc/releases/download/v1.30.0/sqlc_1.30.0_linux_amd64.tar.gz \
 | tar -xz -C /usr/local/bin sqlc

RUN cd db/sqlc && sqlc generate

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/bin/server ./cmd/server

# Runtime stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/bin/server .

EXPOSE 8080

CMD ["./server"]
