#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ -f "$script_dir/../.env" ]; then
  root_dir="$(cd "$script_dir/.." && pwd)"
else
  root_dir="$script_dir"
fi

env_file="$root_dir/.env"

if [ ! -f "$env_file" ]; then
  echo "Berkas .env tidak ditemukan. Jalankan 'make dev-init' dulu." >&2
  exit 1
fi

declare -A env_values=()

while IFS= read -r line || [ -n "$line" ]; do
  case "$line" in
    '' | '#'*) continue ;;
  esac
  line="${line#export }"
  key="${line%%=*}"
  value="${line#*=}"
  if [ "$key" = "$line" ]; then
    continue
  fi
  case "$value" in
    \"*\") value="${value#\"}" && value="${value%\"}" ;;
    \'*\') value="${value#\'}" && value="${value%\'}" ;;
  esac
  env_values["$key"]="$value"
done < "$env_file"

require_env() {
  local name="$1"
  if [ -z "${env_values[$name]:-}" ]; then
    echo "Nilai $name tidak ditemukan di $env_file." >&2
    exit 1
  fi
  printf '%s' "${env_values[$name]}"
}

endpoint="$(require_env GK_S3_ENDPOINT)"
region="$(require_env GK_S3_REGION)"
access_key="$(require_env GK_S3_ACCESS_KEY)"
secret_key="$(require_env GK_S3_SECRET_KEY)"
private_bucket="$(require_env GK_S3_BUCKET_PRIVATE)"
public_bucket="$(require_env GK_S3_BUCKET_PUBLIC)"
endpoint="${endpoint%/}"

sigv4_args=(--aws-sigv4 "aws:amz:${region}:s3" --user "${access_key}:${secret_key}")

create_bucket() {
  local bucket="$1" code

  if ! code="$(curl -sS -o /dev/null -w '%{http_code}' -X PUT "${sigv4_args[@]}" "${endpoint}/${bucket}")"; then
    echo "Tidak dapat menghubungi RustFS di $endpoint. Jalankan 'make dev-up' dulu." >&2
    exit 1
  fi

  case "$code" in
    200 | 409) ;;
    *)
      echo "Gagal membuat bucket $bucket (HTTP $code)." >&2
      exit 1
      ;;
  esac
}

create_bucket "$private_bucket"
create_bucket "$public_bucket"

policy_file="$(mktemp)"
trap 'rm -f "$policy_file"' EXIT

printf '%s' "{\"Version\":\"2012-10-17\",\"Statement\":[{\"Effect\":\"Allow\",\"Principal\":{\"AWS\":[\"*\"]},\"Action\":[\"s3:GetObject\"],\"Resource\":[\"arn:aws:s3:::${public_bucket}/*\"]}]}" > "$policy_file"

if ! policy_code="$(curl -sS -o /dev/null -w '%{http_code}' -X PUT \
  -H 'Content-Type: application/json' \
  --data-binary "@${policy_file}" \
  "${sigv4_args[@]}" \
  "${endpoint}/${public_bucket}?policy")"; then
  echo "Tidak dapat memasang policy baca publik untuk bucket $public_bucket." >&2
  exit 1
fi

case "$policy_code" in
  200 | 204) ;;
  *)
    echo "Gagal memasang policy baca publik untuk bucket $public_bucket (HTTP $policy_code)." >&2
    exit 1
    ;;
esac

private_code="$(curl -sS -o /dev/null -w '%{http_code}' "${endpoint}/${private_bucket}/tidak-ada")"
if [ "$private_code" = "200" ]; then
  echo "Bucket privat $private_bucket dapat dibaca tanpa kredensial (HTTP 200)." >&2
  exit 1
fi

public_code="$(curl -sS -o /dev/null -w '%{http_code}' "${endpoint}/${public_bucket}/tidak-ada")"
if [ "$public_code" != "404" ]; then
  echo "Objek yang tidak ada di bucket publik $public_bucket mengembalikan HTTP $public_code, bukan 404." >&2
  curl -sS "${endpoint}/${public_bucket}/tidak-ada" >&2 || true
  echo >&2
  exit 1
fi

echo "bucket ${private_bucket} siap"
echo "bucket ${public_bucket} siap (baca publik)"
