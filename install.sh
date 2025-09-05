#!/bin/bash

# Limitless CLI Installation Script

set -e

echo "🚀 Installing Limitless CLI..."
echo

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "❌ Go is not installed. Please install Go 1.21+ first:"
    echo "   https://golang.org/doc/install"
    exit 1
fi

# Check Go version
GO_VERSION=$(go version | grep -o 'go[0-9]\+\.[0-9]\+' | sed 's/go//')
REQUIRED_VERSION="1.21"

if ! printf '%s\n%s\n' "$REQUIRED_VERSION" "$GO_VERSION" | sort -V -C; then
    echo "❌ Go version $GO_VERSION is too old. Please upgrade to Go $REQUIRED_VERSION+:"
    echo "   https://golang.org/doc/install"
    exit 1
fi

echo "✅ Go $GO_VERSION detected"

# Build the binary
echo "🔨 Building Limitless CLI..."
go mod tidy
if go build -o limitless .; then
    echo "✅ Build successful!"
else
    echo "❌ Build failed!"
    exit 1
fi

# Make executable
chmod +x limitless

echo
echo "🎉 Installation complete!"
echo
echo "📁 Binary location: $(pwd)/limitless"
echo
echo "🔧 Next steps:"
echo "1. Add to PATH (optional):"
echo "   sudo cp limitless /usr/local/bin/"
echo
echo "2. Initialize configuration:"
echo "   ./limitless config init"
echo
echo "3. Set your API key:"
echo "   ./limitless config set-key <your-limitless-api-key>"
echo
echo "4. Start syncing:"
echo "   ./limitless sync --quiet"
echo
echo "🚀 Ready to use!"
echo "   ./limitless --help"
