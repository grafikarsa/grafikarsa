-- Alasan penolakan baku. Label dan urutan mengikuti keputusan produk.
INSERT INTO rejection_reasons (code, label, applies_to, position) VALUES
  ('hak_cipta', 'Melanggar hak cipta atau memakai karya orang lain tanpa izin', 'keduanya', 1),
  ('tidak_pantas', 'Konten tidak pantas', 'keduanya', 2),
  ('data_pribadi', 'Memuat data pribadi orang lain', 'keduanya', 3),
  ('spam', 'Spam atau bukan karya', 'keduanya', 4),
  ('bukan_karya_sendiri', 'Bukan karya milik pengirim', 'karya', 5),
  ('menyesatkan', 'Informasi palsu atau menyesatkan', 'laporan', 6),
  ('lainnya', 'Alasan lain (lihat catatan)', 'keduanya', 7)
ON CONFLICT (code) DO UPDATE
SET label = EXCLUDED.label,
    applies_to = EXCLUDED.applies_to,
    position = EXCLUDED.position;
