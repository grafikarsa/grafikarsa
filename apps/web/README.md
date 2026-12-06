# Web

Aplikasi web Grafikarsa (Next.js App Router). Dibuat pada M0-08.

## Menjalankan

Dari root repo:

```sh
pnpm install
make web-dev
```

Web berjalan di <http://localhost:3020>. Saat development, request `/api/*`
diteruskan ke API lokal di `http://localhost:8091`; di produksi web dan API
berada di origin yang sama.

Perintah lain dari root repo:

```sh
pnpm --filter web lint
pnpm --filter web typecheck
pnpm --filter web build
```

## Klien API

Klien di `lib/api/gen` dihasilkan dari `packages/contracts/openapi.yaml` dengan
orval. Jangan mengedit file hasil generate dengan tangan. Setelah kontrak
berubah, jalankan:

```sh
pnpm --filter web api:generate
```

## Komponen dasar

Komponen shadcn/ui yang disesuaikan dengan token design system dibuat di
`components/ui` pada M0-09. Sebelum itu, halaman ini hanya memakai token warna
dan komponen contoh untuk memastikan tema terang/gelap berjalan.

Warna hanya lewat token di `app/globals.css` (lihat `docs/design-system.md`);
jangan memakai hex langsung di komponen.

Halaman pengembangan: `/dev/komponen`, `/dev/token`, `/dev/navigasi` (hanya saat pengembangan).
