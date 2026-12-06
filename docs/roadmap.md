# Roadmap rebuild

> Bagian dari [prd.md](prd.md). Setiap baris = satu PR kecil ke `next` (boleh bertumpuk/stacked). ID dipakai di judul branch
> dan PR, misalnya `feat/m1-03-login`. Urutan dalam satu milestone mengikuti kolom "Butuh".

## 1. Definisi selesai (setiap PR)

- [ ] Kontrak OpenAPI diperbarui dulu bila PR menyentuh API; kode server dan klien di-generate; CI cek kode generate hijau.
- [ ] Perubahan skema lewat migrasi `goose` yang bisa di-rollback; query lewat sqlc.
- [ ] Test domain + test integrasi dengan PostgreSQL sungguhan untuk alur utama.
- [ ] Setiap aturan akses punya test yang memanggil API langsung tanpa izin (hasil 404/401/403 sesuai `docs/api.md`).
- [ ] UI memakai token design system, terang dan gelap, lebar 360 px ke atas, bisa dipakai dengan keyboard.
- [ ] Teks UI dan pesan error bahasa Indonesia.
- [ ] Aksi pengelola tercatat di `audit_logs`.
- [ ] Dokumen di `docs/` diperbarui bila perilaku berubah.

## 2. Milestone

### M0 · Fondasi

| ID | PR | Butuh |
|---|---|---|
| M0-01 | Struktur monorepo (pnpm workspace + Go module), `.editorconfig`, `Makefile`, `.env.example` | — |
| M0-02 | Docker Compose dev: PostgreSQL 18, RustFS (+ pembuatan bucket privat/publik) | M0-01 |
| M0-03 | Kerangka API Go: config, `slog`, router `chi`, problem+json, request id, recover, `/health` | M0-01 |
| M0-04 | Pipeline kontrak: `oapi-codegen` dari `openapi.yaml`, handler strict untuk `/health` | M0-03 |
| M0-05 | Migrasi `goose` dari `docs/schema.sql` (per domain) + sqlc + `Store.WithTx` + River migrate | M0-03 |
| M0-06 | Seed: jurusan, pengaturan, alasan penolakan; CLI `admin create` | M0-05 |
| M0-07 | Helper test integrasi (testcontainers Postgres + RustFS) | M0-05 |
| M0-08 | Kerangka web Next.js: Inter, token hitam-putih terang/gelap, shadcn, klien API hasil `orval` | M0-04 |
| M0-09 | Komponen dasar design system (Button, Badge, Tabs, Avatar, Input, ResponsiveDialog, Menu, Toast, EmptyState, Skeleton) | M0-08 |
| M0-10 | Layout tiga kolom + navigasi kiri, navigasi HP, halaman 404/error | M0-09 |
| M0-11 | CI `ci.yml` (lint, typecheck, test, cek generate, cek kontrak) | M0-04, M0-08 |
| M0-12 | Dockerfile api/worker/web + `images.yml` ke GHCR (SBOM, provenance, scan) + `cleanup-images.yml` | M0-11 |
| M0-13 | Compose produksi + Caddyfile + jaringan `edge`/`media`/`data`; `deploy-production.yml` terkunci | M0-12 |
| M0-14 | Dependabot ke `next` | M0-11 |

### M1 · Akun, akademik, admin pengguna

| ID | PR | Butuh |
|---|---|---|
| M1-01 | Password (Argon2id + verifikasi bcrypt lama + rehash), token sesi, recovery code HMAC | M0-05 |
| M1-02 | Middleware sesi, CSRF, batas percobaan (IP asli dari proxy tepercaya), wajib aktivasi | M1-01 |
| M1-03 | `POST /auth/login`, `logout`, `GET /auth/session` | M1-02 |
| M1-04 | Aktivasi, ganti password, recovery code, kelola sesi | M1-03 |
| M1-05 | Otorisasi: wewenang + cakupan jurusan, flag `capabilities`, helper 404 | M1-03 |
| M1-06 | Web: `/masuk`, `/aktivasi`, `/lupa-sandi`, `/ganti-sandi`, penjaga layout | M1-04, M0-10 |
| M1-07 | API akademik: jurusan, tahun ajaran, kelas, guru pengampu | M1-05 |
| M1-08 | API admin pengguna: daftar, detail, buat, ubah, reset password, nonaktifkan | M1-05 |
| M1-09 | API wewenang: beri/cabut Moderator Konten, Koordinator, Admin | M1-05 |
| M1-10 | Impor CSV/Excel: unggah, pratinjau, laporan kesalahan, commit | M1-08, M1-07 |
| M1-11 | Log audit + `GET /admin/audit` | M1-05 |
| M1-12 | Web admin: pengguna (modal), akademik, wewenang, impor, audit | M1-08…M1-11 |

### M2 · Media

| ID | PR | Butuh |
|---|---|---|
| M2-01 | `POST /media` streaming: cek isi file, batas ukuran, kuota harian, simpan ke bucket privat | M1-05 |
| M2-02 | Worker: re-encode gambar (libvips), hapus EXIF, varian, blurhash; thumbnail PDF | M2-01 |
| M2-03 | Penyajian file privat lewat API; publikasi/pencabutan ke bucket publik; header aman di `/media` | M2-02 |
| M2-04 | Komponen gambar web (srcset, placeholder, tanpa lompatan tata letak) + pengunggah | M2-03, M0-09 |
| M2-05 | Pembersihan file yatim | M2-03 |

### M3 · Profil dan pengaturan

| ID | PR | Butuh |
|---|---|---|
| M3-01 | API profil publik `/users/{username}` + aturan profil tersembunyi + redirect username lama | M1-05 |
| M3-02 | API `/me/profile`, `/me/account` (batas 2× ganti username / 30 hari), link sosial, preferensi | M3-01, M2-03 |
| M3-03 | Follow + daftar pengikut/mengikuti | M3-01 |
| M3-04 | Web: `/@username` (tab Karya, Tentang), modal pengikut, `/pengaturan/*` | M3-02, M3-03 |

### M4 · Karya, proyek, template

| ID | PR | Butuh |
|---|---|---|
| M4-01 | Validasi isi karya dengan skema block (Go + web) | M0-05 |
| M4-02 | Domain karya: buat, simpan versi terbuka (`lockVersion`), kirim, tarik, arsip, hapus lunak | M4-01, M2-03 |
| M4-03 | Revisi karya tayang: buat, simpan, kirim, buang | M4-02 |
| M4-04 | API template + versi | M1-05 |
| M4-05 | API proyek: sasaran, reviewer, tenggat; daftar pengumpulan per siswa; pengingat | M4-04, M1-07 |
| M4-06 | Web editor block (dnd-kit, TipTap terbatas, simpan otomatis, panel kelengkapan template) | M4-02, M2-04 |
| M4-07 | Web Studio, modal karya baru, kumpulkan ke proyek | M4-05, M4-06 |
| M4-08 | Web kelola proyek dan editor template | M4-05 |
| M4-09 | Renderer publik karya + halaman `/@username/karya/{slug}` + redirect slug lama + 404 belum tayang | M4-02 |

### M5 · Moderasi

| ID | PR | Butuh |
|---|---|---|
| M5-01 | Kasus review saat kirim: routing proyek/bebas, jurusan dan kelas pemilik | M4-02 |
| M5-02 | Antrian FIFO per penonton (guru, Moderator Konten, koordinator + cadangan, admin), umur dan batas | M5-01 |
| M5-03 | Tanda "sedang dibuka" (30 menit) dan keputusan (pertama yang berlaku), catatan per block | M5-02 |
| M5-04 | Efek keputusan dalam satu transaksi: versi tayang, salinan daftar, tag, publikasi media, notifikasi | M5-03, M2-03 |
| M5-05 | Takedown dan laporan | M5-04 |
| M5-06 | Web antrian, ruang review (mode perubahan untuk revisi), laporan | M5-03 |

### M6 · Sosial, penemuan, notifikasi, grup

| ID | PR | Butuh |
|---|---|---|
| M6-01 | Apresiasi, simpan, tayangan, `work_stats` | M4-09 |
| M6-02 | Komentar + balasan + hapus/sembunyikan | M4-09 |
| M6-03 | Notifikasi in-app + jumlah belum dibaca | M6-01, M6-02, M5-04 |
| M6-04 | Beranda (Terbaru/Mengikuti/Jurusanku) dan katalog dengan filter + urutan populer | M6-01 |
| M6-05 | Pencarian (karya, orang, proyek) + ⌘K | M6-04 |
| M6-06 | Grup jurusan dan kelas + ubah tampilan grup | M6-04 |
| M6-07 | Masukan (kirim + kelola admin) | M2-03 |
| M6-08 | Web semua halaman di atas | M6-01…M6-07 |

### M7 · Email, kenaikan kelas, admin lengkap

| ID | PR | Butuh |
|---|---|---|
| M7-01 | Konfigurasi SMTP (terenkripsi) + kirim uji + job email | M1-05 |
| M7-02 | Verifikasi email, lupa password lewat email, notifikasi email + preferensi | M7-01, M6-03 |
| M7-03 | Kenaikan kelas: rencana otomatis, ubah manual, jadwal, jalankan, batalkan 14 hari | M1-07 |
| M7-04 | Pengaturan admin (batas antrian, batas unggahan), konten admin, pemulihan karya terhapus | M5-02 |

### M8 · Migrasi v1, pengerasan, go-live

| ID | PR | Butuh |
|---|---|---|
| M8-01 | `tools/migrate-v1 inspect` (laporan data bermasalah dari dump v1) | M0-05 · **mulai sedini mungkin** |
| M8-02 | Migrasi pengguna, akademik, wewenang, cek password default | M8-01, M1-01 |
| M8-03 | Migrasi karya, block, series → proyek/template, kasus review terbuka | M8-02, M4-02 |
| M8-04 | Migrasi sosial, notifikasi, masukan, preferensi | M8-03 |
| M8-05 | Salin dan proses ulang media dari MinIO | M8-03, M2-02 |
| M8-06 | Redirect v1 + `verify` + laporan akhir | M8-05 |
| M8-07 | SEO: metadata, OG image, sitemap, robots | M6-08 |
| M8-08 | Keamanan: CSP, review otorisasi, uji bypass; performa: uji beban saat tenggat | M6-08 |
| M8-09 | Backup harian ke luar server + uji pemulihan; runbook deploy, rollback, insiden | M0-13 |
| M8-10 | Latihan migrasi penuh dengan salinan data produksi | M8-06 |
| M8-11 | Go-live: tag `v1-final`, merge `next` → `main`, aktifkan deploy, migrasi hari H | semua |

## 3. Paralel

Setelah M0 dan M1-05 selesai, jalur ini bisa dikerjakan bersamaan: **M2**, **M3**, **M4-01/M4-04**, dan **M8-01**.
M5 menunggu M4-02; M6 menunggu M4-09.

## 4. Status

| Milestone | Status | PR |
|---|---|---|
| M0 · Fondasi | Selesai (7 Des 2026) | #102–#115 |
| M1 · Akun, akademik, admin pengguna | Berikutnya | — |
