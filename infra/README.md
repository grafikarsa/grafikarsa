# Infrastruktur

Layanan dev berjalan lewat Docker Compose di `infra/compose/dev.yml`, dengan project name `grafikarsa-dev`.

| Layanan | Image | Alamat di host | Keterangan |
|---|---|---|---|
| PostgreSQL | `postgres:18.4-alpine` | `127.0.0.1:5439` | Database dev |
| RustFS (API S3) | `rustfs/rustfs:1.0.4` | `127.0.0.1:9020` | Penyimpanan file dev |
| RustFS (konsol) | `rustfs/rustfs:1.0.4` | `127.0.0.1:9021` | Konsol web RustFS |

Semua port hanya diikat ke `127.0.0.1`, jadi tidak bisa diakses dari mesin lain.

## Menjalankan

```sh
make dev-init   # membuat .env dari .env.example dengan nilai acak (sekali saja)
make dev-up     # menyalakan layanan dev dan menyiapkan bucket
make dev-down   # mematikan layanan dev (data tetap tersimpan)
make dev-reset  # menghapus semua data dev lalu menyalakan ulang
```

`make dev-up` membuat dua bucket secara otomatis dan idempoten:

- `gk-private` — hanya bisa diakses dengan kredensial.
- `gk-public` — dibaca publik (untuk file yang sudah tayang).

Konfigurasi bucket ada di `scripts/dev-buckets.sh`; nama bucket mengikuti `.env`
(`GK_S3_BUCKET_PRIVATE` dan `GK_S3_BUCKET_PUBLIC`).

## Image produksi

Image publik disimpan di GHCR organisasi `grafikarsa`:

| Image | Dockerfile |
|---|---|
| `ghcr.io/grafikarsa/grafikarsa-api` | `apps/api/Dockerfile` |
| `ghcr.io/grafikarsa/grafikarsa-web` | `apps/web/Dockerfile` |

Build lokal dari root repo (konteks build selalu root repo):

```sh
docker build -f apps/api/Dockerfile -t grafikarsa-api .
docker build -f apps/web/Dockerfile -t grafikarsa-web .
```

Compose untuk produksi dibuat di M0-13.
