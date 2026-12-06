---
name: access-control
description: Aturan siapa boleh melihat dan melakukan apa di Grafikarsa (jenis akun, wewenang, cakupan jurusan, profil tersembunyi, karya belum tayang, reviewer) dan cara menerapkan serta mengujinya di API dan web. Pakai setiap kali endpoint atau halaman bergantung pada siapa penontonnya.
---

# Kontrol akses

Sumber: `docs/prd.md` §4, §7, §8 dan `docs/routes.md` §1.2.

## Model

- **Jenis akun**: `siswa`, `guru`, `tendik`. **Siklus**: `aktif`, `alumni`, `nonaktif`.
- **Kemampuan dasar sama untuk semua akun** (profil, Studio, karya, follow, apresiasi, komentar).
- **Wewenang tambahan** (`role_grants`, cakupan `major_id` atau semua jurusan):

| Wewenang | Bisa |
|---|---|
| Guru (bawaan jenis akun) | Proyek untuk kelas yang diajarnya (`teaching_assignments`), template pribadi, review karya di proyeknya |
| `moderator_konten` | Review karya bebas dalam cakupannya, tangani laporan dalam cakupannya |
| `koordinator_jurusan` | Review karya bebas jurusannya + cadangan karya proyek jurusannya yang lewat batas merah, proyek/template jurusan, kelola kelas/siswa/grup jurusan, log audit jurusan |
| `admin` | Semua |

## Aturan yang paling sering terlupa

1. **Tidak berwenang melihat = 404**, termasuk `/admin/*`, `/moderasi/*`, dan endpoint pengelola. 401 hanya bila belum masuk.
2. **Karya belum tayang** (`draf`, `menunggu_review`, `perlu_revisi`, `ditolak`, `diarsipkan`, `diturunkan`) hanya terlihat oleh
   pemilik, reviewer yang berwenang atas kasus itu, dan admin.
3. **Profil tersembunyi** (`profile_visible = false`): 404 bagi semua kecuali pemilik dan admin; tidak muncul di pencarian,
   direktori, saran, dan daftar pengikut/mengikuti. Profil siswa tidak bisa disembunyikan.
4. **Data identitas** (NIS, NISN, NIP) hanya untuk pemilik dan pengelola yang berwenang. Email/HP/alamat hanya tampil bila `show_*`.
5. **Cakupan jurusan difilter di SQL** (`WHERE major_id = ANY($scope)`), tidak pernah dengan memfilter hasil di Go atau web.
6. **Akun `activation_required` atau `password_change_required`** hanya boleh memanggil endpoint aktivasi/ganti password,
   sesi, dan keluar (403 `ACTIVATION_REQUIRED` / `PASSWORD_CHANGE_REQUIRED` untuk yang lain).
7. Akun `nonaktif` tidak bisa masuk dan semua sesinya dicabut.

## Penerapan

- **API**: satu helper otorisasi per domain di `internal/domain/<domain>`, dipanggil service. Respons membawa objek `viewer`
  berisi flag (`canEdit`, `canReview`, `canTakedown`, `isOwner`, …) yang dihitung dari aturan yang sama.
- **Web**: hanya membaca `viewer` dan `capabilities` dari API. Layout server memakai `requireViewer()` dan
  `requirePermission()`; tidak berwenang → `notFound()`. Jangan menulis ulang aturan di komponen.
- Aksi pengelola dicatat di `audit_logs` beserta `major_id` bila ada cakupan.

## Test wajib untuk setiap aturan

Panggil API langsung (bukan lewat UI) sebagai:

- tamu,
- pengguna biasa tanpa wewenang,
- pemegang wewenang di **jurusan lain**,
- pemegang wewenang yang benar (harus berhasil),
- pemilik (bila relevan).

Pastikan status (404/401/403) dan isi respons tidak membocorkan keberadaan sumber daya.
