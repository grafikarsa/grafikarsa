-- Grafikarsa rebuild — skema PostgreSQL 18 (rancangan).
-- Penjelasan ada di docs/database.md. Implementasi memecah file ini menjadi migrasi goose.
-- Konvensi: PK uuid v7 (uuidv7()), waktu timestamptz (UTC), enum sebagai text + CHECK,
-- teks punya batas panjang lewat CHECK, nama tabel dan kolom bahasa Inggris.

CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE EXTENSION IF NOT EXISTS unaccent;

-- Memperbarui updated_at pada setiap UPDATE.
CREATE FUNCTION set_updated_at() RETURNS trigger
LANGUAGE plpgsql AS $$
BEGIN
  NEW.updated_at := now();
  RETURN NEW;
END $$;

-- =====================================================================
-- 1. Akun dan identitas
-- =====================================================================

CREATE TABLE users (
  id                       uuid PRIMARY KEY DEFAULT uuidv7(),
  account_type             text NOT NULL CHECK (account_type IN ('siswa', 'guru', 'tendik')),
  lifecycle                text NOT NULL DEFAULT 'aktif' CHECK (lifecycle IN ('aktif', 'alumni', 'nonaktif')),
  is_system                boolean NOT NULL DEFAULT false,   -- akun sistem (mis. admin bawaan)

  username                 text NOT NULL CHECK (username ~ '^[a-z0-9_.]{3,30}$'),
  display_name             text NOT NULL CHECK (char_length(display_name) BETWEEN 1 AND 100),
  bio                      text CHECK (char_length(bio) <= 500),
  avatar_media_id          uuid,                             -- FK ditambahkan setelah tabel media
  banner_media_id          uuid,

  -- Identitas sekolah (tidak publik)
  nis                      text CHECK (nis ~ '^[0-9]{4,30}$'),
  nisn                     text CHECK (nisn ~ '^[0-9]{10}$'),
  nip                      text CHECK (nip ~ '^[0-9]{8,30}$'),

  -- Kontak (publik hanya bila show_* = true)
  email                    text CHECK (email ~ '^[^@\s]+@[^@\s]+\.[^@\s]+$' AND char_length(email) <= 254),
  email_verified_at        timestamptz,
  phone                    text CHECK (char_length(phone) <= 20),
  address                  text CHECK (char_length(address) <= 500),
  show_email               boolean NOT NULL DEFAULT false,
  show_phone               boolean NOT NULL DEFAULT false,
  show_address             boolean NOT NULL DEFAULT false,

  -- Visibilitas profil: siswa (termasuk alumni) selalu tampil
  profile_visible          boolean NOT NULL DEFAULT true,

  -- Kredensial
  password_hash            text NOT NULL,
  password_algo            text NOT NULL DEFAULT 'argon2id' CHECK (password_algo IN ('argon2id', 'bcrypt')),
  password_changed_at      timestamptz,
  activation_required      boolean NOT NULL DEFAULT true,    -- wajib ganti password + simpan recovery code
  password_change_required boolean NOT NULL DEFAULT false,   -- setelah reset oleh admin
  legacy_login_email       text,                             -- email buatan v1 ({NIS}@grafikarsa.com), hanya untuk masuk

  last_login_at            timestamptz,
  created_at               timestamptz NOT NULL DEFAULT now(),
  updated_at               timestamptz NOT NULL DEFAULT now(),
  legacy_v1_id             uuid UNIQUE,

  CONSTRAINT users_siswa_always_visible CHECK (account_type <> 'siswa' OR profile_visible),
  CONSTRAINT users_alumni_is_siswa CHECK (lifecycle <> 'alumni' OR account_type = 'siswa')
);
CREATE UNIQUE INDEX users_username_key ON users (username);
CREATE UNIQUE INDEX users_nis_key ON users (nis) WHERE nis IS NOT NULL;
CREATE UNIQUE INDEX users_nisn_key ON users (nisn) WHERE nisn IS NOT NULL;
CREATE UNIQUE INDEX users_nip_key ON users (nip) WHERE nip IS NOT NULL;
CREATE UNIQUE INDEX users_email_key ON users (lower(email)) WHERE email IS NOT NULL;
CREATE UNIQUE INDEX users_legacy_login_email_key ON users (lower(legacy_login_email)) WHERE legacy_login_email IS NOT NULL;
CREATE INDEX users_display_name_trgm ON users USING gin (display_name gin_trgm_ops);
CREATE INDEX users_username_trgm ON users USING gin (username gin_trgm_ops);
CREATE TRIGGER users_updated_at BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- Riwayat username: untuk redirect URL lama dan batas 2 kali ganti per 30 hari.
CREATE TABLE username_history (
  id            uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id       uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  old_username  text NOT NULL,
  changed_at    timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX username_history_old ON username_history (old_username, changed_at DESC);
CREATE INDEX username_history_user ON username_history (user_id, changed_at DESC);

CREATE TABLE social_links (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  platform    text NOT NULL CHECK (platform IN (
                'instagram', 'tiktok', 'github', 'gitlab', 'linkedin', 'youtube', 'behance', 'dribbble',
                'twitter', 'threads', 'bluesky', 'facebook', 'medium', 'website')),
  url         text NOT NULL CHECK (url ~ '^https?://' AND char_length(url) <= 500),
  position    smallint NOT NULL DEFAULT 0,
  created_at  timestamptz NOT NULL DEFAULT now(),
  UNIQUE (user_id, platform)
);

CREATE TABLE sessions (
  id            uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id       uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  token_hash    bytea NOT NULL UNIQUE,                  -- SHA-256 token; token asli hanya di cookie
  ip            inet,
  user_agent    text CHECK (char_length(user_agent) <= 500),
  created_at    timestamptz NOT NULL DEFAULT now(),
  last_seen_at  timestamptz NOT NULL DEFAULT now(),
  expires_at    timestamptz NOT NULL,                   -- batas absolut
  revoked_at    timestamptz,
  revoke_reason text CHECK (revoke_reason IN ('logout', 'logout_all', 'password_changed', 'admin_reset', 'deactivated', 'manual'))
);
CREATE INDEX sessions_user_active ON sessions (user_id) WHERE revoked_at IS NULL;
CREATE INDEX sessions_expires ON sessions (expires_at) WHERE revoked_at IS NULL;

CREATE TABLE recovery_codes (
  id         uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  code_hmac  bytea NOT NULL UNIQUE,                     -- HMAC-SHA256 dengan kunci server
  used_at    timestamptz,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX recovery_codes_user ON recovery_codes (user_id) WHERE used_at IS NULL;

-- Token sekali pakai: verifikasi email dan reset password lewat email (hanya bila SMTP aktif).
CREATE TABLE one_time_tokens (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  purpose     text NOT NULL CHECK (purpose IN ('verify_email', 'reset_password')),
  token_hash  bytea NOT NULL UNIQUE,
  email       text,                                     -- email yang diverifikasi
  expires_at  timestamptz NOT NULL,
  used_at     timestamptz,
  created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX one_time_tokens_user ON one_time_tokens (user_id, purpose) WHERE used_at IS NULL;

-- Batas percobaan (login, unggahan, dll). Kunci contoh: 'login:user:<id>', 'login:ip:<ip>'.
CREATE TABLE rate_limits (
  key          text NOT NULL,
  window_start timestamptz NOT NULL,
  hits         integer NOT NULL DEFAULT 0,
  PRIMARY KEY (key, window_start)
);

CREATE TABLE user_preferences (
  user_id          uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
  home_default_tab text NOT NULL DEFAULT 'terbaru' CHECK (home_default_tab IN ('terbaru', 'mengikuti', 'jurusanku')),
  theme            text NOT NULL DEFAULT 'sistem' CHECK (theme IN ('sistem', 'terang', 'gelap')),
  updated_at       timestamptz NOT NULL DEFAULT now()
);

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

-- =====================================================================
-- 3. Wewenang
-- =====================================================================

-- Wewenang tambahan di atas kemampuan dasar. Guru tidak perlu grant untuk proyek kelasnya.
CREATE TABLE role_grants (
  id          uuid PRIMARY KEY DEFAULT uuidv7(),
  user_id     uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  role        text NOT NULL CHECK (role IN ('moderator_konten', 'koordinator_jurusan', 'admin')),
  major_id    uuid REFERENCES majors (id) ON DELETE CASCADE,   -- cakupan; NULL = semua jurusan
  granted_by  uuid REFERENCES users (id),
  granted_at  timestamptz NOT NULL DEFAULT now(),
  revoked_by  uuid REFERENCES users (id),
  revoked_at  timestamptz,
  CHECK (role <> 'koordinator_jurusan' OR major_id IS NOT NULL),
  CHECK (role <> 'admin' OR major_id IS NULL)
);
CREATE UNIQUE INDEX role_grants_active_key
  ON role_grants (user_id, role, coalesce(major_id, '00000000-0000-0000-0000-000000000000'::uuid))
  WHERE revoked_at IS NULL;
CREATE INDEX role_grants_role ON role_grants (role, major_id) WHERE revoked_at IS NULL;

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

ALTER TABLE users  ADD FOREIGN KEY (avatar_media_id) REFERENCES media (id) ON DELETE SET NULL;
ALTER TABLE users  ADD FOREIGN KEY (banner_media_id) REFERENCES media (id) ON DELETE SET NULL;
ALTER TABLE majors ADD FOREIGN KEY (avatar_media_id) REFERENCES media (id) ON DELETE SET NULL;
ALTER TABLE majors ADD FOREIGN KEY (banner_media_id) REFERENCES media (id) ON DELETE SET NULL;
ALTER TABLE classes ADD FOREIGN KEY (avatar_media_id) REFERENCES media (id) ON DELETE SET NULL;
ALTER TABLE classes ADD FOREIGN KEY (banner_media_id) REFERENCES media (id) ON DELETE SET NULL;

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
CREATE TRIGGER work_versions_freeze BEFORE UPDATE ON work_versions FOR EACH ROW EXECUTE FUNCTION work_versions_freeze();

ALTER TABLE works ADD FOREIGN KEY (published_version_id) REFERENCES work_versions (id);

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
  key         text PRIMARY KEY CHECK (key ~ '^[a-z_]+(\.[a-z0-9_]+)+$'),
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
