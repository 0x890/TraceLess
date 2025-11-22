#!/bin/bash

# TraceLess Build Script
# Builds optimized binaries for multiple platforms

set -e

VERSION="1.0.0"
BUILD_DIR="build"
BINARY_NAME="traceless"

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}"
echo "╔════════════════════════════════════════════════════════════════╗"
echo "║                   TraceLess Build Script                      ║"
echo "║                         v${VERSION}                              ║"
echo "╚════════════════════════════════════════════════════════════════╝"
echo -e "${NC}"

# Create build directory
mkdir -p $BUILD_DIR

# Build for Linux (most common target)
echo -e "${YELLOW}🔨 Building for Linux AMD64...${NC}"
GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o $BUILD_DIR/$BINARY_NAME-linux-amd64
echo -e "${GREEN}✅ Linux AMD64 build complete${NC}"

# Build for Linux ARM64 (Raspberry Pi, AWS Graviton, etc.)
echo -e "${YELLOW}🔨 Building for Linux ARM64...${NC}"
GOOS=linux GOARCH=arm64 go build -ldflags "-s -w" -o $BUILD_DIR/$BINARY_NAME-linux-arm64
echo -e "${GREEN}✅ Linux ARM64 build complete${NC}"

# Build for macOS Intel
echo -e "${YELLOW}🔨 Building for macOS AMD64...${NC}"
GOOS=darwin GOARCH=amd64 go build -ldflags "-s -w" -o $BUILD_DIR/$BINARY_NAME-darwin-amd64
echo -e "${GREEN}✅ macOS AMD64 build complete${NC}"

# Build for macOS Apple Silicon
echo -e "${YELLOW}🔨 Building for macOS ARM64...${NC}"
GOOS=darwin GOARCH=arm64 go build -ldflags "-s -w" -o $BUILD_DIR/$BINARY_NAME-darwin-arm64
echo -e "${GREEN}✅ macOS ARM64 build complete${NC}"

# Build for Windows
echo -e "${YELLOW}🔨 Building for Windows AMD64...${NC}"
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w" -o $BUILD_DIR/$BINARY_NAME-windows-amd64.exe
echo -e "${GREEN}✅ Windows AMD64 build complete${NC}"

echo ""
echo -e "${BLUE}📦 Build Summary:${NC}"
ls -lh $BUILD_DIR/

echo ""
echo -e "${GREEN}✅ All builds complete!${NC}"
echo ""
echo -e "${YELLOW}Usage:${NC}"
echo "  Linux:   ./$BUILD_DIR/$BINARY_NAME-linux-amd64"
echo "  macOS:   ./$BUILD_DIR/$BINARY_NAME-darwin-arm64"
echo "  Windows: $BUILD_DIR\\$BINARY_NAME-windows-amd64.exe"
echo ""
echo -e "${YELLOW}Install (Linux/macOS):${NC}"
echo "  sudo cp $BUILD_DIR/$BINARY_NAME-linux-amd64 /usr/local/bin/$BINARY_NAME"
