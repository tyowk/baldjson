#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")"

test -z "$(gofmt -s -l .)" || { gofmt -s -l .; exit 1; }
go vet ./...
go vet .exs/usage.go
go test -race -count=1 ./...
go build -o bin/baldjson ./cmd/baldjson/

echo "built bin/baldjson"
