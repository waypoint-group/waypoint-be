#!/bin/sh
# Pin the generator here so go generate and the drift check use the same version.
set -eu
api_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
output="$api_dir/../internal/api/types.gen.go"

case "${1:-}" in
  "") ;;
  --check)
    output=$(mktemp)
    trap 'rm -f "$output"' EXIT HUP INT TERM
    ;;
  *) echo "usage: $0 [--check]" >&2; exit 2 ;;
esac

go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0 \
  --config "$api_dir/oapi-codegen.yaml" -o "$output" "$api_dir/openapi.yaml"

if [ "${1:-}" = --check ]; then
  diff -u "$api_dir/../internal/api/types.gen.go" "$output"
fi
