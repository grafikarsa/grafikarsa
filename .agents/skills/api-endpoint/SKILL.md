---
name: api-endpoint
description: Langkah menambah atau mengubah endpoint API Go Grafikarsa secara contract-first — OpenAPI, generate, migrasi, sqlc, domain, handler tipis, test (termasuk test akses tanpa izin), dan klien web. Pakai setiap kali menyentuh API.
---

# Menambah atau mengubah endpoint

Lokasi mengikuti `docs/architecture.md` §10 (ditetapkan di M0):

| Bagian | Lokasi |
|---|---|
| Kontrak | `packages/contracts/openapi.yaml` |
| Kode server hasil generate | `apps/api/internal/http/apigen/` |
| Handler | `apps/api/internal/http/api/<domain>.go` |
| Logika | `apps/api/internal/domain/<domain>/` |
| Query | `apps/api/db/queries/<domain>.sql` → hasil sqlc di `apps/api/internal/store/` |
| Migrasi | `apps/api/db/migrations/` |
| Klien web hasil generate | `apps/web/lib/api/gen/` |

## Langkah

1. **Kontrak.** Tambah/ubah path dan schema di `openapi.yaml` sesuai `docs/api.md`:
   - `operationId` camelCase diawali metode (`getUsers`, `postAuthLogin`).
   - Field JSON camelCase. Semua error memakai `$ref: '#/components/responses/Problem'`.
   - Cantumkan semua status yang mungkin (401, 403, 404, 409, 422, 429).
   - Daftar pakai paginasi kursor (`limit`, `cursor` → `items`, `nextCursor`).
   - Sumber daya yang punya aksi bersyarat menyertakan objek `viewer` berisi flag izin.
   - Endpoint publik diberi `security: []`.
2. `make generate`, lalu commit hasil generate terpisah.
3. **Skema** (bila perlu): ikuti skill `db-migration`.
4. **Query**: tulis di `db/queries/<domain>.sql`. Filter cakupan jurusan di `WHERE`, bukan di Go. `make generate`.
5. **Domain**: service menerima `context.Context`, memvalidasi input (panjang, format), menjalankan aturan bisnis,
   dan mengembalikan error domain yang dipetakan ke `code` di `docs/api.md`. Banyak tulis = satu transaksi; job River
   di-insert di transaksi yang sama. Domain tidak mengimpor paket HTTP.
6. **Handler**: tipis. Ambil penonton dari context, panggil service, petakan hasil ke tipe hasil generate. Tidak ada SQL
   dan tidak ada aturan bisnis di handler.
7. **Otorisasi**: ikuti skill `access-control`. Tidak berwenang melihat = 404.
8. **Test**:
   - Unit test untuk logika murni.
   - Test integrasi dengan PostgreSQL sungguhan (helper `testutil`): alur sukses, validasi gagal, dan konflik.
   - **Wajib**: test yang memanggil endpoint langsung sebagai tamu, sebagai pengguna tanpa wewenang, dan sebagai
     pengguna dengan cakupan jurusan lain — semuanya harus ditolak sesuai aturan.
9. **Audit**: aksi pengelola (admin, koordinator, moderator) menulis `audit_logs` di transaksi yang sama.
10. **Web**: `make generate` memperbarui klien; pakai klien itu, jangan `fetch` manual ke `/api`.
11. Perbarui `docs/api.md` bila konvensi atau daftar endpoint berubah.

## Kesalahan yang sering terjadi

- Mengembalikan 403 untuk sumber daya yang tidak boleh dilihat (harus 404).
- Mengirim NIS/NIP atau email yang disembunyikan ke penonton lain.
- Lupa `lockVersion` pada endpoint simpan draf (harus 409 `STALE_VERSION` bila usang).
- Menghitung aturan akses di web alih-alih mengirim flag `viewer` dari API.
- Pesan error teknis berbahasa Inggris di `title` (harus kalimat Indonesia yang ramah).
