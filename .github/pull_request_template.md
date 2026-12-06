## Ringkasan

<!-- Apa yang berubah dan kenapa, 1–3 kalimat. -->

Roadmap: <!-- mis. M1-03 -->
Bertumpuk di atas: <!-- PR lain bila stacked, atau "tidak ada" -->

## Checklist (docs/roadmap.md §1)

- [ ] Hanya mengerjakan item di atas; tidak ada perubahan di luar cakupan
- [ ] Kontrak OpenAPI diubah dulu dan kode hasil generate ikut di-commit (bila menyentuh API)
- [ ] Migrasi bisa di-rollback; `docs/schema.sql` dan `docs/database.md` ikut diperbarui (bila menyentuh skema)
- [ ] Test domain/integrasi untuk alur utama
- [ ] Test akses langsung tanpa izin untuk setiap aturan akses baru
- [ ] UI: token design system, terang dan gelap, lebar 360 px, keyboard (bila menyentuh web)
- [ ] Teks UI dan pesan error berbahasa Indonesia
- [ ] Aksi pengelola masuk `audit_logs` (bila ada)
- [ ] Dokumen di `docs/` diperbarui bila perilaku berubah
- [ ] Tidak ada secret, `.env`, data pribadi asli, atau file hasil build

## Pemeriksaan yang dijalankan

<!-- Perintah dan hasilnya, mis. `make check` hijau. -->
