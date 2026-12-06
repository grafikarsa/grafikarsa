-- +goose Up
-- Kunci pengaturan boleh memakai angka di segmennya, mis. username.max_changes_per_30d.
ALTER TABLE settings DROP CONSTRAINT settings_key_check;
ALTER TABLE settings ADD CONSTRAINT settings_key_check CHECK (key ~ '^[a-z_]+(\.[a-z0-9_]+)+$');

-- +goose Down
-- Kunci yang memakai angka tidak muat di constraint lama, jadi hapus dulu
-- agar rollback bisa diterapkan. Jalankan `make seed` lagi setelah migrasi ulang.
DELETE FROM settings WHERE key !~ '^[a-z_]+(\.[a-z_]+)+$';
ALTER TABLE settings DROP CONSTRAINT settings_key_check;
ALTER TABLE settings ADD CONSTRAINT settings_key_check CHECK (key ~ '^[a-z_]+(\.[a-z_]+)+$');
