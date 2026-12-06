# Design system

> Bagian dari [prd.md](prd.md). Tata letak dan alur mengikuti hi-fi; **warna di dokumen ini yang berlaku**
> (hi-fi masih memakai aksen biru di tab dan tautan; itu diganti hitam-putih saat implementasi).

## 1. Prinsip

- **Hitam-putih.** Warna hanya dipakai untuk makna: sukses, peringatan, bahaya, info. Tidak ada warna dekoratif atau gradien.
- **Inspirasi Twitter/X:** tiga kolom, garis pembatas tipis, tombol pil, tipografi tegas, padat tapi lega.
- **Konten di depan.** Sampul karya adalah satu-satunya bagian yang penuh warna.
- **shadcn/ui sebagai fondasi** (Radix + Tailwind). Komponen dasar boleh dibuat atau diubah sendiri, asal semuanya memakai
  token di bawah dan satu set varian yang sama. Ikon: lucide, tidak pernah emoji.
- **Font: Inter** untuk semua teks.

## 2. Token warna

Ditulis sebagai CSS variable di `:root` dan `.dark`. Komponen hanya memakai token, tidak pernah hex langsung.

### 2.1 Netral

| Token | Terang | Gelap | Dipakai untuk |
|---|---|---|---|
| `--background` | `#FFFFFF` | `#000000` | Latar halaman |
| `--surface` | `#F7F9F9` | `#16181C` | Panel samping, kartu sekunder |
| `--muted` | `#EFF3F4` | `#202327` | Isian pencarian, chip netral, hover |
| `--border` | `#EFF3F4` | `#2F3336` | Garis pembatas |
| `--border-strong` | `#CFD9DE` | `#536471` | Tepi input, tombol sekunder |
| `--foreground` | `#0F1419` | `#E7E9EA` | Teks utama, tab aktif, ikon |
| `--foreground-muted` | `#536471` | `#8B98A5` | Teks sekunder (lolos 4.5:1 di `--background` dan `--surface`) |
| `--primary` | `#0F1419` | `#E7E9EA` | Tombol utama |
| `--primary-foreground` | `#FFFFFF` | `#0F1419` | Teks di tombol utama |
| `--overlay` | `rgba(15,20,25,.45)` | `rgba(91,112,131,.4)` | Latar modal |

### 2.2 Makna

Setiap makna punya warna teks (`-fg`), latar lembut (`-bg`), dan warna solid (`-solid`, untuk tombol atau titik).

| Makna | `-fg` terang | `-bg` terang | `-solid` | `-fg` gelap | `-bg` gelap |
|---|---|---|---|---|---|
| `success` | `#166534` | `#DCFCE7` | `#15803D` | `#4ADE80` | `#052E16` |
| `warning` | `#92400E` | `#FEF3C7` | `#D97706` | `#FBBF24` | `#451A03` |
| `danger` | `#991B1B` | `#FEE2E2` | `#B91C1C` | `#F87171` | `#450A0A` |
| `info` | `#1D4ED8` | `#EFF6FF` | `#2563EB` | `#60A5FA` | `#172554` |

Pemetaan makna yang tetap:

| Hal | Makna |
|---|---|
| Status `tayang`, keputusan setujui | success |
| Status `perlu_revisi`, umur antrian kuning, peringatan konfigurasi | warning |
| Status `ditolak`/`diturunkan`, umur antrian merah, aksi hapus/tolak, error | danger |
| Status `menunggu_review`, revisi karya tayang, info netral penting | info |
| `draf`, `diarsipkan`, umur antrian normal, chip proyek dan tag | netral |
| Badge jumlah notifikasi | `foreground` (hitam), bukan warna |
| Badge jumlah antrian yang punya item lewat batas merah | danger |

## 3. Tipografi (Inter)

| Peran | Ukuran / tebal |
|---|---|
| Judul halaman | 20–24 px / 800 |
| Judul karya di detail | 26–28 px / 800 |
| Judul seksi | 17–20 px / 800 |
| Isi | 15 px / 400 (artikel karya 16–17 px, line-height 1.6) |
| Teks sekunder | 13–14 px / 400–500 |
| Label kecil | 12–13 px / 600 |

Angka di tabel memakai `font-variant-numeric: tabular-nums`.

## 4. Bentuk, jarak, bayangan

- Kelipatan jarak 4 px. Padding kolom 16 px; halaman kerja 20–24 px.
- Radius: tombol dan chip **pil** (999 px); kartu dan modal 16–20 px; input 12 px; sampul 14–16 px.
- Pembatas memakai garis 1 px `--border`, bukan bayangan. Bayangan hanya untuk menu melayang dan tombol bulat (FAB).

## 5. Komponen dasar

| Komponen | Aturan |
|---|---|
| Button | Varian `primary` (solid `--primary`), `secondary` (garis `--border-strong`), `ghost`, `danger` (solid `danger-solid`), `danger-outline`. Ukuran `sm` 32, `md` 40, `lg` 48 px. Selalu pil. |
| IconButton | Bulat, minimal 36 px (44 px di HP), wajib `aria-label`. |
| Badge | Pil 22–24 px, varian netral + 4 makna. Dipakai untuk status dan umur. |
| Tabs | Garis bawah 4 px `--foreground` di tab aktif; teks aktif 700, lainnya `--foreground-muted`. |
| Avatar | Bulat; tanpa foto tampil inisial di atas warna lembut yang ditentukan dari id pengguna. |
| Input, Textarea, Select | Tinggi 44 px, tepi `--border-strong`, fokus garis 2 px `--foreground`. Label selalu terlihat. |
| Switch, Checkbox, Radio | Warna aktif `--foreground`. |
| ResponsiveDialog | Dialog di desktop, bottom sheet di HP (≤ 640 px). Satu komponen untuk semua modal. |
| AlertDialog | Untuk aksi berbahaya; tombol utama `danger`. |
| Menu | Popover dengan item 44 px. |
| Toast | sonner; posisi bawah tengah. |
| EmptyState, Skeleton | Wajib di setiap daftar. |
| PostCard | Kartu karya di feed: avatar, nama, @username, kelas, waktu, chip proyek, kartu sampul + judul + ringkasan, baris aksi. |
| QueueItem | Nomor urut, sampul kecil, judul, jenis (baru/revisi), asal, badge umur, tombol Review. |

## 6. Tata letak

- Desktop ≥ 1280 px: navigasi kiri 275 px · konten 600 px · panel kanan 350–390 px, keseluruhan rata tengah maks. 1265 px.
- 1024–1279 px: panel kanan disembunyikan atau turun ke bawah; navigasi kiri jadi ikon saja.
- < 768 px: navigasi bawah + FAB + menu samping; modal menjadi bottom sheet; tabel admin bisa digulir horizontal.
- Halaman kerja (editor, review, editor template) tanpa panel kanan, memakai lebar penuh dengan kolom pendukung di samping.

## 7. Gambar

| Jenis | Rasio |
|---|---|
| Foto profil | 1:1 |
| Banner profil | 3:1 |
| Sampul karya | 4:3 di grid, 16:9 di feed dan detail (dipotong dari gambar asli yang sama) |
| Gambar dalam block | Rasio asli, lebar mengikuti kolom |

Semua gambar punya teks alternatif; placeholder memakai warna rata-rata gambar (blurhash) agar tidak ada lompatan tata letak.

## 8. Aksesibilitas

WCAG 2.1 AA: kontras teks ≥ 4.5:1 (semua token di atas sudah memenuhi di latarnya), fokus selalu terlihat,
semua aksi bisa dengan keyboard, target sentuh ≥ 44 px di HP, tidak ada makna yang hanya dibedakan lewat warna
(badge selalu berisi teks).
