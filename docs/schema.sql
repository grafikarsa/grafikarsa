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
