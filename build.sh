#!/bin/bash

# Build script for ProgressTrack
# This script compiles the binary with the database path embedded

DB_PATH="${PROGRESSTRACKING_DB:-/Users/abravon/Documents/osconfig/bd}"
OUTPUT="${1:-ptrack}"

echo "🔨 Building ProgressTrack..."
echo "📂 Database path: $DB_PATH"
echo "📦 Output binary: $OUTPUT"
echo ""

go build -ldflags "-X 'github.com/abravon/progresstrack/internal/storage.DefaultDBPath=$DB_PATH'" -o "$OUTPUT" ./cmd/ptrack

if [ $? -eq 0 ]; then
    echo ""
    echo "✅ Build successful!"
    echo "🚀 You can now use: ./$OUTPUT"
    echo ""
    echo "To install globally, run:"
    echo "  sudo mv $OUTPUT /usr/local/bin/"
else
    echo ""
    echo "❌ Build failed!"
    exit 1
fi
