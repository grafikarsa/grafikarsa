# Grafikarsa — PRD rebuild

> Status: draf 1 (6 Des 2026). Sumber keputusan: diskusi pemilik proyek, audit kode v1, dan data produksi v1.
> Hi-fi: https://claude.ai/artifact/VVABP476ZyhfhXdm8xjcvx (tata letak dan alur; warna akan disesuaikan ke [design-system.md](design-system.md)).
> Dokumen terkait: [routes.md](routes.md) · [design-system.md](design-system.md) · [architecture.md](architecture.md) · [migration-v1.md](migration-v1.md)

---

## 1. Latar belakang

Grafikarsa adalah katalog karya dan jejaring sosial untuk warga SMKN 4 Malang. Versi yang berjalan di produksi (v1)
dipakai nyata, tetapi kodenya sulit dirawat dan punya celah keamanan serius. Rebuild ini dibuat dari nol dengan
**syarat utama: semua data yang sudah diisi pengguna v1 ikut pindah tanpa hilang.**

Gambaran pemakaian v1 (data produksi, 6 Des 2026):

| Hal | Angka |
|---|---|
| Akun | 1.688 (1.687 siswa, 1 admin); 323 aktif dalam 30 hari; 770 belum pernah masuk |
| Karya | 902 tayang · 658 draf · 300 menunggu review · 69 ditolak · 17 diarsipkan |
| Karya lewat series "PJBL Semester 2" | 1.044 (Grafikarsa paling banyak dipakai untuk pengumpulan proyek) |
| Pola waktu | puncak Juni (648 karya tayang dalam sebulan), mengikuti tenggat sekolah |
| Moderasi | 300 antre, paling lama 138 hari; 30 hari terakhir hanya 2 moderator aktif |
| Interaksi | 4.394 follow · 771 apresiasi · 82 komentar · 7.066 notifikasi |
| Jenis block | teks 3.830 · gambar 2.392 · YouTube 984 · PDF 62 · tombol 56 · Figma 16 · dokumen 6 · Canva 2 · PPT 2 · tabel 2 |
| Jurusan | 8 (RPL, TKJ, DKV, ANI, TG, TL, PH, TM) |

Pelajaran utama dari v1:

1. Karya sering lahir dari **proyek sekolah**, jadi proyek harus menjadi bagian inti, bukan tempelan.
2. Moderasi macet karena bergantung pada sedikit orang. Review harus **terbagi** ke guru, koordinator, dan moderator.
3. Fitur yang tidak dipakai (AI ideas, changelog, penilaian) menambah beban tanpa manfaat.
4. Keamanan harus dirancang dari awal: password awal = NIS, HTML pengguna dirender mentah, dan unggahan tanpa
   batas jenis file adalah masalah nyata di v1.

## 2. Tujuan dan prinsip

- **Karya siswa adalah pusat.** Semua fitur lain mendukung karya: membuat, mengumpulkan ke proyek, ditemukan, diapresiasi.
- **Semua karya selalu direview sebelum tayang**, termasuk perubahan pada karya yang sudah tayang. Tidak ada lewat otomatis.
- **Review terbagi** supaya antrian tidak menumpuk. Antrian berurutan FIFO dengan peringatan umur.
- **Satu dasar untuk semua akun.** Guru, admin, dan role lain bisa melakukan semua yang bisa dilakukan siswa. Role hanya menambah menu dan halaman.
- **Tidak ada data v1 yang hilang** saat pindah.
- **Aman dari awal**: otorisasi di server, konten pengguna tidak pernah dirender sebagai HTML mentah, unggahan diproses ulang.
- **Lebih sedikit fitur, tapi selesai dan rapi.**

## 3. Istilah

| Istilah | Arti |
|---|---|
| **Karya** | Portfolio buatan pengguna, tersusun dari block. |
| **Proyek** | Kegiatan tempat karya dikumpulkan, misalnya PJBL Semester 2, Ujian Praktik, lomba, atau tugas kelas dari guru. Punya sasaran (kelas, jurusan, atau sekolah), tenggat opsional, pengelola/reviewer, dan template opsional. |
| **Template** | Susunan block beserta petunjuk pengisian. Bisa dipakai proyek, atau dipilih sendiri untuk karya bebas. |
| **Karya bebas** | Karya yang tidak ditautkan ke proyek mana pun. |
| **Review** | Pemeriksaan karya sebelum tayang. Hasilnya: setujui, minta revisi, atau tolak. |
| **Revisi** | Perubahan pada karya yang sudah tayang. Direview dulu; versi lama tetap tayang sampai revisi disetujui. |

Istilah "series" dan "tugas" dari v1 tidak dipakai lagi. Series v1 dipindah menjadi proyek + template.

## 4. Akun, status, dan wewenang

### 4.1 Jenis akun dan status

| Jenis akun | Keterangan |
|---|---|
| Siswa | Dari data sekolah atau impor. |
| Guru | Pegawai pengajar. |
| Tendik | Tenaga kependidikan. |

| Status | Keterangan |
|---|---|
| Aktif | Normal. |
| Alumni | Siswa yang sudah lulus. Status, bukan jenis akun. Diset otomatis saat kenaikan kelas. Karya alumni tetap tayang tanpa batas waktu. |
| Perlu aktivasi | Belum pernah masuk, atau password masih default. Wajib ganti password dan simpan recovery code. |
| Nonaktif | Tidak bisa masuk. Kontennya tetap ada tetapi bisa disembunyikan admin. |

### 4.2 Kemampuan dasar (semua akun)

Semua akun, apa pun jenis dan wewenangnya, punya: profil `/@username`, Studio (membuat dan mengelola karya),
mengumpulkan karya ke proyek yang menyasar dirinya, follow, apresiasi, komentar, simpan karya, notifikasi,
kirim masukan, dan pengaturan akun.

### 4.3 Wewenang tambahan

| Wewenang | Siapa | Menu/halaman tambahan |
|---|---|---|
| (bawaan Guru) | Semua guru | Kelola proyek kelasnya, template miliknya, review karya di proyeknya |
| **Moderator Konten** | Ditunjuk admin. Bisa dipegang akun siswa. Cakupan semua jurusan atau jurusan tertentu | Antrian karya bebas, laporan |
| **Koordinator Jurusan** | Guru yang ditunjuk, 1 jurusan | Moderasi jurusannya, proyek dan template jurusan, kelola kelas/siswa/grup jurusannya, laporan jurusan |
| **Admin** | Pengelola sekolah | Semua: data sekolah, impor, wewenang, proyek dan template sekolah, pengaturan (termasuk SMTP), audit |

Semua pemberian dan pencabutan wewenang tercatat di log audit.

### 4.4 Visibilitas profil

- **Siswa dan alumni:** profil selalu publik dan bisa dicari. Kontak (email, nomor HP, alamat) bisa disembunyikan satu per satu.
- **Guru, tendik, dan pemegang wewenang non-siswa:** bisa memilih menampilkan atau menyembunyikan profil. **Default: tersembunyi.**
- Profil tersembunyi:
  - `/@username` tampil 404 untuk semua orang, kecuali pemilik dan admin;
  - tidak muncul di direktori, pencarian, saran, dan daftar pengikut/mengikuti orang lain (jumlah tetap dihitung);
  - komentar dan karya tayangnya tetap menampilkan nama dan badge role, tanpa tautan profil;
  - saat akan menerbitkan karya, pemilik diberi tahu bahwa namanya akan terlihat.

## 5. Fitur fase 1

### 5.1 Akun dan masuk

- Masuk dengan **username, NIS, NIP, atau email** (email tetap bisa dipakai masuk, demi pengguna v1).
- Aktivasi wajib untuk akun baru dan akun yang password-nya masih default: ganti password, pilih username bila belum, simpan 8 recovery code.
- Lupa password: recovery code; lewat email hanya bila SMTP aktif dan email terverifikasi; reset oleh admin (password sementara, wajib diganti saat masuk).
- Daftar sesi aktif dan cabut sesi. Ganti password, reset oleh admin, dan nonaktifkan akun langsung mengakhiri semua sesi.
- Batas percobaan masuk per akun dan per IP asli (bukan IP proxy).

### 5.2 Profil

Banner, foto profil, nama, bio, link sosial (Instagram, TikTok, GitHub, LinkedIn, YouTube, website, Behance,
Twitter, Dribbble, dan platform v1 lain), email kontak, nomor HP, alamat, pengaturan tampilkan/sembunyikan
per kontak, riwayat kelas, jumlah pengikut/mengikuti, tab Karya dan Tentang.
Username bisa diganti **maksimal 2 kali dalam 30 hari**; URL lama diarahkan ke yang baru.

### 5.3 Karya dan editor

- Block: teks (rich text terbatas, disimpan JSON), gambar, YouTube, PDF, dokumen, PowerPoint, Figma, Canva,
  tombol tautan, tabel. **Semua jenis block v1 tetap didukung.** Embed bebas berupa HTML tidak ada; embed hanya dari daftar layanan yang diizinkan.
- Sampul, judul, tag, dan proyek (opsional).
- Simpan otomatis dan pencegahan konflik antar tab.
- Mulai karya: pilih karya bebas atau proyek; template proyek terpasang otomatis, karya bebas boleh memilih template.
- Panel kelengkapan template (bagian wajib yang belum diisi).
- Tampilan editor mengikuti status (lihat §6).

### 5.4 Proyek dan template

- Guru membuat proyek untuk kelas yang diajarnya; koordinator untuk jurusannya; admin untuk seluruh sekolah.
- Isi proyek: nama, deskripsi, sasaran, tenggat opsional, template opsional, reviewer (pembuat + tambahan).
- Halaman publik proyek: info, struktur template, galeri karya tayang. Siswa sasaran melihat status pengumpulannya dan tombol "Kumpulkan karya".
- Halaman kelola proyek: daftar pengumpulan per siswa (belum mengumpulkan, draf, menunggu, perlu revisi, disetujui), tombol ingatkan, dan pintasan ke review.
- Template: daftar bagian (jenis block + petunjuk + wajib/tidak). Mengubah template tidak mengubah karya yang sudah dibuat.

### 5.5 Moderasi

Lihat §7.

### 5.6 Sosial dan penemuan

- Beranda: tab **Terbaru, Mengikuti, Jurusanku** (tamu: Terbaru, Populer, Dari proyek). Pilihan tab disimpan.
- Katalog `/karya`: filter jurusan, kelas, proyek, tag; urutan terbaru dan populer (7 hari, 30 hari, sepanjang masa).
- Detail karya, apresiasi, komentar dengan balasan, simpan, bagikan, laporkan.
- Follow, daftar pengikut/mengikuti (modal).
- Direktori pengguna dan pencarian (karya, orang, proyek), pintasan ⌘K.
- Grup jurusan dan kelas: halaman yang menampilkan karya anggota terbaru, daftar anggota, dan info grup. Tidak ada postingan khusus grup.

### 5.7 Notifikasi dan email

- Notifikasi di aplikasi: pengikut baru, apresiasi, komentar dan balasan, hasil review, karya masuk antrian (reviewer), antrian lewat batas (reviewer), tenggat proyek.
- Email **opsional**: hanya hidup bila admin mengisi dan mengaktifkan SMTP di `/admin/pengaturan/email`.
  Dipakai untuk verifikasi email, lupa password lewat email, dan notifikasi email yang bisa diatur tiap pengguna.
- Tanpa SMTP, semua fitur tetap berjalan.

### 5.8 Masukan

Pengguna (dan tamu) bisa mengirim masukan berlampiran. Admin mengelola status masukan. Data masukan v1 dipertahankan.

### 5.9 Akademik dan admin

- Jurusan, tahun ajaran, kelas, riwayat kelas.
- Impor siswa/guru dari CSV/Excel dengan pratinjau dan laporan kesalahan.
- Kenaikan kelas dengan pratinjau, eksekusi terjadwal, dan bisa dibatalkan **dalam 14 hari** setelah dijalankan.
- Kelola pengguna (modal), wewenang, konten, tag, masukan, log audit.
- Pengaturan: batas warna antrian (default kuning 3 hari, merah 7 hari), batas unggahan, SMTP.
- Koordinator melihat bagian admin yang relevan, dibatasi ke jurusannya.

## 6. Siklus hidup karya

| Status | Arti | Siapa yang melihat |
|---|---|---|
| `draf` | Sedang dikerjakan | Pemilik |
| `menunggu_review` | Dikirim, ada di antrian | Pemilik, reviewer yang berwenang, admin |
| `perlu_revisi` | Dikembalikan dengan catatan | Pemilik, reviewer, admin |
| `tayang` | Lolos review, publik | Semua |
| `ditolak` | Final, tidak bisa dikirim ulang | Pemilik, reviewer, admin |
| `diarsipkan` | Disembunyikan pemilik dari publik | Pemilik, admin |
| `diturunkan` | Diturunkan moderator/admin setelah tayang, dengan alasan | Pemilik, reviewer, admin |

| Dari | Aksi | Ke | Oleh |
|---|---|---|---|
| `draf` | Kirim review | `menunggu_review` | Pemilik (validasi kelengkapan) |
| `menunggu_review` | Tarik kembali | `draf` | Pemilik |
| `menunggu_review` | Setujui | `tayang` | Reviewer |
| `menunggu_review` | Minta revisi | `perlu_revisi` | Reviewer |
| `menunggu_review` | Tolak | `ditolak` | Reviewer |
| `perlu_revisi` | Kirim ulang | `menunggu_review` | Pemilik |
| `tayang` | Arsipkan / buka arsip | `diarsipkan` / `tayang` | Pemilik |
| `tayang` | Turunkan | `diturunkan` | Moderator Konten, koordinator, admin |
| `diturunkan` | Kirim revisi | revisi masuk antrian | Pemilik |

Revisi karya tayang:

- Pemilik membuat revisi dari versi tayang. Revisi punya siklus sendiri (draf → menunggu → perlu revisi / disetujui / ditolak).
- Selama revisi belum disetujui, **versi lama tetap tayang**. Revisi yang ditolak dibuang; versi tayang tidak berubah.
- Setiap versi yang tayang disimpan sebagai snapshot yang tidak bisa diubah.

Hapus: pemilik bisa menghapus karya berstatus draf, ditolak, atau diarsipkan. Penghapusan bersifat lunak dan bisa dipulihkan admin selama 30 hari.

## 7. Moderasi

### 7.1 Siapa me-review apa

| Jenis karya | Reviewer utama | Cadangan |
|---|---|---|
| Untuk proyek | Pengelola proyek dan reviewer tambahannya | Koordinator jurusan pemilik dan admin |
| Bebas | Moderator Konten (sesuai cakupan) dan koordinator jurusan pemilik | Admin |

Cadangan melihat karya proyek di antriannya setelah karya itu melewati batas merah.

### 7.2 Antrian

- Urutan **FIFO** berdasarkan waktu masuk antrian (kirim ulang setelah revisi = waktu masuk baru).
- Badge umur: abu-abu, **kuning** ≥ batas kuning, **merah** ≥ batas merah. Batas diatur admin.
- Banner jumlah karya lewat batas di antrian dan di beranda reviewer.
- Saat reviewer membuka karya, reviewer lain melihat tanda "Sedang dibuka {nama}" agar karya tidak dikerjakan dua orang sekaligus.
  Tanda ini hanya informasi (bukan kunci) dan hilang otomatis **30 menit** setelah dibuka tanpa keputusan.
- Bila dua reviewer memutuskan hampir bersamaan, hanya keputusan pertama yang berlaku; yang kedua mendapat pesan bahwa karya sudah diputuskan.
- Filter: semua, karya baru, revisi; admin juga per jurusan.

### 7.3 Ruang review

- Pratinjau karya persis seperti tampilan publik; untuk revisi ada mode **Perubahan** (perbandingan dengan versi tayang).
- Catatan per block dan catatan umum.
- Keputusan: **Setujui**, **Minta revisi**, **Tolak** (alasan baku + catatan; ada peringatan bahwa tolak bersifat final).
- **Tidak ada banding.** Penolakan final; perbaikan yang masih mungkin harus lewat Minta revisi.
- Setelah memutuskan, reviewer langsung dibawa ke karya berikutnya.

### 7.4 Laporan dan takedown

- Siapa pun yang masuk bisa melaporkan karya, komentar, atau profil.
- Moderator Konten, koordinator (jurusannya), dan admin menangani laporan: abaikan, sembunyikan komentar, turunkan karya, reset bagian profil.
- Komentar dan profil **tidak** direview sebelum tayang; ditangani lewat laporan.

## 8. Aturan akses

- Otorisasi selalu dicek di server. UI hanya menampilkan apa yang diizinkan server.
- Sumber daya yang tidak boleh dilihat menghasilkan **404**, bukan 403, termasuk halaman admin dan moderasi.
- Tamu hanya bisa melihat dan membagikan. Aksi yang mengubah data meminta masuk.
- Data identitas (NIS, NIP) hanya terlihat oleh pemiliknya dan pengelola yang berwenang.

## 9. Di luar fase 1

| Fase 2 | Tidak dibuat |
|---|---|
| Blog (`/@username/blog/{slug}`) | AI ideas |
| Pengalaman kerja ala LinkedIn | Changelog di dalam aplikasi |
| Badge | Algoritma feed "smart" |
| Kurasi "Pilihan Guru" | Akun mitra industri dan orang tua |
| Penilaian/rubrik di proyek (data metrik v1 tetap disimpan) | Pesan langsung (DM) |
| Ekspor portfolio/CV ke PDF | |
| Karya kolaborasi (banyak author) | |

## 10. Kebutuhan non-fungsional (ringkas)

- **Keamanan:** password Argon2id (hash bcrypt v1 diterima lalu di-hash ulang saat masuk), sesi cookie `HttpOnly` + CSRF,
  konten teks disimpan terstruktur dan disanitasi, unggahan divalidasi isi dan diproses ulang, file pengguna tidak pernah
  disajikan sebagai HTML, header keamanan (CSP, nosniff), log audit untuk aksi pengelola.
- **Kinerja:** halaman publik dirender di server dan bisa di-cache; target nyaman untuk ±2.000 pengguna dengan lonjakan saat tenggat proyek, di server sekolah yang dipakai bersama aplikasi lain.
- **Aksesibilitas:** WCAG 2.1 AA, bisa dipakai dengan keyboard, target sentuh ≥ 44 px, kontras teks ≥ 4.5:1.
- **Keandalan:** backup harian ke lokasi di luar server, uji pemulihan berkala.
- **Bahasa:** semua teks UI dan pesan error berbahasa Indonesia.

## 11. Keputusan yang sudah diambil

| Pertanyaan | Keputusan |
|---|---|
| Apakah penolakan bisa dibanding? | Tidak |
| Berapa lama tanda "sedang dibuka" bertahan? | 30 menit |
| Berapa kali username boleh diganti? | Maksimal 2 kali dalam 30 hari |
| Berapa lama kenaikan kelas bisa dibatalkan? | 14 hari |
| Apakah karya alumni tetap tayang? | Ya, tanpa batas waktu |
