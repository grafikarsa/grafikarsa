-- +goose Up
-- =====================================================================
-- 7. Moderasi
-- =====================================================================

CREATE TABLE rejection_reasons (
  code        text PRIMARY KEY CHECK (code ~ '^[a-z_]{3,40}$'),
  label       text NOT NULL,
  applies_to  text NOT NULL CHECK (applies_to IN ('karya', 'laporan', 'keduanya')),
  is_active   boolean NOT NULL DEFAULT true,
  position    smallint NOT NULL DEFAULT 0
);

-- Satu kasus review per versi yang dikirim. Antrian = kasus 'terbuka', urut entered_queue_at (FIFO).
CREATE TABLE review_cases (
  id                uuid PRIMARY KEY DEFAULT uuidv7(),
  work_id           uuid NOT NULL REFERENCES works (id) ON DELETE CASCADE,
  version_id        uuid NOT NULL REFERENCES work_versions (id) ON DELETE CASCADE,
  kind              text NOT NULL CHECK (kind IN ('baru', 'revisi')),
  queue             text NOT NULL CHECK (queue IN ('proyek', 'bebas')),
  project_id        uuid REFERENCES projects (id) ON DELETE SET NULL,
  major_id          uuid REFERENCES majors (id),      -- jurusan pemilik saat dikirim (routing antrian)
  class_id          uuid REFERENCES classes (id),     -- kelas pemilik saat dikirim (reviewer guru pengampu)
  entered_queue_at  timestamptz NOT NULL DEFAULT now(),
  state             text NOT NULL DEFAULT 'terbuka' CHECK (state IN ('terbuka', 'selesai', 'ditarik')),
  -- Tanda "sedang dibuka": informasi saja, kedaluwarsa 30 menit (dihitung saat dibaca)
  opened_by         uuid REFERENCES users (id),
  opened_at         timestamptz,
  -- Keputusan (keputusan pertama yang berlaku: UPDATE ... WHERE state = 'terbuka')
  decision          text CHECK (decision IN ('setujui', 'minta_revisi', 'tolak')),
  reason_code       text REFERENCES rejection_reasons (code),
  note              text CHECK (char_length(note) <= 2000),
  decided_by        uuid REFERENCES users (id),
  decided_at        timestamptz,
  legacy_v1         boolean NOT NULL DEFAULT false,
  UNIQUE (version_id),
  CHECK ((state = 'selesai') = (decision IS NOT NULL)),
  CHECK (decision <> 'tolak' OR reason_code IS NOT NULL),
  CHECK ((queue = 'proyek') = (project_id IS NOT NULL) OR state <> 'terbuka')
);
CREATE INDEX review_cases_queue ON review_cases (queue, major_id, entered_queue_at) WHERE state = 'terbuka';
CREATE INDEX review_cases_project ON review_cases (project_id, entered_queue_at) WHERE state = 'terbuka';
CREATE INDEX review_cases_work ON review_cases (work_id, entered_queue_at DESC);

-- Catatan reviewer per block (block_id = id block di body versi) atau umum (block_id NULL).
CREATE TABLE review_notes (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  case_id     uuid NOT NULL REFERENCES review_cases (id) ON DELETE CASCADE,
  block_id    text,
  body        text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 1000),
  created_by  uuid NOT NULL REFERENCES users (id),
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX review_notes_case ON review_notes (case_id);

CREATE TABLE reports (
  id           uuid PRIMARY KEY DEFAULT uuidv7(),
  reporter_id  uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  target_type  text NOT NULL CHECK (target_type IN ('karya', 'komentar', 'profil')),
  target_id    uuid NOT NULL,
  major_id     uuid REFERENCES majors (id),           -- jurusan pemilik target (routing ke koordinator)
  reason_code  text NOT NULL REFERENCES rejection_reasons (code),
  note         text CHECK (char_length(note) <= 1000),
  state        text NOT NULL DEFAULT 'terbuka' CHECK (state IN ('terbuka', 'ditindak', 'diabaikan')),
  action       text CHECK (action IN ('sembunyikan_komentar', 'turunkan_karya', 'reset_profil', 'tidak_ada')),
  handled_by   uuid REFERENCES users (id),
  handled_at   timestamptz,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX reports_open ON reports (major_id, created_at) WHERE state = 'terbuka';
CREATE UNIQUE INDEX reports_one_open_per_reporter ON reports (reporter_id, target_type, target_id) WHERE state = 'terbuka';

-- +goose Down
DROP TABLE IF EXISTS reports;
DROP TABLE IF EXISTS review_notes;
DROP TABLE IF EXISTS review_cases;
DROP TABLE IF EXISTS rejection_reasons;
