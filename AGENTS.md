# AGENTS.md — aturan kerja di branch `next`

Berlaku untuk semua agent dan kontributor. Spesifikasi ada di `docs/` (mulai dari `docs/README.md`).
Bila instruksi tugas bertentangan dengan dokumen ini, ikuti instruksi tugas lalu sebutkan perbedaannya di laporan.

## Alur

- Branch integrasi rebuild: `next`. Buat branch `feat/…`, `fix/…`, `docs/…`, `chore/…` dari `next`, buka PR ke `next`.
- `main` adalah v1 yang berjalan di produksi. Jangan push atau buka PR rebuild ke `main`.
- Micro commit, satu langkah logis per commit: `type(scope): deskripsi bahasa Indonesia`.
- Kerjakan hanya yang diminta. Jangan menambah fitur atau dependensi yang tidak disebut.
- Jangan pernah commit `.env`, secret, `node_modules`, `.next`, atau binary.

## Bahasa

Kode, nama identifier, dan komentar kode dalam bahasa Inggris. Teks yang dilihat pengguna (UI, pesan error API) dalam bahasa Indonesia.

## API

1. Kontrak dulu di `packages/contracts/openapi.yaml`, lalu generate kode server dan klien.
2. SQL hanya lewat sqlc; filter cakupan jurusan di SQL.
3. Logika di `internal/domain/…`, handler tipis.
4. Banyak perubahan data dalam satu aksi = satu transaksi; job dimasukkan di transaksi yang sama.
5. Tidak berwenang melihat = 404.
6. Setiap aturan akses punya test yang memanggil API langsung tanpa izin.

## Web

- Data dari API hanya lewat klien hasil generate.
- Komponen dari shadcn/ui (boleh dimodifikasi), memakai token di `docs/design-system.md`. Font Inter, ikon lucide, tanpa emoji.
- Hitam-putih; warna hanya untuk makna.
- Aksi singkat dan daftar kecil = modal (bottom sheet di HP). Halaman penuh hanya untuk tempat pengguna lama bekerja.
- Konten pengguna tidak pernah dirender sebagai HTML mentah.

## Keamanan (tidak bisa ditawar)

- Password Argon2id; token sesi hanya disimpan hash-nya; cookie `HttpOnly`, `Secure`, `SameSite=Lax`; CSRF untuk request yang mengubah data.
- Unggahan divalidasi isinya dan diproses ulang; file pengguna tidak disajikan sebagai HTML.
- NIS/NIP, password, dan token tidak dikirim ke klien kecuali kepada pemiliknya dan memang perlu. Jangan dicatat di log.
