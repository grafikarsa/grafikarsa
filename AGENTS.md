# AGENTS.md

Aturan wajib untuk semua AI agent (Claude Code, OpenCode, Codex, dll.) dan manusia yang bekerja di repo ini.
Baca sampai habis sebelum mengubah apa pun. Detail prosedur ada di skill (`.agents/skills/`), bukan di sini.

## 1. Kondisi repo

| Branch | Isi | Boleh disentuh? |
|---|---|---|
| `next` | **Rebuild Grafikarsa** (semua pekerjaan baru) | Ya, lewat PR |
| `main` | v1 yang **sedang berjalan di produksi** (grafikarsa.com) | **Tidak.** Jangan push, jangan buka PR, jangan rebase |
| tag `archive/*` | Percobaan lama (v2, revamp) | Hanya dibaca bila diminta |

- Server produksi hanya menjalankan v1. **Jangan pernah** menyambung ke server, menjalankan deploy, mengisi secret deploy,
  atau mengubah variabel `DEPLOY_ENABLED`, kecuali pemilik proyek memintanya secara eksplisit di tugas.
- Kode yang ada di `apps/` dan `packages/` adalah milik rebuild. Tidak ada kode v1 di branch `next`.

## 2. Peta dokumen

Dokumen di `docs/` adalah sumber kebenaran. Bila kode dan dokumen berbeda, **dokumen yang benar** sampai ada keputusan baru.

| Mau mengerjakan… | Baca dulu |
|---|---|
| Apa pun | `docs/README.md`, lalu bagian terkait di `docs/prd.md` |
| Item roadmap | Barisnya di `docs/roadmap.md` (ID, ketergantungan) dan definisi selesai di §1 |
| Endpoint API | `docs/api.md`, `packages/contracts/openapi.yaml`, skill `api-endpoint`, skill `access-control` |
| Tabel/kolom | `docs/database.md`, `docs/schema.sql`, skill `db-migration` |
| Halaman atau komponen web | `docs/routes.md`, `docs/design-system.md`, skill `web-ui` |
| Isi karya / block | `packages/contracts/blocks/README.md` |
| Siapa boleh apa | `docs/prd.md` §4, §7, §8 dan skill `access-control` |
| Data v1 | `docs/migration-v1.md`, skill `v1-migration` |
| Infrastruktur, CI/CD | `docs/architecture.md` §2, §11 |
| Alasan sebuah keputusan | `docs/decisions.md` (jangan memperdebatkan ulang keputusan yang tercatat) |

## 3. Alur kerja

Ikuti skill `pr-workflow`. Ringkasnya:

1. Satu tugas = satu item roadmap (atau bagian kecilnya). Kerjakan **hanya** itu.
2. Branch dari `next`: `feat/m1-03-login`, `fix/…`, `docs/…`, `chore/…`. PR selalu ke `next`. PR bertumpuk boleh.
3. **Micro commit**: satu langkah logis per commit, format `type(scope): deskripsi bahasa Indonesia`
   (`feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`, `build`).
4. Sebelum membuka PR: semua pemeriksaan lokal hijau (`make check` setelah M0) dan checklist di template PR terisi.
5. Jangan merge PR sendiri kecuali tugasmu memang menyuruh.
6. Akhiri pekerjaan dengan laporan (format di §7).

## 4. Aturan teknis inti

- **Kontrak dulu.** Endpoint baru atau berubah: ubah `openapi.yaml` → generate → baru tulis kode.
- **Jangan edit file hasil generate** (kode OpenAPI, sqlc, klien web). Ubah sumbernya lalu generate ulang.
- **SQL hanya lewat sqlc**, tidak ada ORM, tidak ada SQL dirangkai dari input. Filter cakupan jurusan ada di SQL.
- **Banyak perubahan dalam satu aksi = satu transaksi**; job River dimasukkan di transaksi yang sama.
- **Tidak berwenang melihat = 404.** Setiap aturan akses punya test yang memanggil API langsung tanpa izin.
- **Konten pengguna tidak pernah dirender sebagai HTML mentah.** Teks karya disimpan sebagai JSON terstruktur.
- **Web**: data API hanya lewat klien hasil generate; komponen shadcn/ui dengan token `docs/design-system.md`; Inter; ikon lucide;
  hitam-putih, warna hanya untuk makna; aksi singkat = modal (bottom sheet di HP).
- **Bahasa**: kode, identifier, komentar kode dalam bahasa Inggris. Teks UI dan pesan error API dalam bahasa Indonesia.
- Waktu `timestamptz`/UTC, ID UUID v7 dari database, setiap fungsi I/O Go menerima `context.Context` pertama.

## 5. Keamanan (tidak bisa ditawar)

- Password Argon2id (hash bcrypt v1 hanya diverifikasi lalu di-hash ulang). Token sesi dan recovery code disimpan sebagai hash/HMAC.
- Cookie `__Host-` dengan `HttpOnly`, `Secure`, `SameSite=Lax`; CSRF wajib untuk request yang mengubah data.
- Unggahan dicek isinya, diproses ulang, dan tidak pernah disajikan sebagai HTML.
- NIS/NIP, password, token, cookie, isi `.env` tidak boleh dikirim ke klien yang tidak berhak dan tidak boleh masuk log.
- Jangan commit `.env`, secret, kunci, `node_modules`, `.next`, binary, dump database, atau data pribadi asli siswa.
  Data contoh di test dan seed selalu fiktif.

## 6. Hal yang dilarang tanpa izin eksplisit di tugas

- Menambah dependensi baru, mengganti versi mayor, atau menambah layanan di Docker Compose.
- Mengubah `docs/prd.md`, `docs/decisions.md`, atau keputusan produk lain. Usulkan di laporan.
- Refactor besar di luar cakupan tugas, atau "sekalian merapikan" file lain.
- Menonaktifkan, melewati, atau melemahkan test, lint, atau pemeriksaan CI.
- Apa pun yang menyentuh `main`, server produksi, secret, atau deploy.

Bila tugas bertentangan dengan dokumen ini, berhenti dan laporkan; jangan menebak.

## 7. Format laporan akhir

```
Ringkasan: <1–3 kalimat>
PR: <URL> (base: next, head: <branch>) — commit: <jumlah>
Roadmap: <ID> — selesai / sebagian (<yang belum>)
Pemeriksaan: <perintah yang dijalankan dan hasilnya>
Menyimpang dari dokumen: <tidak ada / jelaskan>
Pertanyaan atau usulan: <bila ada>
```

## 8. Perintah

Ditetapkan di M0 dan wajib tersedia sebagai target `make`:

| Perintah | Fungsi |
|---|---|
| `make dev-up` / `make dev-down` | Menyalakan/mematikan Postgres dan RustFS dev |
| `make generate` | Generate kode OpenAPI (Go + klien web) dan sqlc |
| `make migrate-new name=<nama>` | Membuat file migrasi goose baru |
| `make migrate-up` / `make migrate-down` | Menjalankan/membatalkan migrasi di DB dev |
| `make lint` | golangci-lint + ESLint + lint OpenAPI |
| `make test` | Test Go (termasuk integrasi) + test web |
| `make check` | `generate` tanpa perubahan + `lint` + typecheck + `test` (yang dijalankan CI) |
