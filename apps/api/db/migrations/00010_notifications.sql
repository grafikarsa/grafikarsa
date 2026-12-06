-- +goose Up
-- =====================================================================
-- 9. Notifikasi dan email
-- =====================================================================

CREATE TABLE notifications (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  type        text NOT NULL CHECK (type IN (
                'pengikut_baru', 'apresiasi', 'komentar', 'balasan_komentar',
                'karya_disetujui', 'karya_perlu_revisi', 'karya_ditolak', 'karya_diturunkan',
                'review_masuk', 'antrian_lewat_batas', 'tenggat_proyek', 'masukan_diperbarui')),
  actor_id    uuid REFERENCES users (id) ON DELETE SET NULL,
  work_id     uuid REFERENCES works (id) ON DELETE CASCADE,
  project_id  uuid REFERENCES projects (id) ON DELETE CASCADE,
  comment_id  uuid REFERENCES comments (id) ON DELETE CASCADE,
  data        jsonb NOT NULL DEFAULT '{}',
  read_at     timestamptz,
  emailed_at  timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now(),
  legacy_v1_id uuid UNIQUE
);
CREATE INDEX notifications_user ON notifications (user_id, created_at DESC);
CREATE INDEX notifications_unread ON notifications (user_id) WHERE read_at IS NULL;

CREATE TABLE notification_preferences (
  user_id   uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  type      text NOT NULL,
  in_app    boolean NOT NULL DEFAULT true,
  email     boolean NOT NULL DEFAULT false,
  PRIMARY KEY (user_id, type)
);

-- Konfigurasi SMTP (satu baris). Password terenkripsi dengan kunci dari environment, tidak pernah dikirim ke klien.
CREATE TABLE smtp_config (
  id                  boolean PRIMARY KEY DEFAULT true CHECK (id),
  enabled             boolean NOT NULL DEFAULT false,
  host                text,
  port                integer CHECK (port BETWEEN 1 AND 65535),
  encryption          text NOT NULL DEFAULT 'starttls' CHECK (encryption IN ('starttls', 'tls', 'none')),
  username            text,
  password_ciphertext bytea,
  from_name           text CHECK (char_length(from_name) <= 100),
  from_address        text,
  last_test_at        timestamptz,
  last_test_ok        boolean,
  updated_by          uuid REFERENCES users (id),
  updated_at          timestamptz NOT NULL DEFAULT now(),
  CHECK (NOT enabled OR (host IS NOT NULL AND port IS NOT NULL AND from_address IS NOT NULL))
);

-- +goose Down
DROP TABLE IF EXISTS smtp_config;
DROP TABLE IF EXISTS notification_preferences;
DROP TABLE IF EXISTS notifications;
