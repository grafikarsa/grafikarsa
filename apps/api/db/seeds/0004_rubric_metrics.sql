-- Metrik rubrik default. Tabel tidak punya kunci unik selain id, jadi sisipkan
-- hanya bila belum ada baris dengan nama yang sama.
INSERT INTO rubric_metrics (name, description, position)
SELECT v.name, v.description, v.position
FROM (VALUES
  ('Kreativitas', 'Tingkat orisinalitas dan inovasi dalam karya', 1),
  ('Kualitas Teknis', 'Kualitas eksekusi teknis dan penguasaan tools', 2),
  ('Estetika Visual', 'Keindahan visual dan komposisi desain', 3),
  ('Kelengkapan', 'Kelengkapan dokumentasi dan penjelasan karya', 4),
  ('Relevansi', 'Kesesuaian dengan tujuan dan target audience', 5)
) AS v (name, description, position)
WHERE NOT EXISTS (
  SELECT 1 FROM rubric_metrics m WHERE m.name = v.name
);
