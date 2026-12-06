-- +goose Up
-- =====================================================================
-- 6. Karya
-- =====================================================================

-- Satu baris per karya. Status publik karya ada di sini; isi ada di work_versions.
CREATE TABLE works (
  id                   uuid PRIMARY KEY DEFAULT uuidv7(),
  owner_id             uuid NOT NULL REFERENCES users (id) ON DELETE RESTRICT,
  slug                 text NOT NULL CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) <= 160),
  status               text NOT NULL DEFAULT 'draf' CHECK (status IN (
                         'draf', 'menunggu_review', 'perlu_revisi', 'tayang', 'ditolak', 'diarsipkan', 'diturunkan')),
  project_id           uuid REFERENCES projects (id) ON DELETE SET NULL,
  published_version_id uuid,                            -- versi yang tayang (FK di bawah)
  -- Salinan dari versi tayang untuk daftar dan pencarian (diisi saat versi disetujui)
  title                text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 160),
  summary              text CHECK (char_length(summary) <= 300),
  cover_media_id       uuid REFERENCES media (id) ON DELETE SET NULL,
  search_vector        tsvector,
  first_published_at   timestamptz,
  published_at         timestamptz,                     -- waktu versi tayang terakhir disetujui
  archived_at          timestamptz,
  taken_down_at        timestamptz,
  taken_down_by        uuid REFERENCES users (id),
  takedown_reason      text CHECK (char_length(takedown_reason) <= 1000),
  deleted_at           timestamptz,                     -- hapus lunak; bisa dipulihkan admin 30 hari
  created_at           timestamptz NOT NULL DEFAULT now(),
  updated_at           timestamptz NOT NULL DEFAULT now(),
  legacy_v1_id         uuid UNIQUE,
  CHECK ((status IN ('tayang', 'diarsipkan', 'diturunkan')) = (published_version_id IS NOT NULL)),
  CHECK (status <> 'diturunkan' OR taken_down_at IS NOT NULL)
);
CREATE UNIQUE INDEX works_owner_slug ON works (owner_id, slug) WHERE deleted_at IS NULL;
CREATE INDEX works_published ON works (published_at DESC) WHERE status = 'tayang' AND deleted_at IS NULL;
CREATE INDEX works_owner_status ON works (owner_id, status) WHERE deleted_at IS NULL;
CREATE INDEX works_project ON works (project_id, status) WHERE deleted_at IS NULL;
CREATE INDEX works_search ON works USING gin (search_vector);
CREATE INDEX works_title_trgm ON works USING gin (title gin_trgm_ops);
CREATE TRIGGER works_updated_at BEFORE UPDATE ON works FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Isi karya. Versi pertama = 'awal'; perubahan setelah tayang = 'revisi'.
-- Versi bisa diedit hanya saat state 'draf' atau 'perlu_revisi'. Setelah 'disetujui' tidak pernah berubah.
-- body: {"blocks": [{"id": "...", "type": "text", "data": {...}}, ...]} — skema di packages/contracts/blocks.
CREATE TABLE work_versions (
  id                   uuid PRIMARY KEY DEFAULT uuidv7(),
  work_id              uuid NOT NULL REFERENCES works (id) ON DELETE CASCADE,
  number               integer NOT NULL CHECK (number >= 1),
  kind                 text NOT NULL CHECK (kind IN ('awal', 'revisi')),
  state                text NOT NULL DEFAULT 'draf' CHECK (state IN (
                         'draf', 'menunggu_review', 'perlu_revisi', 'disetujui', 'ditolak', 'dibuang')),
  title                text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 160),
  summary              text CHECK (char_length(summary) <= 300),
  cover_media_id       uuid REFERENCES media (id) ON DELETE SET NULL,
  tag_ids              uuid[] NOT NULL DEFAULT '{}' CHECK (cardinality(tag_ids) <= 10),
  template_version_id  uuid REFERENCES template_versions (id) ON DELETE SET NULL,
  body                 jsonb NOT NULL DEFAULT '{"blocks": []}',
  content_hash         bytea,                           -- dihitung saat dikirim
  lock_version         integer NOT NULL DEFAULT 1,      -- pencegah konflik simpan otomatis antar tab
  created_by           uuid NOT NULL REFERENCES users (id),
  submitted_at         timestamptz,
  decided_at           timestamptz,
  created_at           timestamptz NOT NULL DEFAULT now(),
  updated_at           timestamptz NOT NULL DEFAULT now(),
  UNIQUE (work_id, number),
  CHECK (jsonb_typeof(body -> 'blocks') = 'array')
);
-- Paling banyak satu versi terbuka (sedang dikerjakan atau direview) per karya.
CREATE UNIQUE INDEX work_versions_one_open ON work_versions (work_id)
  WHERE state IN ('draf', 'menunggu_review', 'perlu_revisi');
CREATE TRIGGER work_versions_updated_at BEFORE UPDATE ON work_versions FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Versi yang sudah disetujui atau ditolak tidak boleh diubah isinya.
-- +goose StatementBegin
CREATE FUNCTION work_versions_freeze() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  IF OLD.state IN ('disetujui', 'ditolak', 'dibuang')
     AND (NEW.body IS DISTINCT FROM OLD.body OR NEW.title IS DISTINCT FROM OLD.title
          OR NEW.cover_media_id IS DISTINCT FROM OLD.cover_media_id OR NEW.tag_ids IS DISTINCT FROM OLD.tag_ids) THEN
    RAISE EXCEPTION 'work version % is frozen', OLD.id;
  END IF;
  RETURN NEW;
END $$;
-- +goose StatementEnd
CREATE TRIGGER work_versions_freeze BEFORE UPDATE ON work_versions FOR EACH ROW EXECUTE FUNCTION work_versions_freeze();

ALTER TABLE works ADD CONSTRAINT works_published_version_id_fkey FOREIGN KEY (published_version_id) REFERENCES work_versions (id);

-- Tag versi tayang (untuk filter katalog). Diisi ulang saat versi disetujui.
CREATE TABLE work_tags (
  work_id  uuid NOT NULL REFERENCES works (id) ON DELETE CASCADE,
  tag_id   uuid NOT NULL REFERENCES tags (id) ON DELETE CASCADE,
  PRIMARY KEY (work_id, tag_id)
);
CREATE INDEX work_tags_tag ON work_tags (tag_id);

-- Media yang dipakai sebuah versi (untuk publikasi ke bucket publik dan pembersihan file yatim).
CREATE TABLE work_version_media (
  version_id  uuid NOT NULL REFERENCES work_versions (id) ON DELETE CASCADE,
  media_id    uuid NOT NULL REFERENCES media (id) ON DELETE RESTRICT,
  PRIMARY KEY (version_id, media_id)
);
CREATE INDEX work_version_media_media ON work_version_media (media_id);

-- Slug lama untuk redirect.
CREATE TABLE work_slug_history (
  work_id     uuid NOT NULL REFERENCES works (id) ON DELETE CASCADE,
  owner_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  old_slug    text NOT NULL,
  changed_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (owner_id, old_slug)
);

-- +goose Down
DROP TABLE IF EXISTS work_slug_history;
DROP TABLE IF EXISTS work_version_media;
DROP TABLE IF EXISTS work_tags;
ALTER TABLE works DROP CONSTRAINT IF EXISTS works_published_version_id_fkey;
DROP TABLE IF EXISTS work_versions;
DROP TABLE IF EXISTS works;
DROP FUNCTION IF EXISTS work_versions_freeze();
