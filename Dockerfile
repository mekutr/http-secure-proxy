# -------- Build stage --------
FROM golang:1.25-alpine AS builder

# Enable module mode
ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

WORKDIR /app

# Install git (needed for some Go modules)
RUN apk add --no-cache git

# Copy the source
COPY . .

# Build the binary
RUN go build -o app ./cmd/server


# -------- Runtime stage --------
FROM debian:12-slim
RUN apt-get update && apt-get install -y procps

WORKDIR /app

# Copy the compiled binary
COPY --from=builder /app/app .

# Expose the port the app listens on
EXPOSE 9090

# Environment variables
ENV PROXY_PORT=9090 \
    PROXY_TARGET_URL=http://host.docker.internal:9191 \
    ENABLE_PRETTY_LOGGING=true

# Run the binary
ENTRYPOINT ["/app/app"]
