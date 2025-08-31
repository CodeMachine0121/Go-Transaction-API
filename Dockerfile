# syntax=docker/dockerfile:1

# Build stage
FROM golang:1.24 AS builder
WORKDIR /src

# Ensure a static binary for a minimal runtime image
ENV CGO_ENABLED=0

# Cache modules separately
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source
COPY . .

# Build the server binary
RUN go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

# Runtime stage (distroless, non-root)
FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app

COPY --from=builder /out/server /app/server

ENV GIN_MODE=release
EXPOSE 8080

# Run as non-root by default (provided by base image)
ENTRYPOINT ["/app/server"]
