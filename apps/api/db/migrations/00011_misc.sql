-- +goose Up
-- =====================================================================
-- 10. Masukan, pengaturan, audit, rubrik, warisan v1
-- =====================================================================

CREATE TABLE feedback (
  id                  uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id             uuid REFERENCES users (id) ON DELETE SET NULL,   -- NULL = tamu
  category            text NOT NULL CHECK (category IN ('bug', 'saran', 'lainnya')),
  message             text NOT NULL CHECK (char_length(message) BETWEEN 5 AND 2000),
  attachment_media_id uuid REFERENCES media (id) ON DELETE SET NULL,
  status              text NOT NULL DEFAULT 'baru' CHECK (status IN ('baru', 'dibaca', 'selesai')),
  admin_note          text CHECK (char_length(admin_note) <= 2000),
  handled_by          uuid REFERENCES users (id),
  handled_at          timestamptz,
  created_at          timestamptz NOT NULL DEFAULT now(),
  legacy_v1_id        uuid UNIQUE
);
CREATE INDEX feedback_status ON feedback (status, created_at DESC);

-- Pengaturan aplikasi. Kunci: 'queue.warn_days', 'queue.danger_days', 'upload.image_max_mb', ...
CREATE TABLE settings (
  key         text PRIMARY KEY CHECK (key ~ '^[a-z_]+(\.[a-z_]+)+$'),
  value       jsonb NOT NULL,
  updated_by  uuid REFERENCES users (id),
  updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE audit_logs (
  id           uuid PRIMARY KEY DEFAULT uuidv7(),
  actor_id     uuid REFERENCES users (id) ON DELETE SET NULL,
  action       text NOT NULL CHECK (action ~ '^[a-z_]+\.[a-z_]+$'),   -- 'role.grant', 'work.takedown', ...
  target_type  text,
  target_id    uuid,
  major_id     uuid REFERENCES majors (id),            -- untuk filter log jurusan (koordinator)
  data         jsonb NOT NULL DEFAULT '{}',
  ip           inet,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_created ON audit_logs (created_at DESC);
CREATE INDEX audit_logs_target ON audit_logs (target_type, target_id);
CREATE INDEX audit_logs_major ON audit_logs (major_id, created_at DESC);

-- Metrik penilaian dari v1 (dipakai fase 2 sebagai rubrik default).
CREATE TABLE rubric_metrics (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  name        text NOT NULL CHECK (char_length(name) BETWEEN 2 AND 100),
  description text CHECK (char_length(description) <= 1000),
  position    smallint NOT NULL DEFAULT 0,
  is_active   boolean NOT NULL DEFAULT true,
  legacy_v1_id uuid UNIQUE
);

-- Redirect URL v1 yang tidak bisa diturunkan dari aturan umum (mis. slug yang dinormalisasi).
CREATE TABLE legacy_redirects (
  from_path   text PRIMARY KEY,
  to_path     text NOT NULL,
  created_at  timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE IF EXISTS legacy_redirects;
DROP TABLE IF EXISTS rubric_metrics;
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS settings;
DROP TABLE IF EXISTS feedback;
