'use client';

import { useAuthStore } from '@/lib/stores/auth-store';
import { Jurusan } from '@/lib/types';

export interface AdminScopeState {
  /** True when the current user is a scoped admin (special role + major scope). */
  isScoped: boolean;
  /** The major this admin is scoped to, or null for global admins. */
  scope: Jurusan | null;
}

/**
 * Returns the Admin Jurusan scope of the current user.
 *
 * A full admin never has a scope. A non-admin user with an active special role
 * is scoped when `admin_scope` is present on the authenticated user.
 */
export function useAdminScope(): AdminScopeState {
  const user = useAuthStore((state) => state.user);
  const scope =
    user && user.role !== 'admin' && user.admin_scope ? user.admin_scope : null;

  return { isScoped: !!scope, scope };
}
