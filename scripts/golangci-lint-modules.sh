#!/usr/bin/env bash
set -euo pipefail

export PATH="$(go env GOPATH)/bin:$PATH"
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

for mod in $(go list -f '{{.Dir}}' -m); do
  rel="${mod#"$ROOT/"}"
  echo "==> golangci-lint $rel"
  (cd "$mod" && golangci-lint run --timeout=5m --config="$ROOT/.golangci.yml")
done
