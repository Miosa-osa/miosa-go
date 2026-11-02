#!/usr/bin/env bash
# Generate api/types.gen.go (Go types for every schema and request body in the API contract,
# sdks/contract/openapi.json) with a pinned oapi-codegen. It reads OpenAPI 3.0, so the 3.1
# contract is rewritten first (sdks/contract/to30.py). Never edit the output.
#   scripts/generate-api.sh          write the file
#   scripts/generate-api.sh --check  fail when the committed file is stale
set -euo pipefail
cd "$(dirname "$0")/.."
out=api/types.gen.go
target="$out"
[[ "${1:-}" == "--check" ]] && target="$(mktemp --suffix=.go)"
spec30="$(mktemp --suffix=.json)"
trap 'rm -f "$spec30"' EXIT
python3 ../contract/to30.py ../contract/openapi.json "$spec30"
go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.4.1 \
  -generate types -package api -o "$target" "$spec30"
if [[ "${1:-}" == "--check" ]]; then
  diff -q "$out" "$target" >/dev/null || { echo "$out is stale: run scripts/generate-api.sh" >&2; rm -f "$target"; exit 1; }
  rm -f "$target"
  echo "$out is current"
fi
