-- Jurusan bawaan sekolah. Aman dijalankan berulang.
INSERT INTO majors (code, name) VALUES
  ('ani', 'Animasi'),
  ('dkv', 'Desain Komunikasi Visual'),
  ('ph', 'Perhotelan'),
  ('rpl', 'Rekayasa Perangkat Lunak'),
  ('tg', 'Teknik Grafika'),
  ('tkj', 'Teknik Komputer dan Jaringan'),
  ('tl', 'Teknik Logistik'),
  ('tm', 'Teknik Mekatronika')
ON CONFLICT (code) DO NOTHING;
