import type { ReactNode } from "react";

import { LeftNav } from "@/components/layout/left-nav";
import { MobileNav } from "@/components/layout/mobile-nav";
import type { Viewer } from "@/lib/auth/viewer";

export function AppShell({
  viewer,
  active,
  children,
  aside,
}: {
  viewer: Viewer | null;
  active?: string;
  children: ReactNode;
  aside?: ReactNode;
}) {
  return (
    <div className="mx-auto flex w-full max-w-[1265px]">
      <LeftNav viewer={viewer} active={active} />
      <main className="min-h-dvh w-full min-w-0 flex-1 border-x border-border pt-[52px] pb-20 md:max-w-[600px] md:pt-0 md:pb-0">
        <MobileNav viewer={viewer} active={active} />
        {children}
      </main>
      {aside ? (
        <aside className="hidden w-[350px] shrink-0 px-6 py-3 lg:block">
          {aside}
        </aside>
      ) : null}
    </div>
  );
}
