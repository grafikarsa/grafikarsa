-- ============================================================================
-- ADMIN JURUSAN FOUNDATION
-- Adds per-user major scope + audit log + Admin Jurusan special role.
-- Safe to run more than once.
-- ============================================================================

BEGIN;

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS admin_scope_jurusan_id UUID
    REFERENCES jurusan(id) ON DELETE RESTRICT;

CREATE INDEX IF NOT EXISTS idx_users_admin_scope_jurusan
    ON users(admin_scope_jurusan_id)
    WHERE admin_scope_jurusan_id IS NOT NULL AND deleted_at IS NULL;

DO $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM pg_constraint WHERE conname = 'users_admin_scope_role_check'
    ) THEN
        ALTER TABLE users
            ADD CONSTRAINT users_admin_scope_role_check
            CHECK (role <> 'admin' OR admin_scope_jurusan_id IS NULL);
    END IF;
END $$;

CREATE TABLE IF NOT EXISTS admin_audit_logs (
    id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    actor_id UUID REFERENCES users(id) ON DELETE SET NULL,
    actor_scope_jurusan_id UUID REFERENCES jurusan(id) ON DELETE SET NULL,
    action VARCHAR(80) NOT NULL,
    target_type VARCHAR(60) NOT NULL,
    target_id UUID,
    metadata JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_actor
    ON admin_audit_logs(actor_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_scope
    ON admin_audit_logs(actor_scope_jurusan_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_admin_audit_logs_created
    ON admin_audit_logs(created_at DESC);

-- Keep the role inactive until all scope enforcement PRs are deployed.
INSERT INTO special_roles (nama, description, color, capabilities, is_active)
VALUES (
    'Admin Jurusan',
    'Mengelola users, kelas, portfolio, moderasi, dan penilaian di jurusannya',
    '#0ea5e9',
    ARRAY['dashboard', 'users', 'classes', 'portfolios', 'moderation', 'assessments'],
    FALSE
)
ON CONFLICT (nama) DO NOTHING;

COMMIT;
