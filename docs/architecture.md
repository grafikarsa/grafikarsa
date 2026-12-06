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

1. Browser mengunggah lewat API (streaming) atau presigned POST dengan policy yang mengunci ukuran dan jenis.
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
- CI di setiap PR: lint, typecheck, test (PostgreSQL sungguhan), cek kode generate tidak basi, build image.
- Deploy hanya lewat tag atau dijalankan manual, tidak otomatis dari push.
