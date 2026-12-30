# ─── Stage 1: Build ──────────────────────────────────────────────────────────
# Use the official Go image to compile a statically linked binary.
FROM golang:1.24-alpine AS builder

# Install git so `go mod download` can fetch dependencies from VCS.
RUN apk add --no-cache git

WORKDIR /app

# Copy dependency manifests first so Docker can cache the download layer
# independently of source changes.
COPY go.mod go.sum ./
RUN go mod download

# Copy the full source tree and build a statically linked binary.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o crm-api ./cmd/api/main.go

# ─── Stage 2: Runtime ────────────────────────────────────────────────────────
# Minimal Alpine image — small attack surface, fast pull.
FROM alpine:3.21

# ca-certificates: provides the system trust store so the Go TLS client can
# verify outbound HTTPS connections (e.g. any third-party API calls).
# Our server.crt is self-signed, but installing this package is best practice
# and required if the app ever makes outbound TLS calls.
RUN apk add --no-cache ca-certificates

WORKDIR /app

# Copy the compiled binary from the build stage.
COPY --from=builder /app/crm-api .

# Copy TLS certificate and key used by ListenAndServeTLS.
# The certs/ folder must contain server.crt and server.key.
COPY certs/ ./certs/

# Update the system certificate store so the Alpine trust store includes any
# CA certificates placed in certs/.  If server.crt is self-signed you can also
# copy it into /usr/local/share/ca-certificates/ and run update-ca-certificates.
COPY certs/server.crt /usr/local/share/ca-certificates/crm-api-server.crt
RUN update-ca-certificates

# The API listens on HTTPS port 8443.
EXPOSE 8443

# Run as a non-root user for defence-in-depth.
RUN addgroup -S appgroup && adduser -S appuser -G appgroup
USER appuser

ENTRYPOINT ["./crm-api"]
