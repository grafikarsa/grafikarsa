-- +goose Up
-- =====================================================================
-- 8. Sosial
-- =====================================================================

CREATE TABLE follows (
  follower_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  followee_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  created_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (follower_id, followee_id),
  CHECK (follower_id <> followee_id)
);
CREATE INDEX follows_followee ON follows (followee_id, created_at DESC);

CREATE TABLE appreciations (
  user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  work_id     uuid NOT NULL REFERENCES works (id) ON DELETE CASCADE,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, work_id)
);
CREATE INDEX appreciations_work ON appreciations (work_id, created_at DESC);

CREATE TABLE saved_works (
  user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  work_id     uuid NOT NULL REFERENCES works (id) ON DELETE CASCADE,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, work_id)
);

-- Komentar teks biasa (tanpa HTML). Balasan satu tingkat: parent selalu komentar akar.
CREATE TABLE comments (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  work_id     uuid NOT NULL REFERENCES works (id) ON DELETE CASCADE,
  author_id   uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  parent_id   uuid REFERENCES comments (id) ON DELETE CASCADE,
  body        text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 2000),
  edited_at   timestamptz,
  hidden_at   timestamptz,                             -- disembunyikan moderator lewat laporan
  hidden_by   uuid REFERENCES users (id),
  deleted_at  timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now(),
  legacy_v1_id uuid UNIQUE
);
CREATE INDEX comments_work ON comments (work_id, created_at) WHERE deleted_at IS NULL;
CREATE INDEX comments_parent ON comments (parent_id);

-- Tayangan unik per penonton per hari (penonton = hash user id atau hash sesi anonim).
CREATE TABLE work_views (
  work_id     uuid NOT NULL REFERENCES works (id) ON DELETE CASCADE,
  viewer_key  bytea NOT NULL,
  day         date NOT NULL,
  PRIMARY KEY (work_id, day, viewer_key)
);

-- Penghitung untuk daftar dan urutan "populer". Diperbarui job, bukan di request.
CREATE TABLE work_stats (
  work_id              uuid PRIMARY KEY REFERENCES works (id) ON DELETE CASCADE,
  views                integer NOT NULL DEFAULT 0,
  appreciations        integer NOT NULL DEFAULT 0,
  comments             integer NOT NULL DEFAULT 0,
  appreciations_7d     integer NOT NULL DEFAULT 0,
  appreciations_30d    integer NOT NULL DEFAULT 0,
  updated_at           timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX work_stats_popular_7d ON work_stats (appreciations_7d DESC);
CREATE INDEX work_stats_popular_30d ON work_stats (appreciations_30d DESC);
CREATE INDEX work_stats_popular_all ON work_stats (appreciations DESC);

-- +goose Down
DROP TABLE IF EXISTS work_stats;
DROP TABLE IF EXISTS work_views;
DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS saved_works;
DROP TABLE IF EXISTS appreciations;
DROP TABLE IF EXISTS follows;
