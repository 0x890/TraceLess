# TraceLess Dockerfile
# Lightweight container for scanning host processes

FROM golang:1.21-alpine AS builder

WORKDIR /build

# Install build dependencies
RUN apk add --no-cache git make

# Copy source
COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-s -w" -a -installsuffix cgo -o traceless .

# Final stage - minimal image
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/traceless .

# Set required environment variable
ENV TRACELESS_AUTHORIZED=yes

# Note: TraceLess must run as root to access /proc files for all processes
# While running as non-root would be more secure, the tool requires elevated
# privileges to scan process memory and environment variables.
# When using with --pid=host, ensure proper authorization.

ENTRYPOINT ["/app/traceless"]
CMD ["-v"]

# Labels
LABEL maintainer="TraceLess Security"
LABEL description="Real-Time Process Exposure Detection Tool"
LABEL version="1.0.0"

# Usage:
# Build: docker build -t traceless:latest .
# Run:   docker run --rm --pid=host --privileged traceless:latest
#
# Note: Requires --pid=host to access host processes
#       Requires --privileged to read /proc files from host
#       Container runs as root to access process information
