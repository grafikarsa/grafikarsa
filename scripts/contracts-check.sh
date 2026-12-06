#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$repo_root"

redocly_version="1.34.5"
ajv_version="5.0.0"
blocks_dir="packages/contracts/blocks"
examples_dir="$blocks_dir/examples"
body_schema="$blocks_dir/body.schema.json"
template_schema="$blocks_dir/template-slots.schema.json"
types_glob="$blocks_dir/types/*.json"

echo "==> Lint OpenAPI (redocly $redocly_version)"
npx --yes "@redocly/cli@$redocly_version" lint \
  --config packages/contracts/redocly.yaml \
  packages/contracts/openapi.yaml

# Contoh body memakai body.schema.json; contoh template memakai
# template-slots.schema.json yang juga merujuk body dan types.
schema_for() {
  case "$(basename "$1")" in
    template-slots.*) echo "$template_schema" ;;
    *) echo "$body_schema" ;;
  esac
}

validate_example() {
  local schema="$1"
  local example="$2"

  local refs=(-r "$types_glob")
  if [ "$schema" = "$template_schema" ]; then
    refs+=(-r "$body_schema")
  fi

  npx --yes "ajv-cli@$ajv_version" validate \
    --spec=draft2020 \
    --strict=false \
    -s "$schema" \
    "${refs[@]}" \
    -d "$example"
}

echo "==> Validasi contoh schema block"
status=0

for example in "$examples_dir"/*.valid.json; do
  schema="$(schema_for "$example")"
  echo "-- harus valid: $example"
  if ! validate_example "$schema" "$example"; then
    echo "GAGAL: $example seharusnya valid terhadap $schema." >&2
    status=1
  fi
done

for example in "$examples_dir"/*.invalid-*.json; do
  schema="$(schema_for "$example")"
  echo "-- harus invalid: $example"
  if validate_example "$schema" "$example" >/dev/null 2>&1; then
    echo "GAGAL: $example ternyata valid terhadap $schema; contoh invalid harus ditolak." >&2
    validate_example "$schema" "$example" || true
    status=1
  fi
done

if [ "$status" -ne 0 ]; then
  echo "Pemeriksaan kontrak gagal." >&2
  exit 1
fi

echo "Kontrak OK: OpenAPI dan seluruh contoh schema block sesuai harapan."
