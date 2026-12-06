---
name: pr-workflow
description: Cara mengerjakan satu item roadmap Grafikarsa dari awal sampai PR siap direview — memilih cakupan, branch, micro commit, PR bertumpuk, pemeriksaan, dan laporan akhir. Pakai di awal setiap tugas coding di repo ini.
---

# Alur kerja PR

## 1. Sebelum mulai

1. `git fetch origin` lalu pastikan bekerja dari `origin/next` terbaru (atau dari branch PR yang menjadi dasar tumpukan).
2. Temukan item di `docs/roadmap.md`. Catat ID-nya (mis. `M1-03`) dan kolom "Butuh". Bila ketergantungan belum
   ada di `next` dan tidak ada PR dasar yang disebut di tugas, **berhenti dan laporkan**.
3. Baca dokumen sesuai peta di `AGENTS.md` §2. Tulis untuk dirimu sendiri: apa yang masuk cakupan, apa yang tidak.
4. Cek `docs/decisions.md`. Jangan mengerjakan sesuatu yang bertentangan dengan keputusan tercatat.

## 2. Branch

| Jenis | Nama |
|---|---|
| Fitur roadmap | `feat/<id-kecil>-<slug>` → `feat/m1-03-login` |
| Perbaikan | `fix/<slug>` |
| Dokumen | `docs/<slug>` |
| Tooling/infra | `chore/<slug>`, `ci/<slug>`, `build/<slug>` |

PR bertumpuk: branch kedua dibuat dari branch pertama, PR kedua memakai base = branch pertama, dan deskripsinya
menyebut "Bertumpuk di atas #<nomor>". **Sebelum** PR dasar di-merge dengan menghapus branch-nya, ubah dulu base PR
berikutnya ke `next` (`gh pr edit <nomor> --base next`). Bila branch dasar terhapus duluan, GitHub menutup PR di atasnya.

## 3. Micro commit

- Satu langkah logis per commit, dan setiap commit sebaiknya tetap bisa di-build.
- Urutan yang disarankan untuk fitur API: kontrak → kode generate → migrasi → query + sqlc → domain + test → handler + test → web.
- Format: `type(scope): deskripsi bahasa Indonesia` (huruf kecil, tanpa titik di akhir, ≤ 72 karakter).
  - `type`: `feat`, `fix`, `refactor`, `test`, `docs`, `chore`, `ci`, `build`.
  - `scope`: `api`, `web`, `db`, `contracts`, `auth`, `karya`, `moderasi`, `infra`, dsb.
  - Contoh: `feat(auth): tambah endpoint login`, `test(auth): login gagal untuk akun nonaktif`.
- Kode hasil generate di-commit terpisah: `chore(contracts): generate ulang kode OpenAPI`.
- Jangan `git commit --amend` atau force push pada branch yang PR-nya sudah dibuka, kecuali diminta.

## 4. Sebelum membuka PR

1. Jalankan `make check` (setelah M0). Semua harus hijau. Jangan melemahkan test atau lint supaya lolos.
2. `git diff origin/next --stat`: pastikan tidak ada file di luar cakupan, file hasil build, `.env`, atau data pribadi.
3. Isi template PR (`.github/pull_request_template.md`), centang hanya yang benar-benar dilakukan.

## 5. Membuka PR

```sh
git push -u origin <branch>
gh pr create --base next --head <branch> --title "<type(scope): ringkasan>" --body-file <file>
```

Judul PR mengikuti format commit. Deskripsi berisi ringkasan, ID roadmap, PR dasar (bila bertumpuk), dan pemeriksaan
yang dijalankan.

## 6. Setelah PR dibuka

- Tunggu CI. Bila merah, perbaiki dengan commit baru di branch yang sama.
- Jangan merge sendiri kecuali tugas menyuruh.
- Tutup dengan laporan sesuai `AGENTS.md` §7.
