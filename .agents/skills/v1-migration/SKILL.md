---
name: v1-migration
description: Aturan bekerja dengan data Grafikarsa v1 dan alat tools/migrate-v1 — sumber data yang boleh dipakai, larangan menyentuh produksi, pemetaan tabel, dan cara memverifikasi bahwa tidak ada data yang hilang. Pakai untuk item roadmap M8 atau tugas apa pun yang membaca data v1.
---

# Migrasi data v1

Sumber: `docs/migration-v1.md` (pemetaan, aturan konversi, redirect, verifikasi), `docs/database.md`.

## Sumber data

- **Hanya** dump/salinan database v1 dan salinan bucket MinIO yang diberikan pemilik proyek untuk tugas itu.
- **Dilarang** menyambung ke server produksi, database produksi, atau MinIO produksi.
- Dump berisi data pribadi siswa: simpan di luar repo, jangan pernah di-commit, jangan disalin ke log, laporan, PR,
  atau issue. Contoh di test memakai data fiktif.

## Prinsip

1. **Tidak ada data isian pengguna yang hilang.** Bila sesuatu tidak bisa dipindah apa adanya, ubah ke bentuk terdekat
   (mis. URL luar → block `button`) dan catat di laporan; jangan dibuang diam-diam.
2. **Bisa diulang.** Setiap baris membawa `legacy_v1_id`; menjalankan ulang tidak membuat duplikat.
3. **Dry-run dulu.** Mode `inspect` → `dry-run` → `execute` → `verify`.
4. Login lama tetap jalan: hash bcrypt dibawa, akun dengan password = NIS ditandai `activation_required`, email buatan
   `{NIS}@grafikarsa.com` masuk `legacy_login_email`.

## Verifikasi wajib

- Jumlah per tabel cocok dengan tabel di `docs/migration-v1.md` §2 (kecuali yang memang tidak dipindah).
- Setiap konversi yang mengubah bentuk data tercatat di laporan dengan jumlahnya.
- Contoh acak karya tayang tampil sama (judul, gambar, urutan block, tautan).
- Redirect v1 mengembalikan 301 ke halaman yang ada.
