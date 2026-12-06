# Dokumen Grafikarsa (rebuild)

Branch `next` berisi rebuild Grafikarsa dari nol. Produksi masih memakai v1 di branch `main`.

Agent dan kontributor: baca [`AGENTS.md`](../AGENTS.md) dulu. Prosedur langkah demi langkah ada di skill [`.agents/skills/`](../.agents/skills/).

| Dokumen | Isi |
|---|---|
| [prd.md](prd.md) | Tujuan, role dan wewenang, fitur fase 1, siklus karya, moderasi, aturan akses |
| [routes.md](routes.md) | URL tiap halaman, bentuk (halaman/modal), dan perbedaan tampilan per role |
| [design-system.md](design-system.md) | Hitam-putih + warna makna, Inter, shadcn, komponen dasar, tata letak |
| [architecture.md](architecture.md) | Tech stack, satu domain, keamanan, unggahan, alur kerja branch |
| [database.md](database.md) · [schema.sql](schema.sql) | Konvensi, peta tabel, versi karya, antrian review, seed |
| [api.md](api.md) | Konvensi API, kode error, rencana endpoint fase 1 (kontrak di `packages/contracts/openapi.yaml`) |
| [roadmap.md](roadmap.md) | Milestone M0–M8 per PR kecil, ketergantungan, definisi selesai |
| [decisions.md](decisions.md) | Catatan keputusan beserta alasannya |
| [migration-v1.md](migration-v1.md) | Pemetaan data v1 tanpa kehilangan data, login lama, redirect |

Hi-fi (tata letak dan alur): https://claude.ai/artifact/VVABP476ZyhfhXdm8xjcvx

Riwayat percobaan sebelumnya disimpan sebagai tag `archive/*` (misalnya `archive/v2`, `archive/revamp-rebuild`).
Dokumen di sini yang berlaku; dokumen di tag arsip tidak dipakai lagi.
