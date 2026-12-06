-- +goose Up
-- =====================================================================
-- 2. Akademik
-- =====================================================================

CREATE TABLE majors (
  id               uuid PRIMARY KEY DEFAULT uuidv7(),
  code             text NOT NULL UNIQUE CHECK (code ~ '^[a-z]{2,10}$'),  -- 'rpl', 'dkv', ...
  name             text NOT NULL CHECK (char_length(name) BETWEEN 2 AND 100),
  -- Tampilan halaman grup jurusan
  description      text CHECK (char_length(description) <= 1000),
  avatar_media_id  uuid,
  banner_media_id  uuid,
  created_at       timestamptz NOT NULL DEFAULT now(),
  updated_at       timestamptz NOT NULL DEFAULT now(),
  legacy_v1_id     uuid UNIQUE
);
CREATE TRIGGER majors_updated_at BEFORE UPDATE ON majors FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE academic_years (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  start_year  smallint NOT NULL UNIQUE CHECK (start_year BETWEEN 2000 AND 2100),  -- 2025 = 2025/2026
  is_active   boolean NOT NULL DEFAULT false,
  created_at  timestamptz NOT NULL DEFAULT now(),
  legacy_v1_id uuid UNIQUE
);
CREATE UNIQUE INDEX academic_years_one_active ON academic_years (is_active) WHERE is_active;

CREATE TABLE classes (
  id               uuid PRIMARY KEY DEFAULT uuidv7(),
  academic_year_id uuid NOT NULL REFERENCES academic_years (id) ON DELETE RESTRICT,
  major_id         uuid NOT NULL REFERENCES majors (id) ON DELETE RESTRICT,
  grade            smallint NOT NULL CHECK (grade IN (10, 11, 12)),
  section          text NOT NULL CHECK (section ~ '^[A-Z]$'),            -- rombel
  slug             text NOT NULL UNIQUE,                                 -- '2025-xi-rpl-a', untuk /kelas/{slug}
  description      text CHECK (char_length(description) <= 1000),
  avatar_media_id  uuid,
  banner_media_id  uuid,
  created_at       timestamptz NOT NULL DEFAULT now(),
  legacy_v1_id     uuid UNIQUE,
  UNIQUE (academic_year_id, major_id, grade, section)
);
CREATE INDEX classes_major ON classes (major_id, academic_year_id);

-- Keanggotaan siswa di kelas per tahun ajaran (sekaligus riwayat kelas).
CREATE TABLE enrollments (
  id               uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id          uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  class_id         uuid NOT NULL REFERENCES classes (id) ON DELETE RESTRICT,
  academic_year_id uuid NOT NULL REFERENCES academic_years (id) ON DELETE RESTRICT,
  is_current       boolean NOT NULL DEFAULT false,
  created_at       timestamptz NOT NULL DEFAULT now(),
  source           text NOT NULL DEFAULT 'manual' CHECK (source IN ('manual', 'import', 'promotion', 'legacy_v1')),
  UNIQUE (user_id, academic_year_id)
);
CREATE UNIQUE INDEX enrollments_one_current ON enrollments (user_id) WHERE is_current;
CREATE INDEX enrollments_class ON enrollments (class_id) WHERE is_current;

-- Guru pengampu per kelas (menentukan kelas sasaran proyek guru dan reviewer default).
CREATE TABLE teaching_assignments (
  teacher_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  class_id    uuid NOT NULL REFERENCES classes (id) ON DELETE CASCADE,
  created_at  timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (teacher_id, class_id)
);
CREATE INDEX teaching_assignments_class ON teaching_assignments (class_id);

-- Kenaikan kelas: rencana → terjadwal → dijalankan → (dibatalkan dalam 14 hari).
CREATE TABLE promotion_runs (
  id                uuid PRIMARY KEY DEFAULT uuidv7(),
  from_year_id      uuid NOT NULL REFERENCES academic_years (id),
  to_year_id        uuid NOT NULL REFERENCES academic_years (id),
  status            text NOT NULL DEFAULT 'rencana'
                    CHECK (status IN ('rencana', 'terjadwal', 'dijalankan', 'dibatalkan', 'gagal')),
  scheduled_at      timestamptz,
  executed_at       timestamptz,
  rollback_until    timestamptz,                      -- executed_at + 14 hari, diisi saat dijalankan
  rolled_back_at    timestamptz,
  created_by        uuid NOT NULL REFERENCES users (id),
  created_at        timestamptz NOT NULL DEFAULT now(),
  CHECK (from_year_id <> to_year_id)
);

CREATE TABLE promotion_items (
  run_id         uuid NOT NULL REFERENCES promotion_runs (id) ON DELETE CASCADE,
  user_id        uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  from_class_id  uuid NOT NULL REFERENCES classes (id),
  to_class_id    uuid REFERENCES classes (id),
  action         text NOT NULL CHECK (action IN ('naik', 'tinggal', 'lulus', 'keluar')),
  is_override    boolean NOT NULL DEFAULT false,   -- diubah manual dari hasil otomatis
  PRIMARY KEY (run_id, user_id),
  CHECK ((action IN ('naik', 'tinggal')) = (to_class_id IS NOT NULL))
);

-- +goose Down
DROP TABLE IF EXISTS promotion_items;
DROP TABLE IF EXISTS promotion_runs;
DROP TABLE IF EXISTS teaching_assignments;
DROP TABLE IF EXISTS enrollments;
DROP TABLE IF EXISTS classes;
DROP TABLE IF EXISTS academic_years;
DROP TABLE IF EXISTS majors;
