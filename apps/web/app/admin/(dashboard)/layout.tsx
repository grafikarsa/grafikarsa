'use client';

import { useEffect } from 'react';
import { usePathname, useRouter } from 'next/navigation';
import { useAuthStore } from '@/lib/stores/auth-store';
import { useAdminScope } from '@/lib/hooks/use-admin-scope';
import { isPathHiddenForScopedAdmin } from '@/lib/constants/admin-scope';
import { AdminSidebar } from '@/components/layout/admin-sidebar';
import { AdminHeader } from '@/components/layout/admin-header';
import { Skeleton } from '@/components/ui/skeleton';

export default function AdminDashboardLayout({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const { user, isAuthenticated, isLoading } = useAuthStore();
  const { isScoped } = useAdminScope();

  // Scoped admins must never reach global-only admin pages, even by URL.
  const isBlockedPath = isScoped && isPathHiddenForScopedAdmin(pathname);

  // Check if user has admin access (admin role OR active special roles with capabilities)
  const hasAdminAccess =
    user?.role === 'admin' ||
    (user?.capabilities && user.capabilities.length > 0) ||
    (user?.special_roles?.some(
      (role) => role.is_active && (role.capabilities?.length ?? 0) > 0
    ) ?? false);

  useEffect(() => {
    if (!isLoading) {
      if (!isAuthenticated) {
        router.push('/admin/loginadmin');
      } else if (!hasAdminAccess) {
        router.push('/');
      } else if (isBlockedPath) {
        router.replace('/admin');
      }
    }
  }, [isLoading, isAuthenticated, hasAdminAccess, isBlockedPath, router]);

  if (isLoading) {
    return (
      <div className="flex min-h-screen items-center justify-center">
        <div className="space-y-4 text-center">
          <Skeleton className="mx-auto h-12 w-12 rounded-full" />
          <Skeleton className="mx-auto h-4 w-32" />
        </div>
      </div>
    );
  }

  if (!isAuthenticated || !hasAdminAccess || isBlockedPath) {
    return null;
  }

  return (
    <div className="flex min-h-screen bg-background">
      <AdminSidebar />
      <div className="flex flex-1 flex-col lg:pl-56">
        <AdminHeader />
        <main className="flex-1 p-4 sm:p-6 lg:p-8">{children}</main>
      </div>
    </div>
  );
}
