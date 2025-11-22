#!/bin/bash

# Docker Container Scanning Example
# Demonstrates how to scan Docker containers for exposed secrets

set -e

echo "🐳 Docker Container Security Scan"
echo ""

# Check if docker is installed
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed"
    exit 1
fi

# Get all running container IDs
CONTAINERS=$(docker ps -q)

if [ -z "$CONTAINERS" ]; then
    echo "ℹ️  No running containers found"
    exit 0
fi

echo "Found $(echo "$CONTAINERS" | wc -l) running container(s)"
echo ""

# Export authorization
export TRACELESS_AUTHORIZED=yes

# Scan each container
for CONTAINER_ID in $CONTAINERS; do
    CONTAINER_NAME=$(docker inspect -f '{{.Name}}' $CONTAINER_ID | sed 's/\///')
    CONTAINER_PID=$(docker inspect -f '{{.State.Pid}}' $CONTAINER_ID)

    echo "╔════════════════════════════════════════════════════════════════╗"
    echo "║ Container: $CONTAINER_NAME"
    echo "║ ID:        $CONTAINER_ID"
    echo "║ PID:       $CONTAINER_PID"
    echo "╚════════════════════════════════════════════════════════════════╝"
    echo ""

    if [ "$CONTAINER_PID" -eq "0" ]; then
        echo "⚠️  Container is not running or PID is unavailable"
        echo ""
        continue
    fi

    # Run TraceLess on container processes
    ./traceless -pid $CONTAINER_PID

    echo ""
    echo "---"
    echo ""
done

echo "✅ Scan complete"
