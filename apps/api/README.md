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
repositori (atau jalankan `make dev-init`). Empat variabel yang sudah dipakai saat ini:

| Variabel | Default | Keterangan |
|---|---|---|
| `GK_ENV` | `development` | `development`, `test`, atau `production` |
| `GK_HTTP_ADDR` | `:8091` | Alamat listen API |
| `GK_PUBLIC_URL` | `http://localhost:3020` | URL publik web |
| `GK_DATABASE_URL` | — (wajib) | URL koneksi PostgreSQL |

## Database

Database dev berjalan di PostgreSQL 18 lewat Docker Compose (lihat `infra/README.md`).

```sh
make dev-up      # nyalakan Postgres dev
make migrate-up  # terapkan migrasi goose, lalu migrasi River
make migrate-down
make migrate-status
make migrate-new name=tambah_kolom_judul
make sqlc        # generate kode sqlc dari db/queries
```

- Migrasi goose ada di `apps/api/db/migrations/`, satu file per domain, dan di-embed ke CLI `cmd/migrate`.
- Jangan mengubah migrasi yang sudah ada di `next`; buat migrasi baru lewat `make migrate-new`.
- Setiap migrasi punya `-- +goose Up` dan `-- +goose Down` yang benar-benar membatalkan `Up`.
- `docs/schema.sql` harus tetap sama dengan skema hasil migrasi (lihat `docs/database.md` §1).

## Data awal

Setelah migrasi, isi data awal (8 jurusan, pengaturan bawaan, alasan penolakan, dan metrik rubrik) dengan:

```sh
make seed
```

Perintah itu idempoten dan aman dijalankan berulang; nilai pengaturan yang sudah diubah admin tidak ditimpa.
File seed ada di `apps/api/db/seeds/`.

Akun admin pertama dibuat terpisah karena password sementaranya hanya ditampilkan sekali:

```sh
make admin-create NAME="Nama Admin" USERNAME=admin.sekolah
```

Jenis akun bawaan `tendik`; pakai `--account-type guru` lewat `go run ./cmd/admin create` bila perlu.
Password sementara wajib diganti saat masuk pertama.

## Test

```sh
cd apps/api
go test ./...
```

Test integrasi berjalan terhadap PostgreSQL dan RustFS sungguhan lewat testcontainers, jadi **Docker harus
berjalan**. Image `postgres:18.4-alpine` dan `rustfs/rustfs:1.0.4` diunduh sekali, lalu dipakai ulang.

- Setiap test mendapat database baru hasil salinan template yang sudah dimigrasi, sehingga test tidak saling
  mengotori data.
- `GK_TEST_DATABASE_URL` opsional. Bila diset, helper memakai server PostgreSQL itu tanpa container dan tetap
  membuat database baru per test.
- Bila Docker tidak tersedia, test integrasi dilewati saat dijalankan lokal. Di CI (`CI=true`) test integrasi
  **wajib** berjalan: tanpa Docker test gagal, bukan dilewati.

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

## Lint

Repo memakai [golangci-lint](https://golangci-lint.run/) v2.15.0 dengan konfigurasi
`apps/api/.golangci.yml`. Pasang versi yang sama:

```sh
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
```

`make lint` di root menjalankan golangci-lint, ESLint web, dan pemeriksaan kontrak.
`make check` menjalankan seluruh pemeriksaan yang dipakai CI (generate, lint,
typecheck, dan test).

## Pemeriksaan

```sh
cd apps/api
gofmt -l .
go vet ./...
go test -race ./...
go build ./...
```
