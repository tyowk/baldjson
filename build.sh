#!/usr/bin/env bash
set -e
cd "$(dirname "$0")"

echo "Building baldjson..."
go build -o bin/baldjson ./cmd/baldjson/
echo "Done."
echo ""
echo "CLI usage:"
echo "  baldjson file.bald                  compile .bald to JSON"
echo "  baldjson --json file.json           convert JSON to .bald"
echo "  baldjson --validate file.bald       syntax check"
echo "  baldjson --indent 4 file.bald       custom indentation"
echo "  baldjson -o out.json file.bald      write to file"
