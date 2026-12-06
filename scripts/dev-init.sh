#!/usr/bin/env bash
set -euo pipefail

script_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

if [ -f "$script_dir/.env.example" ]; then
  root_dir="$script_dir"
else
  root_dir="$(cd "$script_dir/.." && pwd)"
fi

env_example="$root_dir/.env.example"
env_file="$root_dir/.env"
placeholder="ganti-dengan-make-dev-init"

if [ -e "$env_file" ]; then
  echo ".env sudah ada, tidak diubah."
  exit 0
fi

if [ ! -f "$env_example" ]; then
  echo "Berkas .env.example tidak ditemukan di $root_dir." >&2
  exit 1
fi

secret_key="$(openssl rand -base64 32)"
encryption_key="$(openssl rand -base64 32)"
postgres_password="$(openssl rand -hex 16)"
s3_secret_key="$(openssl rand -hex 20)"

while IFS= read -r line || [ -n "$line" ]; do
  case "$line" in
    GK_SECRET_KEY=*) line="GK_SECRET_KEY=${secret_key}" ;;
    GK_ENCRYPTION_KEY=*) line="GK_ENCRYPTION_KEY=${encryption_key}" ;;
    POSTGRES_PASSWORD=*) line="POSTGRES_PASSWORD=${postgres_password}" ;;
    GK_DATABASE_URL=*) line="${line//$placeholder/$postgres_password}" ;;
    GK_S3_SECRET_KEY=*) line="GK_S3_SECRET_KEY=${s3_secret_key}" ;;
  esac
  printf '%s\n' "$line"
done < "$env_example" > "$env_file"

if grep -q "$placeholder" "$env_file"; then
  rm -f "$env_file"
  echo "Gagal membuat .env: masih ada placeholder yang belum diganti." >&2
  exit 1
fi

echo ".env dibuat."
