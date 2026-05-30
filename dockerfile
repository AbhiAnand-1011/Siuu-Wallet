# ---- Build Stage ----
FROM golang:alpine AS builder

WORKDIR /app

# Download dependencies first (caches this layer)
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the engine
COPY . .

# Build a statically linked binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o siuu-core ./cmd/relay/main.go

# ---- Runtime Stage ----
FROM alpine:latest

WORKDIR /app

# Pull the binary from the build stage
COPY --from=builder /app/siuu-core .

# Expose the API Bouncer port
EXPOSE 8080

CMD ["./siuu-core"]