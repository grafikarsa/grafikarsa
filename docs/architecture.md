# Arsitektur dan tech stack

> Bagian dari [prd.md](prd.md). Versi pustaka dikunci saat implementasi (cek versi stabil terbaru waktu itu).

## 1. Stack

| Lapisan | Pilihan | Catatan |
|---|---|---|
| API | **Go**, router `chi`, OpenAPI → `oapi-codegen` (strict server) | Satu aplikasi dibagi per modul domain |
| Akses DB | `sqlc` + `pgx` | SQL ditulis eksplisit dan di-review; tidak ada ORM |
| Migrasi | `goose` | Setiap perubahan skema lewat migrasi, bisa di-rollback |
| Job latar | **River** (antrian di PostgreSQL) | Pemrosesan media, notifikasi, email, kenaikan kelas, pembersihan |
| Database | **PostgreSQL 18** | Juga dipakai untuk sesi, batas percobaan, dan antrian job. Tidak ada Valkey/Redis di awal |
| Penyimpanan file | **RustFS** (S3) | Dua bucket: privat (draf, belum tayang) dan publik (sudah tayang) |
| Pemrosesan gambar | Worker Go + libvips | Re-encode ke WebP/AVIF, hapus EXIF, beberapa ukuran, blurhash |
| Web | **Next.js** (App Router, render di server), TypeScript | Klien API di-generate dari OpenAPI (`orval`), TanStack Query |
| UI | shadcn/ui + Tailwind, Inter, lucide | Lihat [design-system.md](design-system.md) |
| Editor | Block editor sendiri + `dnd-kit`; teks memakai TipTap terbatas | Isi teks disimpan sebagai JSON terstruktur, bukan HTML |
| Proxy | **Caddy** di dalam Docker Compose | Di server sekarang berada di belakang Nginx host yang memegang TLS |
| Deploy | Docker Compose di VPS Ubuntu sekolah | Image dikunci versinya |

## 2. Satu domain

Semua di `grafikarsa.com`:

| Path | Tujuan |
|---|---|
| `/api/*` | API Go |
| `/media/*` | File publik dari bucket publik RustFS (hanya baca, lewat Caddy) |
| `/*` | Web Next.js |

- Bucket privat tidak pernah terbuka ke internet. File karya yang belum tayang disajikan lewat API dengan pengecekan akses.
- Saat karya disetujui, file turunannya disalin ke bucket publik. Saat diturunkan atau dihapus, file publik dicabut.
- `/media/*` dikirim dengan `X-Content-Type-Options: nosniff`, CSP `sandbox`, dan `Content-Disposition: attachment`
  untuk selain gambar. File pengguna tidak pernah tampil sebagai HTML di domain utama.
- Nginx host wajib punya `client_max_body_size` yang cocok dengan batas unggahan (pelajaran insiden 6 Des 2026).

### 2.1 Jaringan internal

**Hanya Caddy yang membuka port.** Di server sekarang port Caddy diikat ke `127.0.0.1` saja, karena TLS dipegang Nginx host.
(Catatan v1: port 8081 milik Caddy v1 terbuka di `0.0.0.0` dan bisa diakses langsung lewat HTTP tanpa TLS; rebuild tidak boleh mengulanginya.)

```
internet ──443──> Nginx host ──127.0.0.1:8081──> caddy ─┬─> web:3000      (/*)
                                                         ├─> api:8080      (/api/*)
                                                         └─> rustfs:9000   (/media/*, hanya GET/HEAD bucket publik)

web ──> api:8080            render di server memanggil API lewat jaringan internal
api, worker ──> postgres:5432, rustfs:9000
```

| Jaringan Docker | Anggota | Alasan |
|---|---|---|
| `edge` | caddy, web, api | Jalur request dari luar |
| `media` | caddy, rustfs | Caddy hanya perlu membaca bucket publik |
| `data` (internal: tanpa akses keluar) | api, worker, postgres, rustfs | Web tidak bisa menyentuh database atau storage |

- Postgres, RustFS (API S3 dan konsolnya), worker, dan API tidak punya port yang dipublikasikan ke host.
- Caddy hanya meneruskan `GET`/`HEAD` ke `/<bucket-publik>/…` di RustFS; path lain dan metode lain ditolak.
- Endpoint internal API (health detail, metrik) diblok di Caddy untuk request dari luar.
- Akses admin ke Postgres atau konsol RustFS hanya lewat SSH tunnel.

## 3. Server

Target awal adalah server produksi sekarang: Ubuntu 22.04, 4 core, RAM 4 GB, disk 50 GB (terpakai 83%), dipakai
bersama aplikasi lain (`sipodi`). Konsekuensinya:

- Layanan seminimal mungkin: caddy, web, api, worker, postgres, rustfs.
- Batas memori per container dan tuning PostgreSQL untuk RAM kecil.
- Media v1 ±5,4 GB ikut pindah; varian gambar menambah ukuran. Rencana disk (atau disk tambahan) wajib diputuskan sebelum migrasi.
- Backup tidak boleh hanya di disk yang sama.

## 4. Autentikasi dan sesi

- Password **Argon2id**. Hash bcrypt dari v1 tetap diterima; saat pengguna berhasil masuk, password di-hash ulang dengan Argon2id.
- Sesi opaque di cookie `HttpOnly`, `Secure`, `SameSite=Lax`. Yang disimpan di DB hanya hash token.
- CSRF double-submit untuk semua request yang mengubah data.
- Recovery code: 8 kode acak, disimpan sebagai HMAC.
- Batas percobaan masuk per akun dan per IP asli. IP asli diambil dari header proxy tepercaya saja.
- Ganti password, reset oleh admin, dan nonaktifkan akun mencabut semua sesi.

## 5. Otorisasi dan conditional rendering

- Model: jenis akun + status + daftar wewenang dengan cakupan (semua / jurusan tertentu).
- Semua aturan dicek di API. Filter cakupan jurusan dilakukan di SQL, bukan di kode aplikasi.
- Respons API menyertakan flag untuk penonton (`viewer.canEdit`, `viewer.canReview`, dll.). Web hanya membaca flag ini.
- Tidak berwenang melihat = **404**.
- Web: sesi dibaca di server component; layout menjaga halaman (`requireViewer`, `requirePermission`); halaman publik
  di-cache, bagian khusus penonton dimuat di klien. Detail di [routes.md](routes.md) §1.2.

## 6. Konten karya

- Block disimpan sebagai JSON dengan skema per jenis, divalidasi di API (dan di web dengan skema yang sama).
- Teks: subset TipTap (paragraf, judul, tebal, miring, tautan, daftar, kutipan, kode). Tautan dicek protokolnya.
- Embed hanya dari daftar layanan yang diizinkan (YouTube, Figma, Canva, Google Slides/Docs, dll.), dirender dari URL, bukan HTML.
- Setiap versi yang tayang adalah snapshot yang tidak bisa diubah; revisi adalah versi baru.

## 7. Unggahan

1. Browser mengunggah ke API (`POST /api/v1/media`, streaming). Tidak ada presigned URL; endpoint S3 RustFS tidak pernah
   bisa dijangkau dari luar.
2. API memeriksa isi file (magic bytes), bukan hanya ekstensi atau header.
3. File masuk bucket privat; worker memproses (gambar di-re-encode, PDF dibuat thumbnail).
4. Kuota harian per pengguna.
5. File yatim (tidak dipakai karya mana pun) dibersihkan berkala.

## 8. Email

- Konfigurasi SMTP disimpan di DB oleh admin; password SMTP dienkripsi dengan kunci dari environment dan tidak pernah dikirim balik ke browser.
- Email dikirim lewat job River dengan retry. Bila SMTP nonaktif, job email dilewati tanpa error.

## 9. Observability dan operasi

- Log JSON terstruktur (`slog`), tanpa password, token, atau cookie.
- `/healthz` dan `/readyz`; metrik dasar (latensi, error, panjang antrian job, umur antrian moderasi).
- Backup harian: `pg_dump` + salinan bucket ke lokasi di luar server (restic), retensi dan uji pemulihan terjadwal.

## 10. Repositori dan alur kerja

```
apps/api/            Go: cmd/{api,worker,migrate,admin}, internal/{domain,http,platform,store}, db/{migrations,queries,seeds}
apps/web/            Next.js
packages/contracts/  openapi.yaml (sumber kebenaran API), skema block
infra/               compose dev/prod, Caddyfile
tools/migrate-v1/    alat migrasi data v1
docs/                dokumen ini
```

- Branch integrasi: **`next`**. Pekerjaan lewat branch `feat/…`/`fix/…` dan PR kecil ke `next`, micro commit.
- `main` tetap v1 sampai go-live. Saat go-live: tag `v1-final` di `main`, lalu `next` di-merge ke `main` lewat PR.
- CI/CD dan registry: lihat §11.
## 11. CI/CD dan registry

### 11.1 Registry: GHCR milik organisasi

Image disimpan di GitHub Container Registry atas nama organisasi `grafikarsa`, bukan akun pribadi:

| Image | Isi |
|---|---|
| `ghcr.io/grafikarsa/grafikarsa-api` | API Go |
| `ghcr.io/grafikarsa/grafikarsa-worker` | Worker Go + libvips |
| `ghcr.io/grafikarsa/grafikarsa-web` | Web Next.js |

Image `grafikarsa-worker` baru dibangun dan dipublikasikan di M2-02; sampai saat itu workflow image hanya membangun API dan web.

- Didorong dari GitHub Actions memakai `GITHUB_TOKEN` (izin `packages: write`), tanpa token pribadi. Setiap image diberi label
  `org.opencontainers.image.source` agar tertaut ke repo `grafikarsa/grafikarsa`.
- **Visibilitas publik.** Repo memang publik, organisasi memakai paket gratis (paket privat hanya dapat kuota kecil), dan server
  bisa menarik image tanpa login. Konsekuensinya: image tidak boleh berisi secret apa pun. Semua konfigurasi rahasia masuk lewat
  environment saat container berjalan.
- Setelah push pertama, visibilitas tiap paket diubah sekali ke **Public** oleh owner organisasi di halaman paket.
- Tag image: `sha-<7 karakter>` untuk setiap build, `next` untuk build terbaru dari branch `next`, dan `vX.Y.Z` untuk rilis.
  Tag `latest` tidak dipakai untuk deploy; server selalu menarik tag versi yang pasti.
- Versi image tanpa tag dibersihkan otomatis secara berkala (menyisakan beberapa versi terakhir).

### 11.2 Workflow

| Workflow | Pemicu | Isi |
|---|---|---|
| `ci.yml` | PR ke `next`, push ke `next` | Lint (golangci-lint, ESLint), typecheck, test Go dengan PostgreSQL sungguhan, test web, cek kode generate (OpenAPI, sqlc, klien web) tidak basi, build ketiga image tanpa push |
| `images.yml` | Push ke `next`, tag `v*` | Build dan push ketiga image ke GHCR, SBOM + attestation provenance, scan kerentanan (gagal bila ada temuan kritis) |
| `deploy-production.yml` | **Hanya manual** (`workflow_dispatch`) dengan input tag versi | Deploy ke server. **Dikunci sampai go-live** (lihat 11.3) |
| `cleanup-images.yml` | Terjadwal mingguan | Hapus versi image tanpa tag |

Aturan umum workflow:

- Action pihak ketiga dikunci ke commit SHA, bukan tag.
- `permissions` minimal per job (default `contents: read`).
- Dependabot memperbarui dependensi Go, npm, Docker, dan GitHub Actions dengan `target-branch: next`.
- `main` (v1) tidak ikut menjalankan workflow ini sampai go-live.

### 11.3 Pengaman deploy

Deploy dari rebuild **tidak boleh menyentuh server produksi sebelum go-live**. Tiga lapis pengaman:

1. `deploy-production.yml` hanya bisa dijalankan manual, tidak pernah dari push atau tag.
2. Job deploy hanya jalan bila variabel repo `DEPLOY_ENABLED` bernilai `true`. Variabel ini tidak dibuat sampai go-live.
3. Job memakai GitHub Environment `production` yang wajib disetujui owner, dan secret SSH-nya hanya disimpan di environment itu.
   Secret ini baru diisi saat go-live.

Workflow `deploy.yml` milik v1 di `main` sudah dinonaktifkan dan tidak dipakai lagi. Nama file deploy rebuild sengaja dibedakan
(`deploy-production.yml`) supaya tidak tercampur dengan status workflow lama. Panduan teknis stack produksi (struktur, jaringan,
uji lokal, dan prosedur deploy) ada di [../infra/production.md](../infra/production.md).
