import Link from "next/link";
import { LogIn, Plus } from "lucide-react";

import { Button } from "@/components/ui/button";
import { UserAvatar } from "@/components/ui/user-avatar";
import type { Viewer } from "@/lib/auth/viewer";
import { cn } from "@/lib/cn";
import { buildNav } from "@/lib/nav";

export function LeftNav({
  viewer,
  active,
}: {
  viewer: Viewer | null;
  active?: string;
}) {
  const groups = buildNav(viewer);

  return (
    <nav
      aria-label="Navigasi utama"
      className="sticky top-0 hidden h-dvh w-[88px] shrink-0 flex-col overflow-y-auto px-2 py-3 md:flex xl:w-[275px] xl:px-3"
    >
      <Link
        href="/"
        aria-label="Grafikarsa, ke beranda"
        className="flex w-fit items-center justify-center gap-3 rounded-full p-2 hover:bg-muted xl:justify-start"
      >
        <span className="flex size-9 shrink-0 items-center justify-center rounded-[10px] bg-foreground text-[17px] font-extrabold text-background">
          G
        </span>
        <span className="hidden text-[19px] font-extrabold tracking-tight xl:inline">
          grafikarsa
        </span>
      </Link>

      <div className="mt-2 flex flex-col gap-2">
        {groups.map((group) => (
          <div key={group.key}>
            {group.label ? (
              <p className="mb-1 hidden px-3 text-[13px] font-semibold text-foreground-muted xl:block">
                {group.label}
              </p>
            ) : null}
            <ul className="flex flex-col gap-0.5">
              {group.items.map((item) => {
                const isActive = item.key === active;

                return (
                  <li key={item.key}>
                    <Link
                      href={item.href}
                      aria-label={item.label}
                      title={item.label}
                      aria-current={isActive ? "page" : undefined}
                      className={cn(
                        "flex items-center justify-center gap-4 rounded-full p-2.5 hover:bg-muted xl:justify-start xl:px-4",
                        isActive ? "font-bold" : "font-normal",
                      )}
                    >
                      <item.icon
                        aria-hidden="true"
                        className="size-6 shrink-0"
                        strokeWidth={isActive ? 2.5 : 2}
                      />
                      <span className="hidden text-[19px] xl:inline">
                        {item.label}
                      </span>
                    </Link>
                  </li>
                );
              })}
            </ul>
          </div>
        ))}
      </div>

      <div className="sticky bottom-0 mt-auto space-y-3 bg-background pt-4">
        {viewer ? (
          <>
            <Button
              asChild
              size="lg"
              className="size-12 px-0 xl:h-12 xl:w-full xl:px-6"
            >
              <Link href="/studio?baru=1" aria-label="Buat karya">
                <Plus aria-hidden="true" className="size-6 xl:hidden" />
                <span className="hidden xl:inline">Buat karya</span>
              </Link>
            </Button>
            <Link
              href={`/@${viewer.username}`}
              className="flex items-center justify-center gap-3 rounded-full p-2 hover:bg-muted xl:justify-start"
            >
              <UserAvatar
                name={viewer.displayName}
                seed={viewer.id}
                src={viewer.avatarUrl}
                size="md"
              />
              <span className="hidden min-w-0 flex-col xl:flex">
                <span className="truncate text-sm font-bold">
                  {viewer.displayName}
                </span>
                <span className="truncate text-[13px] text-foreground-muted">
                  @{viewer.username}
                </span>
              </span>
            </Link>
          </>
        ) : (
          <>
            <Button
              asChild
              size="lg"
              className="size-12 px-0 xl:h-12 xl:w-full xl:px-6"
            >
              <Link href="/masuk" aria-label="Masuk">
                <LogIn aria-hidden="true" className="size-6 xl:hidden" />
                <span className="hidden xl:inline">Masuk</span>
              </Link>
            </Button>
            <p className="hidden px-2 text-[13px] leading-snug text-foreground-muted xl:block">
              Akun dibuat oleh sekolah. Belum punya? Hubungi admin jurusanmu.
            </p>
          </>
        )}
      </div>
    </nav>
  );
}
