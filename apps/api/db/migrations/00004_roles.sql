-- +goose Up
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

-- +goose Down
DROP TABLE IF EXISTS role_grants;
