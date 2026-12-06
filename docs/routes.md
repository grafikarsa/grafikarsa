# Halaman, URL, dan tampilan per role

> Bagian dari [prd.md](prd.md). Semua di satu domain `grafikarsa.com`: web di `/`, API di `/api`, file publik di `/media`.

## 1. Aturan umum

### 1.1 Bentuk tampilan

| Kode | Bentuk | Kapan dipakai |
|---|---|---|
| **H** | Halaman penuh | Tempat pengguna lama bekerja atau membaca: editor, ruang review, pengaturan, kelola proyek, daftar admin |
| **M** | Modal yang punya URL | Daftar atau isi pendek yang perlu bisa dibagikan. Dibuka dari halaman lain = modal; dibuka langsung atau setelah refresh = halaman |
| **m** | Modal tanpa URL | Aksi singkat: buat/ubah data kecil, konfirmasi, form pendek |

- Desktop: modal di tengah. HP: **bottom sheet** (satu komponen `ResponsiveDialog`).
- Modal ber-URL memakai *intercepting route* + *parallel route* Next.js.
- Konfirmasi hapus/aksi berbahaya memakai alert dialog.

### 1.2 Conditional rendering

1. Sesi dibaca di server (cookie). Tidak ada tampilan yang berkedip saat status masuk dicek.
2. API mengirim flag per data untuk penonton saat itu, misalnya `viewer: { canEdit, canReview, canTakedown, isOwner, isFollowing }`.
   UI tidak menghitung ulang aturan akses.
3. Penjagaan halaman di layout server: `requireViewer()` untuk halaman yang wajib masuk (tamu diarahkan ke `/masuk?next=…`),
   `requirePermission()` untuk halaman pengelola (tidak berwenang = **404**).
4. Halaman publik dirender sama untuk semua orang dan bisa di-cache. Bagian khusus penonton (tombol apresiasi, toolbar pemilik,
   tombol review) dimuat sebagai komponen kecil di klien.
5. Tombol aksi: **disembunyikan** bila pengguna tidak akan pernah bisa memakainya; **dinonaktifkan dengan alasan** bila hanya
   sementara; untuk tamu tetap tampil tetapi membuka ajakan masuk.
6. Konten yang belum tayang = 404 bagi semua kecuali pemilik, reviewer yang berwenang, dan admin.

### 1.3 Navigasi

- Desktop: tiga kolom. Kiri navigasi (275 px), tengah konten (maks. 600 px untuk feed/detail), kanan panel samping (maks. 390 px).
  Halaman kerja (editor, review, admin) memakai lebar penuh.
- Navigasi kiri berisi menu dasar untuk semua, lalu bagian tambahan sesuai wewenang: **Mengajar** (kelola proyek, template),
  **Moderasi** (antrian dengan jumlah, laporan), **Admin** / **Kelola jurusan**.
- HP: navigasi bawah (Beranda, Karya, Notifikasi, Studio), tombol bulat **+** untuk membuat karya, menu samping dari avatar
  (profil, Studio, proyek, menu tambahan sesuai wewenang, pengaturan, keluar).

## 2. Halaman umum

| URL | Bentuk | Tamu | Masuk (semua) | Perbedaan per role |
|---|---|---|---|---|
| `/` | H | Feed Terbaru/Populer/Dari proyek + ajakan masuk | Feed Terbaru/Mengikuti/Jurusanku + kotak "buat karya" | Panel kanan: **Siswa** proyek aktif dan status karyanya · **Guru** "Perlu direview" + progres proyek · **Moderator Konten** antrian karya bebas · **Koordinator** antrian jurusan + kelola jurusan · **Admin** antrian per jurusan + status sistem (mis. SMTP belum diatur) |
| `/masuk` `/aktivasi` `/lupa-sandi` `/ganti-sandi` | H | Form | Diarahkan ke `/` (kecuali `/ganti-sandi` bila diwajibkan) | — |
| `/karya` | H | Katalog + filter | Sama + status apresiasi | Di HP, filter dibuka sebagai bottom sheet |
| `/@username` | H | Profil: tab Karya, Tentang | + tombol Ikuti | **Pemilik:** Edit profil (ke pengaturan), Studio · profil tersembunyi: 404 kecuali pemilik dan admin; pemilik melihat banner "profilmu tersembunyi" |
| `/@username/pengikut` `/@username/mengikuti` | M | Daftar | + tombol ikuti per orang | Profil tersembunyi tidak tampil di daftar |
| `/@username/karya/{slug}` | H | Detail; apresiasi/komentar membuka ajakan masuk | Apresiasi, komentar, ikuti, simpan, laporkan | **Pemilik:** status + Buat revisi + Arsipkan; banner bila revisi menunggu · **Reviewer:** banner + tombol Review bila ada versi menunggu · **Moderator/Koordinator/Admin:** menu Turunkan dan Riwayat review · belum tayang: 404 kecuali pemilik, reviewer, admin |
| `/@username/karya/{slug}/suka` | M | Daftar yang mengapresiasi | Sama | — |
| `/proyek` | H | Daftar proyek berjalan | Sama | — |
| `/proyek/{slug}` | H | Info, struktur template, galeri karya | Sama | **Siswa sasaran:** status pengumpulan + Kumpulkan karya (m) · **bukan sasaran:** keterangan sasaran · **Pengelola/admin:** ringkasan + Kelola |
| `/pengguna` | H | Direktori (hanya profil yang tampil) | Sama | — |
| `/jurusan/{kode}` `/kelas/{slug}` | H | Karya anggota terbaru, anggota, info | Sama | **Admin/Koordinator:** ubah tampilan grup (m) |
| `/cari` | M | Hasil karya, orang, proyek | Sama | Dibuka dengan ⌘K |
| `/notifikasi` | M | → `/masuk` | Popover di desktop, sheet di HP | Reviewer juga mendapat notifikasi antrian |
| `/masukan` | M | Kirim masukan | Kirim + riwayat masukan sendiri | — |
| `/pedoman` `/tentang` `/privasi` | H | Statis | Statis | — |

Redirect dari v1: `/{username}` → `/@username`, `/{username}/{slug}` → `/@username/karya/{slug}`,
`/storage/grafikarsa/*` → `/media/*`. Username lama dan slug lama tetap diarahkan.

## 3. Studio (wajib masuk)

| URL | Bentuk | Siapa | Isi |
|---|---|---|---|
| `/studio` | H | Semua | Karya sendiri per status (Semua, Draf, Menunggu review, Perlu revisi, Tayang, Ditolak, Arsip) + banner karya yang perlu revisi |
| (Karya baru) | m | Semua | Judul, tujuan (karya bebas atau proyek yang menyasar dirinya), template |
| `/studio/karya/{id}` | H | Pemilik | Editor; tampilan mengikuti status (tabel di bawah) |
| `/studio/proyek` `/studio/proyek/{slug}` | H | Guru, Koordinator, Admin | Daftar proyek; pengumpulan per siswa; Buat/Ubah proyek (m) |
| `/studio/template` `/studio/template/{id}` | H | Guru, Koordinator, Admin | Daftar dan editor template |

| Status karya | Tampilan editor | Tombol utama |
|---|---|---|
| Draf | Editor penuh, simpan otomatis | Kirim review · Hapus draf |
| Menunggu review | Hanya baca + banner | Tarik kembali |
| Perlu revisi | Editor + catatan reviewer per block | Kirim ulang |
| Tayang (revisi) | Editor revisi + banner "versi tayang tidak berubah" | Kirim revisi · Buang revisi |
| Ditolak | Hanya baca + alasan | — |
| Diarsipkan | Hanya baca | Buka arsip |

## 4. Moderasi (selain role berikut: 404)

| URL | Bentuk | Guru | Moderator Konten | Koordinator | Admin |
|---|---|---|---|---|---|
| `/moderasi` | H | Karya di proyeknya | Karya bebas sesuai cakupan | Karya bebas jurusannya + cadangan proyek jurusan yang lewat batas merah | Semua, filter jurusan |
| `/moderasi/{id}` | H | Ruang review (Minta revisi/Tolak/Setujui membuka m) | Sama | Sama | Sama |
| `/moderasi/laporan` | H | 404 | Sesuai cakupan | Jurusannya | Semua |

## 5. Pengaturan (wajib masuk, semua halaman penuh)

| URL | Isi |
|---|---|
| `/pengaturan/profil` | Banner, foto profil, nama, bio, link sosial |
| `/pengaturan/akun` | Username, email (+ status verifikasi bila SMTP aktif), nomor HP, alamat, tampilkan/sembunyikan tiap kontak, **visibilitas profil** (non-siswa) |
| `/pengaturan/keamanan` | Ganti password, recovery code (m), sesi aktif |
| `/pengaturan/notifikasi` | Jenis notifikasi di aplikasi dan email |
| `/pengaturan/tampilan` | Tema terang/gelap, tab default beranda |

## 6. Admin (Koordinator melihat sebagian, dibatasi ke jurusannya; lainnya 404)

| URL | Bentuk | Koordinator | Admin |
|---|---|---|---|
| `/admin` | H | Ringkasan jurusan | Ringkasan sekolah |
| `/admin/pengguna` `/admin/pengguna/{id}` | H, aksi m | Pengguna jurusannya | Semua; reset password, nonaktifkan, wewenang |
| `/admin/impor` | H | 404 | Impor bertahap dengan pratinjau |
| `/admin/akademik/jurusan` `/tahun-ajaran` `/kelas` | H, aksi m | Kelas jurusannya | Semua |
| `/admin/akademik/kenaikan-kelas` | H | 404 | Pratinjau, jadwal, eksekusi, batalkan |
| `/admin/peran` | H, aksi m | 404 | Moderator Konten, Koordinator, Admin |
| `/admin/konten` `/admin/tag` | H, aksi m | Konten jurusannya | Semua |
| `/admin/masukan` | H, aksi m | 404 | Semua |
| `/admin/pengaturan` | H | 404 | Batas antrian, batas unggahan |
| `/admin/pengaturan/email` | H | 404 | SMTP: host, port, enkripsi, username, password (terenkripsi, tidak ditampilkan lagi), pengirim, kirim uji, aktif/nonaktif |
| `/admin/audit` | H | Log jurusannya | Semua |
