---
name: web-ui
description: Cara membuat halaman dan komponen web Next.js Grafikarsa — routing dan bentuk tampilan (halaman, modal ber-URL, bottom sheet), conditional rendering dari flag API, design system hitam-putih dengan Inter dan shadcn, aksesibilitas, dan teks Indonesia. Pakai setiap kali menyentuh apps/web.
---

# Halaman dan komponen web

Sumber: `docs/routes.md` (URL, bentuk, perbedaan per role), `docs/design-system.md` (token, komponen), hi-fi di `docs/README.md`.

## 1. Tentukan bentuknya dulu

| Bentuk | Kapan | Cara |
|---|---|---|
| Halaman (H) | Pengguna lama bekerja/membaca di situ | Route biasa di `app/` |
| Modal ber-URL (M) | Daftar/isi pendek yang bisa dibagikan (pengikut, pencarian, notifikasi) | Intercepting route + parallel route `@modal`; buka langsung = halaman |
| Modal (m) | Aksi singkat, form pendek, konfirmasi | `ResponsiveDialog` (dialog di desktop, bottom sheet ≤ 640 px); aksi berbahaya = `AlertDialog` |

Kolom "Bentuk" di `docs/routes.md` wajib diikuti.

## 2. Data dan conditional rendering

1. Data hanya lewat klien hasil generate (`lib/api/gen`). Tidak ada `fetch('/api/...')` manual.
2. Sesi dibaca di server component. Penjaga di layout:
   - halaman wajib masuk → `requireViewer()` (tamu diarahkan ke `/masuk?next=…`);
   - halaman pengelola → `requirePermission(<capability>)` → tidak berwenang = `notFound()`.
3. Tampil/sembunyi tombol hanya dari `viewer.*` dan `capabilities` yang dikirim API. **Jangan menghitung ulang aturan akses.**
4. Halaman publik dirender sama untuk semua dan bisa di-cache. Bagian khusus penonton (apresiasi, toolbar pemilik,
   tombol review) dimuat di komponen klien kecil.
5. Aturan tombol: disembunyikan bila tidak akan pernah bisa; dinonaktifkan + alasan bila sementara; untuk tamu tetap
   tampil dan membuka ajakan masuk.
6. Setiap daftar punya keadaan kosong (EmptyState), memuat (Skeleton), dan gagal (pesan + coba lagi).

## 3. Tampilan

- Komponen dari `components/ui` (shadcn yang sudah disesuaikan). Komponen baru dibuat di sana dengan varian yang sama.
- Warna hanya lewat token (`bg-background`, `text-foreground-muted`, `bg-danger-bg text-danger-fg`, …). **Tidak ada hex di komponen.**
- Hitam-putih; warna hanya untuk makna (pemetaan status di `docs/design-system.md` §2.2). Tombol utama hitam, berbentuk pil.
- Inter untuk semua teks, ikon lucide, tidak ada emoji.
- Tata letak tiga kolom di desktop, navigasi bawah + FAB di HP (`docs/design-system.md` §6).
- Gambar selalu lewat komponen gambar proyek (varian, blurhash, rasio tetap) dengan `alt`.

## 4. Konten pengguna

- Teks karya dirender dari JSON block oleh renderer proyek. **Tidak pernah `dangerouslySetInnerHTML`** untuk konten pengguna.
- Tautan keluar: `target="_blank" rel="noopener noreferrer nofollow ugc"`.
- Embed dibentuk dari ID/URL yang lolos skema (`packages/contracts/blocks`), bukan HTML dari pengguna.

## 5. Teks dan aksesibilitas

- Semua teks UI bahasa Indonesia, ramah, tanpa istilah teknis. Pesan error API ditampilkan dari `title`.
- Label terlihat untuk setiap input; `aria-label` untuk tombol ikon; fokus selalu terlihat; urutan Tab masuk akal.
- Target sentuh ≥ 44 px di HP; kontras ≥ 4.5:1 (token sudah memenuhi bila dipakai di latar yang benar).
- Cek di terang dan gelap, lebar 360 px dan 1280 px.
