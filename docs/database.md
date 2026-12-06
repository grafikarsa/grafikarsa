# Database

> Bagian dari [prd.md](prd.md). Skema lengkap: [schema.sql](schema.sql) (sudah diuji jalan di PostgreSQL 18.4).
> Migrasi `goose` ada di [`apps/api/db/migrations/`](../apps/api/db/migrations), dipecah per domain; River membuat tabelnya sendiri.
> [`schema.sql`](schema.sql) harus tetap sama dengan hasil migrasi.

## 1. Konvensi

| Hal | Aturan |
|---|---|
| Primary key | `uuid` dengan default `uuidv7()` (urut waktu, aman untuk indeks) |
| Waktu | `timestamptz`, disimpan UTC |
| Enum | `text` + `CHECK`, nilai dalam bahasa Indonesia bila tampil ke pengguna (`draf`, `tayang`), agar mudah diubah lewat migrasi |
| Batas panjang | Dicek di service, `CHECK` di DB sebagai pengaman terakhir |
| `updated_at` | Diisi trigger `set_updated_at()` |
| Hapus | Karya dan komentar hapus lunak (`deleted_at`); sisanya hapus biasa dengan `ON DELETE` yang jelas |
| Jejak v1 | Kolom `legacy_v1_id` (atau `legacy_v1_*`) unik di tabel yang menerima data v1, untuk migrasi ulang dan pengecekan |
| Nama | Tabel dan kolom bahasa Inggris |

## 2. Peta tabel

| Domain | Tabel |
|---|---|
| Akun | `users`, `username_history`, `social_links`, `sessions`, `recovery_codes`, `one_time_tokens`, `rate_limits`, `user_preferences` |
| Akademik | `majors`, `academic_years`, `classes`, `enrollments`, `teaching_assignments`, `promotion_runs`, `promotion_items` |
| Wewenang | `role_grants` |
| Media | `media`, `media_variants` |
| Proyek | `tags`, `templates`, `template_versions`, `projects`, `project_targets`, `project_reviewers` |
| Karya | `works`, `work_versions`, `work_tags`, `work_version_media`, `work_slug_history` |
| Moderasi | `rejection_reasons`, `review_cases`, `review_notes`, `reports` |
| Sosial | `follows`, `appreciations`, `saved_works`, `comments`, `work_views`, `work_stats` |
| Notifikasi | `notifications`, `notification_preferences`, `smtp_config` |
| Lainnya | `feedback`, `settings`, `audit_logs`, `rubric_metrics`, `legacy_redirects` |

## 3. Akun

- `users` menyimpan jenis akun (`siswa`/`guru`/`tendik`) dan siklus (`aktif`/`alumni`/`nonaktif`) secara terpisah.
  Alumni hanya untuk jenis siswa.
- **Visibilitas profil**: `profile_visible`; constraint `users_siswa_always_visible` memaksa siswa (termasuk alumni) selalu tampil.
  Default untuk akun non-siswa diatur aplikasi saat membuat akun (tersembunyi).
- **Masuk** dicari lewat salah satu indeks unik: `username`, `nis`, `nisn`, `nip`, `lower(email)`, `lower(legacy_login_email)`.
- `password_algo` = `bcrypt` untuk hash dari v1; diganti ke `argon2id` setelah pengguna berhasil masuk.
- `activation_required` (akun baru dan akun v1 yang password-nya masih NIS) dan `password_change_required` (setelah reset admin)
  dicek di setiap request oleh middleware; selama `true`, hanya endpoint aktivasi/ganti password yang boleh dipakai.
- **Ganti username** maksimal 2 kali per 30 hari: hitung baris `username_history` milik pengguna dalam 30 hari terakhir.
  Riwayat yang sama dipakai untuk redirect `/@username-lama` selama username lama belum dipakai orang lain.
- `sessions.token_hash` = SHA-256 token; token asli hanya ada di cookie. Mencabut sesi = isi `revoked_at`.

## 4. Akademik dan wewenang

- `enrollments` adalah riwayat kelas sekaligus kelas saat ini (`is_current`, satu per pengguna).
- `teaching_assignments` menghubungkan guru dengan kelas yang diajarnya. Dipakai untuk:
  kelas yang boleh dijadikan sasaran proyek guru, dan reviewer saat proyek memakai `reviewer_mode = 'guru_pengampu'`.
- `promotion_runs.rollback_until` diisi `executed_at + 14 hari` saat dijalankan; batal hanya boleh sebelum waktu itu.
- `role_grants`: wewenang tambahan dengan cakupan. `koordinator_jurusan` wajib punya `major_id`; `admin` tidak boleh;
  `moderator_konten` boleh keduanya (NULL = semua jurusan). Riwayat pemberian/pencabutan tidak dihapus.

## 5. Proyek dan template

- `templates` punya cakupan `pribadi`/`jurusan`/`sekolah`. Isinya ada di `template_versions.slots` (JSON array:
  `key`, `type` jenis block, `hint`, `required`). Mengubah template membuat versi baru; karya menyimpan versi yang dipakai,
  jadi karya lama tidak ikut berubah.
- `projects.scope` + `project_targets` menentukan siapa sasaran:

  | Contoh | Baris `project_targets` |
  |---|---|
  | Tugas guru untuk XI RPL A dan XI RPL B | `(class_id = XI RPL A)`, `(class_id = XI RPL B)` |
  | Proyek jurusan RPL untuk kelas XI | `(major_id = RPL, grade = 11)` |
  | PJBL Semester 2 untuk kelas XI dan XII semua jurusan | `(grade = 11)`, `(grade = 12)` |

- Reviewer proyek: `project_reviewers` (pembuat otomatis `is_manager`) ditambah guru pengampu kelas pemilik bila
  `reviewer_mode = 'guru_pengampu'`. Cadangan (koordinator jurusan, admin) tidak disimpan; dihitung dari `role_grants`.

## 6. Karya, versi, dan revisi

```
works (1) ──< work_versions (banyak)
  status: draf → menunggu_review → tayang / perlu_revisi / ditolak; tayang ↔ diarsipkan; tayang → diturunkan
  published_version_id → versi yang sedang tayang
```

- `works.status` adalah status publik karya (PRD §6). `work_versions.state` adalah status tiap versi.
- Karya baru punya versi `awal`. Selama karya belum pernah tayang, `works.status` mengikuti state versi awal.
- Setelah tayang, perubahan dibuat sebagai versi `revisi`. `works.status` tetap `tayang`; revisi punya state sendiri.
  Saat revisi disetujui, `published_version_id` pindah ke revisi itu. Revisi yang ditolak atau dibuang tidak mengubah apa pun.
- Paling banyak **satu versi terbuka** per karya (indeks unik parsial `work_versions_one_open`).
- Versi yang sudah `disetujui`, `ditolak`, atau `dibuang` **tidak bisa diubah isinya** (trigger `work_versions_freeze`).
- `works.title`, `summary`, `cover_media_id`, `search_vector`, dan `work_tags` adalah salinan untuk daftar dan pencarian:
  dari versi tayang bila sudah tayang, dari versi awal bila belum.
- `body` berisi block dengan skema per jenis (di `packages/contracts/blocks`). Teks disimpan sebagai JSON terstruktur, bukan HTML.
- `lock_version` mencegah dua tab menimpa simpanan satu sama lain (update wajib menyertakan versi terakhir yang dibaca).
- `work_version_media` mencatat file yang dipakai versi; saat versi disetujui, file-file ini dipublikasikan ke bucket publik.
- Hapus karya = `deleted_at`; admin bisa memulihkan dalam 30 hari, setelah itu job menghapus permanen beserta file privatnya.

## 7. Moderasi

- Setiap pengiriman versi membuat satu `review_cases` (`UNIQUE (version_id)`).
- `queue = 'proyek'` bila karya ditautkan ke proyek, selain itu `'bebas'`. `major_id` dan `class_id` diambil dari kelas
  pemilik saat dikirim, agar routing tidak berubah walau pemilik pindah kelas.
- **FIFO**: antrian = kasus `terbuka` diurutkan `entered_queue_at`. Kirim ulang setelah revisi membuat kasus baru dengan waktu baru.
- **Umur**: dihitung dari `entered_queue_at` terhadap pengaturan `queue.warn_days` (default 3) dan `queue.danger_days` (default 7).
- **"Sedang dibuka"**: `opened_by`/`opened_at`, dianggap kedaluwarsa bila lebih dari 30 menit. Hanya informasi, bukan kunci.
- **Keputusan pertama yang berlaku**: keputusan ditulis dengan `UPDATE review_cases SET ... WHERE id = $1 AND state = 'terbuka'`;
  bila 0 baris berubah, keputusan sudah diambil orang lain.
- `review_notes` menyimpan catatan per block (`block_id`) atau umum.
- `reports` diarahkan ke Moderator Konten dan koordinator lewat `major_id` pemilik target. Satu pelapor hanya punya satu laporan
  terbuka per target.

## 8. Sosial dan notifikasi

- `work_views` menyimpan satu baris per penonton per karya per hari (`viewer_key` = hash user id atau hash sesi anonim).
- `work_stats` diperbarui job berkala, dipakai untuk urutan populer 7 hari, 30 hari, dan sepanjang masa.
- Komentar teks biasa, balasan satu tingkat. Komentar yang disembunyikan lewat laporan diisi `hidden_at`.
- Jenis notifikasi tetap di `CHECK`; `notification_preferences` mengatur in-app dan email per jenis.
- `smtp_config` satu baris; password terenkripsi dengan kunci dari environment dan tidak pernah dikirim ke klien.

## 9. Pengaturan bawaan (seed)

| Kunci | Nilai awal |
|---|---|
| `queue.warn_days` | `3` |
| `queue.danger_days` | `7` |
| `queue.open_expiry_minutes` | `30` |
| `upload.image_max_mb` | `10` |
| `upload.document_max_mb` | `20` |
| `upload.avatar_max_mb` | `2` |
| `upload.daily_quota_mb` | `200` |
| `username.max_changes_per_30d` | `2` |
| `promotion.rollback_days` | `14` |
| `work.restore_days` | `30` |

Seed lain ada di `apps/api/db/seeds/`: 8 jurusan, alasan penolakan baku (`rejection_reasons`), dan metrik rubrik.
Akun admin pertama dibuat lewat `make admin-create` (bukan seed berisi password) dan wajib ganti password saat masuk pertama.
