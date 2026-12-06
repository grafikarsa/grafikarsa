# Migrasi data v1

> Bagian dari [prd.md](prd.md). Prinsip: **tidak ada data yang diisi pengguna yang hilang**, dan login pengguna lama tetap jalan.
> Angka diambil dari database produksi v1 pada 6 Des 2026 (Postgres 15, ±37 MB) dan MinIO (±5,4 GB).

## 1. Proses

1. Alat `tools/migrate-v1` dengan mode `inspect` (laporan data bermasalah), `dry-run`, `execute`, `verify` (cocokkan jumlah dan contoh acak), dan laporan akhir.
2. Latihan penuh di salinan data produksi sebelum hari H, minimal sekali, sampai `verify` bersih.
3. Hari H: mode pemeliharaan di v1, backup penuh, migrasi DB, salin media, verifikasi, ganti routing, cabut mode pemeliharaan.
4. v1 tetap bisa dinyalakan lagi dari backup bila migrasi gagal.

## 2. Pemetaan data

| v1 | Jumlah | Ke rebuild | Catatan |
|---|---|---|---|
| `users` | 1.688 | Pengguna | Lihat §3 |
| `user_social_links` | 318 | Link sosial | Semua platform v1 tetap didukung (`personal_website` → `website`); 56 URL tanpa `https://` dilengkapi otomatis |
| `users.bio/avatar/banner` | 190 / 423 / 381 | Profil | Gambar diproses ulang |
| `users.phone/address` + `show_*` | 60 / 26 | Kontak + pengaturan tampil | Nilai `show_email/phone/address` dipertahankan |
| `jurusan` | 8 | Jurusan | Kode tetap |
| `tahun_ajaran` | 2 | Tahun ajaran | 2025 aktif |
| `kelas` | 49 | Kelas | |
| `student_class_history` | 1.688 | Riwayat kelas | |
| `portfolios` | 1.946 | Karya | Lihat §4 |
| `content_blocks` | ±7.350 | Block | Lihat §5 |
| `tags` + `portfolio_tags` | 10 + 1.510 | Tag | |
| `series` + `series_blocks` | 3 | Proyek + template | "PJBL Semester 2" (1.044 karya), "Ujian Praktik" (16), "Lomba Internal" |
| `portfolios.admin_review_note` | 774 | Riwayat review (catatan) | Ditampilkan di riwayat karya |
| `follows` | 4.394 | Follow | |
| `portfolio_likes` | 771 | Apresiasi | |
| `comments` | 82 (18 balasan) | Komentar | Struktur balasan dipertahankan |
| `portfolio_views` | 617 | Statistik tayangan | |
| `notifications` | 7.066 | Notifikasi | Jenis dipetakan; tautan diperbarui ke URL baru |
| `user_feed_preferences` | 498 | Tab default beranda | `smart`/`recent` → Terbaru, `following` → Mengikuti |
| `feedback` | 24 (9 lampiran) | Masukan | Status dipertahankan |
| `assessment_metrics` | 5 | Rubrik default (fase 2) | Disimpan walau belum dipakai |
| `special_roles` + `user_special_roles` | 5 + 13 | Wewenang | Moderator Konten (12) → Moderator Konten, cakupan semua jurusan · GRAFIKARSA DEV (1) → Admin |
| `user_interests` | 155 | Tidak dipindah | Data turunan, bisa dihitung ulang |
| `refresh_tokens`, `token_blacklist` | 17.629 / 0 | Tidak dipindah | Semua pengguna masuk ulang |
| `changelogs` | 0 | Tidak dipindah | Kosong |
| `app_settings.admin_login_path` | 1 | Tidak dipindah | Tidak ada lagi "path rahasia" admin |

## 3. Pengguna dan login

- `student` → jenis akun Siswa; `admin` → akun sistem dengan wewenang Admin. Tidak ada `teacher`/`alumni` di data saat ini.
- **Username dipertahankan** (1.567 masih sama dengan NIS, 120 sudah diganti). URL profil lama diarahkan.
- **Hash password bcrypt dipertahankan**; di-hash ulang ke Argon2id saat pengguna berhasil masuk.
- Saat migrasi, setiap akun diperiksa: bila password masih sama dengan NIS-nya, akun ditandai **perlu aktivasi** (wajib ganti
  password dan simpan recovery code saat masuk).
- Email:
  - 24 email asli → email kontak + bisa dipakai masuk (belum terverifikasi).
  - Email buatan sistem `{NIS}@grafikarsa.com` dari impor v1 tidak ditampilkan sebagai kontak, tetapi tetap diterima sebagai
    identitas masuk agar tidak ada pengguna yang terkunci.
- NIS dipindah ke data identitas (tidak publik). NISN dan NIP kosong di v1.

## 4. Status karya

| v1 | Rebuild | Catatan |
|---|---|---|
| `draft` (658) | `draf` | 297 draf tanpa block dan 104 kelompok draf berjudul sama tetap dipindah apa adanya; pemilik bisa menghapus |
| `pending_review` (300) | `menunggu_review` | Urutan FIFO memakai `updated_at` v1 sebagai perkiraan waktu kirim |
| `rejected` (69) | `perlu_revisi` | Di v1 karya yang ditolak boleh dikirim ulang, jadi artinya sama dengan "perlu revisi" di rebuild |
| `published` (902) | `tayang` | Versi saat ini menjadi snapshot tayang pertama; `published_at` dipertahankan |
| `archived` (17) | `diarsipkan` | |

Slug lama per pengguna dipertahankan; URL `/{username}/{slug}` diarahkan ke `/@username/karya/{slug}`. 2 slug v1 yang tidak sesuai format dinormalisasi; slug lamanya masuk `work_slug_history`.

## 5. Block dan media

- `text`: hampir semua isi v1 berupa teks biasa (hanya 2 dari 3.830 block mengandung tanda `<`). Teks dipecah menjadi
  paragraf per baris kosong dan baris baru menjadi `hardBreak`. Bila ada HTML, hanya tag yang diizinkan yang dibawa lewat
  sanitizer; sisanya dibuang dan dicatat di laporan.
- `youtube`: 180 block kosong (sisa bagian template series yang tidak diisi) tidak dibawa karena tidak berisi data; dicatat
  di laporan. URL lengkap diubah menjadi ID video; URL yang bukan YouTube (mis. Instagram Reels) diubah menjadi block `button`.
- `ppt`/`pdf`/`doc` dengan URL situs luar (bukan file unggahan), serta `figma`/`canva` yang URL-nya tidak cocok dengan pola
  skema, diubah menjadi block `button` agar tautannya tidak hilang.
- `image`, `youtube`, `pdf`, `doc`, `ppt`, `figma`, `canva`, `button`, `table` dipindah ke skema block baru; URL embed dicek
  terhadap daftar layanan yang diizinkan, yang tidak lolos dilaporkan.
- Semua URL media (`/storage/grafikarsa/...` dan host lama `storage.grafikarsa.com`) ditulis ulang ke lokasi baru.
- File di MinIO disalin ke RustFS: milik karya tayang ke bucket publik (setelah diproses ulang), sisanya ke bucket privat.
- File yang tidak dirujuk data mana pun dilaporkan dulu, tidak langsung dihapus.

## 6. Redirect

| URL v1 | Tujuan |
|---|---|
| `/{username}` | `/@username` |
| `/{username}/{slug}` | `/@username/karya/{slug}` |
| `/portfolios` | `/karya` |
| `/storage/grafikarsa/{path}` | `/media/{path-baru}` |

## 7. Verifikasi

- Jumlah per tabel sama dengan tabel di §2 (kecuali yang memang tidak dipindah).
- Contoh acak 50 karya tayang: tampilan, gambar, dan tautan sama dengan v1.
- Login uji: akun dengan password diganti, akun password default (harus masuk ke aktivasi), akun yang masuk lewat email.
- Semua redirect di §6 mengembalikan 301 ke halaman yang ada.
