-- +goose Up
-- =====================================================================
-- 5. Tag, template, dan proyek
-- =====================================================================

CREATE TABLE tags (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  name        text NOT NULL CHECK (char_length(name) BETWEEN 2 AND 40),
  slug        text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$'),
  is_active   boolean NOT NULL DEFAULT true,
  created_at  timestamptz NOT NULL DEFAULT now(),
  legacy_v1_id uuid UNIQUE
);
CREATE UNIQUE INDEX tags_name_key ON tags (lower(name));

CREATE TABLE templates (
  id                 uuid PRIMARY KEY DEFAULT uuidv7(),
  name               text NOT NULL CHECK (char_length(name) BETWEEN 3 AND 100),
  description        text CHECK (char_length(description) <= 1000),
  scope              text NOT NULL CHECK (scope IN ('pribadi', 'jurusan', 'sekolah')),
  major_id           uuid REFERENCES majors (id) ON DELETE RESTRICT,
  owner_id           uuid NOT NULL REFERENCES users (id),
  available_for_free boolean NOT NULL DEFAULT false,   -- bisa dipilih untuk karya bebas
  current_version    integer NOT NULL DEFAULT 1,
  archived_at        timestamptz,
  created_at         timestamptz NOT NULL DEFAULT now(),
  updated_at         timestamptz NOT NULL DEFAULT now(),
  legacy_v1_series_id uuid UNIQUE,
  CHECK ((scope = 'jurusan') = (major_id IS NOT NULL))
);
CREATE TRIGGER templates_updated_at BEFORE UPDATE ON templates FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Versi template tidak bisa diubah; mengubah template = versi baru. Karya menyimpan versi yang dipakai.
-- slots: [{"key": "ringkasan", "type": "text", "hint": "Judul dan ringkasan proyek", "required": true}, ...]
CREATE TABLE template_versions (
  id           uuid PRIMARY KEY DEFAULT uuidv7(),
  template_id  uuid NOT NULL REFERENCES templates (id) ON DELETE CASCADE,
  version      integer NOT NULL CHECK (version >= 1),
  slots        jsonb NOT NULL CHECK (jsonb_typeof(slots) = 'array' AND jsonb_array_length(slots) BETWEEN 1 AND 40),
  created_by   uuid NOT NULL REFERENCES users (id),
  created_at   timestamptz NOT NULL DEFAULT now(),
  UNIQUE (template_id, version)
);

CREATE TABLE projects (
  id               uuid PRIMARY KEY DEFAULT uuidv7(),
  slug             text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) <= 120),
  name             text NOT NULL CHECK (char_length(name) BETWEEN 3 AND 120),
  description      text CHECK (char_length(description) <= 2000),
  scope            text NOT NULL CHECK (scope IN ('kelas', 'jurusan', 'sekolah')),
  major_id         uuid REFERENCES majors (id) ON DELETE RESTRICT,
  template_id      uuid REFERENCES templates (id) ON DELETE SET NULL,
  reviewer_mode    text NOT NULL DEFAULT 'pengelola' CHECK (reviewer_mode IN ('pengelola', 'guru_pengampu')),
  deadline_at      timestamptz,
  status           text NOT NULL DEFAULT 'dibuka' CHECK (status IN ('dibuka', 'ditutup', 'diarsipkan')),
  created_by       uuid NOT NULL REFERENCES users (id),
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now(),
  legacy_v1_series_id uuid UNIQUE,
  CHECK ((scope = 'jurusan') = (major_id IS NOT NULL))
);
CREATE INDEX projects_status ON projects (status, deadline_at);
CREATE TRIGGER projects_updated_at BEFORE UPDATE ON projects FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Sasaran proyek. Siswa termasuk sasaran bila kelasnya saat ini cocok dengan salah satu baris.
-- Contoh: tugas kelas → (class_id); jurusan RPL kelas XI → (major_id, grade); sekolah kelas XI dan XII → (grade) dua baris.
CREATE TABLE project_targets (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  project_id  uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
  class_id    uuid REFERENCES classes (id) ON DELETE CASCADE,
  major_id    uuid REFERENCES majors (id) ON DELETE CASCADE,
  grade       smallint CHECK (grade IN (10, 11, 12)),
  CHECK (class_id IS NULL OR (major_id IS NULL AND grade IS NULL))
);
CREATE INDEX project_targets_project ON project_targets (project_id);

-- Pengelola dan reviewer tambahan proyek (pembuat otomatis menjadi pengelola).
CREATE TABLE project_reviewers (
  project_id  uuid NOT NULL REFERENCES projects (id) ON DELETE CASCADE,
  user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  is_manager  boolean NOT NULL DEFAULT false,
  added_by    uuid REFERENCES users (id),
  added_at    timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (project_id, user_id)
);
CREATE INDEX project_reviewers_user ON project_reviewers (user_id);

-- +goose Down
DROP TABLE IF EXISTS project_reviewers;
DROP TABLE IF EXISTS project_targets;
DROP TABLE IF EXISTS projects;
DROP TABLE IF EXISTS template_versions;
DROP TABLE IF EXISTS templates;
DROP TABLE IF EXISTS tags;
