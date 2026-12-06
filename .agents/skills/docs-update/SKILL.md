---
name: docs-update
description: Kapan dan bagaimana memperbarui dokumen di docs/ Grafikarsa supaya tetap menjadi sumber kebenaran — dokumen mana untuk perubahan apa, menjaga tautan dan indeks, dan cara mengusulkan perubahan keputusan produk. Pakai bila perubahan kode mengubah perilaku, skema, API, URL, atau tampilan.
---

# Memperbarui dokumen

## Dokumen mana

| Yang berubah | Perbarui |
|---|---|
| Perilaku produk, aturan bisnis | Jangan ubah `docs/prd.md` sendiri — tulis usulan di laporan |
| Keputusan baru dari pemilik proyek | Tambah baris di `docs/decisions.md` (hanya bila tugas menyebut keputusannya) |
| Tabel, kolom, constraint, indeks | `docs/schema.sql` + `docs/database.md` |
| Endpoint, kode error, konvensi API | `packages/contracts/openapi.yaml` + `docs/api.md` |
| URL halaman, bentuk tampilan, perbedaan per role | `docs/routes.md` |
| Token, komponen dasar, tata letak | `docs/design-system.md` |
| Stack, infrastruktur, CI/CD | `docs/architecture.md` |
| Pemetaan data v1 | `docs/migration-v1.md` |
| Status atau pecahan pekerjaan | `docs/roadmap.md` |
| Prosedur kerja agent | `AGENTS.md` atau skill di `.agents/skills/` |

## Aturan

- Dokumen diperbarui **di PR yang sama** dengan perubahan kodenya, di commit `docs(...)` tersendiri.
- Bahasa Indonesia, kalimat lengkap, tabel bila membandingkan. Nama identifier tetap seperti di kode.
- Dokumen baru wajib ditautkan di `docs/README.md`.
- Jangan menyalin isi antar dokumen; tautkan ke bagian yang sudah ada.
- Angka dari data produksi ditulis beserta tanggal pengambilannya.
- Tidak ada data pribadi asli, secret, alamat server, atau kredensial di dokumen.
