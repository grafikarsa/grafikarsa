-- Pengaturan bawaan. Nilai yang sudah diubah admin tidak ditimpa.
INSERT INTO settings (key, value) VALUES
  ('queue.warn_days', '3'::jsonb),
  ('queue.danger_days', '7'::jsonb),
  ('queue.open_expiry_minutes', '30'::jsonb),
  ('upload.image_max_mb', '10'::jsonb),
  ('upload.document_max_mb', '20'::jsonb),
  ('upload.avatar_max_mb', '2'::jsonb),
  ('upload.daily_quota_mb', '200'::jsonb),
  ('username.max_changes_per_30d', '2'::jsonb),
  ('promotion.rollback_days', '14'::jsonb),
  ('work.restore_days', '30'::jsonb)
ON CONFLICT (key) DO NOTHING;
