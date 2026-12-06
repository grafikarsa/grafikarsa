-- +goose Up
-- =====================================================================
-- 4. Media
-- =====================================================================

-- File asli selalu di bucket privat. Turunan (varian) untuk karya tayang disalin ke bucket publik.
CREATE TABLE media (
  id                uuid PRIMARY KEY DEFAULT uuidv7(),
  owner_id          uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  purpose           text NOT NULL CHECK (purpose IN (
                      'avatar', 'banner', 'work_cover', 'work_block', 'group_avatar', 'group_banner', 'feedback')),
  kind              text NOT NULL CHECK (kind IN ('image', 'pdf', 'doc', 'ppt')),
  mime_type         text NOT NULL,                     -- hasil deteksi isi, bukan dari klien
  size_bytes        bigint NOT NULL CHECK (size_bytes > 0),
  sha256            bytea NOT NULL,
  original_filename text CHECK (char_length(original_filename) <= 255),
  storage_key       text NOT NULL UNIQUE,              -- kunci di bucket privat
  status            text NOT NULL DEFAULT 'diunggah'
                    CHECK (status IN ('diunggah', 'diproses', 'siap', 'gagal', 'dikarantina')),
  width             integer,
  height            integer,
  blurhash          text,
  dominant_color    text CHECK (dominant_color ~ '^#[0-9A-F]{6}$'),
  page_count        integer,                           -- PDF
  is_public         boolean NOT NULL DEFAULT false,    -- varian sudah disalin ke bucket publik
  failure_reason    text,
  created_at        timestamptz NOT NULL DEFAULT now(),
  processed_at      timestamptz,
  legacy_v1_key     text UNIQUE                        -- kunci objek MinIO v1
);
CREATE INDEX media_owner ON media (owner_id, created_at DESC);
CREATE INDEX media_status ON media (status) WHERE status IN ('diunggah', 'diproses');

CREATE TABLE media_variants (
  media_id    uuid NOT NULL REFERENCES media (id) ON DELETE CASCADE,
  name        text NOT NULL CHECK (name IN ('thumb', 'sm', 'md', 'lg', 'xl', 'cover_4x3', 'cover_16x9', 'pdf_preview')),
  format      text NOT NULL CHECK (format IN ('avif', 'webp', 'jpeg', 'png')),
  width       integer NOT NULL,
  height      integer NOT NULL,
  size_bytes  bigint NOT NULL,
  storage_key text NOT NULL,                           -- kunci di bucket privat
  public_key  text,                                    -- kunci di bucket publik bila sudah dipublikasikan
  PRIMARY KEY (media_id, name, format)
);

ALTER TABLE users  ADD CONSTRAINT users_avatar_media_id_fkey FOREIGN KEY (avatar_media_id) REFERENCES media (id) ON DELETE SET NULL;
ALTER TABLE users  ADD CONSTRAINT users_banner_media_id_fkey FOREIGN KEY (banner_media_id) REFERENCES media (id) ON DELETE SET NULL;
ALTER TABLE majors ADD CONSTRAINT majors_avatar_media_id_fkey FOREIGN KEY (avatar_media_id) REFERENCES media (id) ON DELETE SET NULL;
ALTER TABLE majors ADD CONSTRAINT majors_banner_media_id_fkey FOREIGN KEY (banner_media_id) REFERENCES media (id) ON DELETE SET NULL;
ALTER TABLE classes ADD CONSTRAINT classes_avatar_media_id_fkey FOREIGN KEY (avatar_media_id) REFERENCES media (id) ON DELETE SET NULL;
ALTER TABLE classes ADD CONSTRAINT classes_banner_media_id_fkey FOREIGN KEY (banner_media_id) REFERENCES media (id) ON DELETE SET NULL;

-- +goose Down
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_avatar_media_id_fkey;
ALTER TABLE users DROP CONSTRAINT IF EXISTS users_banner_media_id_fkey;
ALTER TABLE majors DROP CONSTRAINT IF EXISTS majors_avatar_media_id_fkey;
ALTER TABLE majors DROP CONSTRAINT IF EXISTS majors_banner_media_id_fkey;
ALTER TABLE classes DROP CONSTRAINT IF EXISTS classes_avatar_media_id_fkey;
ALTER TABLE classes DROP CONSTRAINT IF EXISTS classes_banner_media_id_fkey;
DROP TABLE IF EXISTS media_variants;
DROP TABLE IF EXISTS media;
