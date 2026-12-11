/**
 * Admin pages that are only available to global admins.
 *
 * A scoped admin ("Admin Jurusan") may only use features that are limited to
 * their own major, so pages backed by global endpoints are hidden from the
 * sidebar and blocked by the admin dashboard layout.
 */
export const SCOPED_ADMIN_HIDDEN_PATHS = [
  '/admin/majors',
  '/admin/academic-years',
  '/admin/special-roles',
  '/admin/tags',
  '/admin/series',
  '/admin/feedback',
  '/admin/changelogs',
  '/admin/assessment-metrics',
] as const;

export function isPathHiddenForScopedAdmin(pathname: string): boolean {
  return SCOPED_ADMIN_HIDDEN_PATHS.some(
    (path) => pathname === path || pathname.startsWith(`${path}/`)
  );
}
