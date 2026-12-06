# API Grafikarsa

API HTTP Grafikarsa, ditulis dengan Go 1.26 dan router `chi`.

## Menjalankan

Dari root repositori:

```sh
make api-run
```

Server berjalan di `http://localhost:8091`. Cek kesehatan dengan:

```sh
curl -i http://localhost:8091/api/v1/health
```

Konfigurasi dibaca dari environment. Untuk pengembangan, salin `.env.example` menjadi `.env` di root
repositori (atau jalankan `make dev-init`). Tiga variabel yang sudah dipakai saat ini:

| Variabel | Default | Keterangan |
|---|---|---|
| `GK_ENV` | `development` | `development`, `test`, atau `production` |
| `GK_HTTP_ADDR` | `:8091` | Alamat listen API |
| `GK_PUBLIC_URL` | `http://localhost:3020` | URL publik web |

## Struktur

```
apps/api/
  cmd/api/                    entrypoint server
  internal/apperr/            error domain (dipetakan ke problem+json)
  internal/http/              router, middleware, dan penulisan problem+json
  internal/platform/config/   pembacaan konfigurasi environment
  internal/platform/logger/   logger slog
```

## Kontrak API

Kontrak sumber ada di `packages/contracts/openapi.yaml`. Ubah kontrak itu lebih dulu, lalu jalankan
`make generate` dari root repositori untuk membuat klien dan kode server di `internal/http/apigen/`.
Handler ditulis di `internal/http/api/`. Jangan mengedit `apigen.gen.go`; file itu hasil generate.

## Status milestone

- **M0-03** (selesai): kerangka API, config, logger, router, problem+json, request id, recover, dan `/health`.
- **M0-04**: kontrak OpenAPI dipasang dan handler `/health` memakai kode hasil generate.
- **M0-05**: database, migrasi goose, dan sqlc ditambahkan.

## Pemeriksaan

```sh
cd apps/api
gofmt -l .
go vet ./...
go test -race ./...
go build ./...
```
