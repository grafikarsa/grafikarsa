---
name: db-migration
description: Cara mengubah skema PostgreSQL Grafikarsa — migrasi goose yang bisa di-rollback, konvensi kolom dan constraint, sinkron dengan docs/schema.sql dan docs/database.md, sqlc, dan test. Pakai setiap kali menambah atau mengubah tabel, kolom, indeks, atau constraint.
---

# Mengubah skema database

## Konvensi (wajib)

Lihat `docs/database.md` §1. Ringkasnya:

- PK `uuid DEFAULT uuidv7()`; waktu `timestamptz`; `created_at`/`updated_at` dengan trigger `set_updated_at()`.
- Enum = `text` + `CHECK (... IN (...))`, bukan tipe `ENUM` PostgreSQL.
- Setiap kolom teks bebas punya batas panjang lewat `CHECK`.
- Foreign key selalu menyebut `ON DELETE` secara eksplisit.
- Indeks untuk setiap pola query yang dipakai (termasuk indeks parsial untuk antrian dan status).
- Tabel yang menerima data v1 punya kolom `legacy_v1_id uuid UNIQUE`.
- Nama tabel/kolom bahasa Inggris, `snake_case`, tabel jamak.

## Langkah

1. Pastikan perubahan sesuai `docs/database.md`. Bila belum tercantum, perbarui dokumen itu di commit yang sama dengan migrasi.
2. `make migrate-new name=<deskripsi_singkat>` lalu isi bagian `-- +goose Up` dan `-- +goose Down`.
   - `Down` harus benar-benar membatalkan `Up`.
   - Satu migrasi = satu perubahan logis.
   - **Jangan pernah mengubah migrasi yang sudah ada di `next`.** Buat migrasi baru.
3. Perubahan pada tabel besar: tambah kolom `NULL` dulu, isi data, baru tambah `NOT NULL`/constraint di migrasi berikutnya.
4. Perbarui `docs/schema.sql` agar tetap mencerminkan skema akhir.
5. `make migrate-up`, lalu `make migrate-down` dan `make migrate-up` lagi untuk membuktikan rollback jalan.
6. Tulis/ubah query di `db/queries/*.sql`, lalu `make generate`.
7. Test integrasi yang memakai kolom/constraint baru, termasuk constraint yang seharusnya menolak data salah.

## Larangan

- Data pribadi asli atau dump produksi di migrasi/seed.
- Menghapus kolom yang masih dipakai kode di commit yang sama; lakukan bertahap.
- Trigger yang berisi aturan bisnis kompleks. Trigger hanya untuk hal mekanis (`updated_at`, pembekuan versi).
