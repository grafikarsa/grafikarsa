# Catatan keputusan

Keputusan yang sudah diambil pemilik proyek beserta alasannya. Agent **tidak** memperdebatkan ulang keputusan di sini;
bila menurutmu ada yang perlu diubah, tulis usulan di laporan. Keputusan baru ditambahkan di bawah dengan nomor berikutnya
dan hanya lewat persetujuan pemilik proyek.

| No | Tanggal | Keputusan | Alasan |
|---|---|---|---|
| K-01 | 2026-12-06 | Rebuild dari nol di branch `next`; `main` tetap v1 sampai go-live, lalu `next` di-merge ke `main` lewat PR | v1 sulit dirawat dan punya celah serius, tetapi masih melayani produksi |
| K-02 | 2026-12-06 | Semua data v1 yang diisi pengguna wajib ikut pindah; login lama (termasuk lewat email) tetap jalan | Pengguna tidak boleh kehilangan karya, profil, atau akses |
| K-03 | 2026-12-06 | Stack: Go + PostgreSQL + Next.js + RustFS; tanpa Valkey/Redis di awal | Server sekolah kecil (4 GB, dipakai bersama); Postgres cukup untuk sesi, batas, dan antrian job |
| K-04 | 2026-12-06 | Satu domain `grafikarsa.com` (`/`, `/api`, `/media`); hanya Caddy yang membuka port | Sederhana dipasang di server sekolah; layanan lain tidak terpapar |
| K-05 | 2026-12-06 | Katalog karya bebas; karya bisa ditautkan ke **Proyek** dan memakai **Template**. Istilah "series" dan "tugas" tidak dipakai | Data v1: sebagian besar karya berasal dari proyek sekolah (PJBL) |
| K-06 | 2026-12-06 | Semua karya, termasuk revisi karya tayang, selalu direview; antrian FIFO dengan peringatan umur | Platform sekolah harus aman; v1 punya celah edit setelah tayang |
| K-07 | 2026-12-06 | Karya bebas direview Moderator Konten dan koordinator jurusan; karya proyek oleh pengelola proyek; admin cadangan | Antrian v1 macet karena hanya 1–2 moderator aktif |
| K-08 | 2026-12-06 | Semua akun punya kemampuan dasar yang sama; role hanya menambah menu. Profil siswa/alumni selalu publik, akun lain boleh disembunyikan (default tersembunyi) | Guru dan staf tidak harus tampil publik; siswa adalah pusat katalog |
| K-09 | 2026-12-06 | Wewenang baru "Moderator Konten" (bisa dipegang siswa); GRAFIKARSA DEV v1 → Admin | Memetakan 13 pemegang special role v1 |
| K-10 | 2026-12-06 | Email opsional lewat SMTP yang diatur admin di aplikasi; tanpa SMTP semua fitur tetap jalan | Sekolah belum punya layanan email pasti |
| K-11 | 2026-12-06 | Desain terinspirasi Twitter/X; shadcn/ui dengan komponen dasar boleh dibuat sendiri; Inter; hitam-putih, warna hanya untuk makna | Pilihan pemilik proyek |
| K-12 | 2026-12-06 | Aksi singkat dan daftar kecil = modal (bottom sheet di HP); halaman penuh hanya untuk tempat kerja panjang | Pilihan pemilik proyek |
| K-13 | 2026-12-06 | URL karya `/@username/karya/{slug}` (blog nanti `/@username/blog/{slug}`) | Pilihan pemilik proyek; siap untuk blog di fase 2 |
| K-14 | 2026-12-06 | Blog ditunda ke fase 2; AI ideas, changelog, dan feed "smart" tidak dibuat | Tidak terpakai di v1 atau belum prioritas |
| K-15 | 2026-12-06 | Image di GHCR organisasi `grafikarsa`, publik; deploy hanya manual dan terkunci sampai go-live | Repo publik dan paket gratis; produksi v1 harus aman |
| K-16 | 2026-12-06 | Unggahan selalu lewat API (tanpa presigned URL); file pengguna diproses ulang dan tidak pernah tampil sebagai HTML | Menutup celah unggahan v1 |
| K-17 | 2026-12-06 | Tidak ada banding atas penolakan; tanda "sedang dibuka" 30 menit; username maks. 2× ganti per 30 hari; kenaikan kelas bisa dibatalkan 14 hari; karya alumni tayang tanpa batas | Jawaban pemilik proyek atas pertanyaan terbuka PRD |
| K-18 | 2026-12-06 | Hotfix keamanan v1 tidak dikerjakan dulu | Keputusan pemilik proyek |
| K-19 | 2026-12-06 | Skill agent disimpan di `.agents/skills/` (dibaca OpenCode dan Codex); `.claude/skills` adalah tautan ke folder yang sama | Satu sumber prosedur untuk semua agent |
