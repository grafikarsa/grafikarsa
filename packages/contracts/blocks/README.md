# Skema block karya

JSON Schema (draft 2020-12) untuk isi karya. Dipakai API Go dan web untuk memvalidasi data yang sama.

| File | Untuk |
|---|---|
| `body.schema.json` | `work_versions.body`: `{ "blocks": [ { "id", "type", "data" } ] }`, maksimal 100 block |
| `template-slots.schema.json` | `template_versions.slots`: daftar bagian template |
| `types/*.schema.json` | `data` per jenis block |

| Jenis | `data` | Catatan |
|---|---|---|
| `text` | `{ doc }` subset TipTap | Node: paragraf, heading 2–3, daftar, kutipan, kode. Mark: tebal, miring, kode, tautan (`https`, `http`, `mailto` saja). **Tidak ada HTML.** |
| `image` | `{ mediaId, alt, caption? }` | Gambar diunggah lewat API |
| `youtube` | `{ videoId, title? }` | Hanya ID 11 karakter; URL embed dibentuk renderer |
| `pdf`, `doc` | `{ mediaId, title? }` | Pratinjau + unduh |
| `ppt` | `{ source: "upload", mediaId }` atau `{ source: "google_slides", url }` | |
| `figma` | `{ url, title? }` | Hanya `figma.com` |
| `canva` | `{ url, title? }` | Hanya `canva.com/design/…` dan `canva.link` |
| `button` | `{ label, url }` | Tautan ke situs luar, dibuka dengan `rel="noopener noreferrer nofollow ugc"` |
| `table` | `{ headers, rows }` | Teks biasa per sel, maks. 10 kolom × 100 baris |

Setiap block punya `id` stabil yang dibuat klien. ID ini dipakai untuk catatan reviewer per block dan perbandingan revisi.

Aturan yang tidak bisa dinyatakan di JSON Schema dicek di service: jumlah sel tabel sama dengan jumlah header, `mediaId`
milik pemilik karya dan berstatus `siap`, serta jenis media sesuai jenis block.

Cek manual:

```sh
npx ajv-cli@5.0.0 validate --spec=draft2020 --strict=false \
  -s packages/contracts/blocks/body.schema.json -r "packages/contracts/blocks/types/*.json" \
  -d packages/contracts/blocks/examples/body.valid.json
```
