"use client";

import Link from "next/link";
import { useState } from "react";
import {
  Bell,
  Home,
  LayoutGrid,
  LogIn,
  PenLine,
  Plus,
  Search,
} from "lucide-react";

import { Button } from "@/components/ui/button";
import {
  Drawer,
  DrawerContent,
  DrawerDescription,
  DrawerHeader,
  DrawerTitle,
} from "@/components/ui/drawer";
import { UserAvatar } from "@/components/ui/user-avatar";
import type { Viewer } from "@/lib/auth/viewer";
import { cn } from "@/lib/cn";
import { buildNav } from "@/lib/nav";

export function MobileNav({
  viewer,
  active,
}: {
  viewer: Viewer | null;
  active?: string;
}) {
  const [menuOpen, setMenuOpen] = useState(false);
  const groups = buildNav(viewer);
  const bottomItems = [
    { key: "beranda", label: "Beranda", href: "/", icon: Home },
    { key: "karya", label: "Karya", href: "/karya", icon: LayoutGrid },
    viewer
      ? { key: "notifikasi", label: "Notifikasi", href: "/notifikasi", icon: Bell }
      : { key: "masuk", label: "Masuk", href: "/masuk", icon: LogIn },
    ...(viewer
      ? [{ key: "studio", label: "Studio", href: "/studio", icon: PenLine }]
      : []),
  ];

  return (
    <>
      <header className="fixed inset-x-0 top-0 z-30 flex h-[52px] items-center justify-between border-b border-border bg-background/90 px-3 backdrop-blur md:hidden">
        {viewer ? (
          <Button
            variant="ghost"
            size="icon"
            className="size-11"
            aria-label="Buka menu"
            onClick={() => setMenuOpen(true)}
          >
            <UserAvatar
              name={viewer.displayName}
              seed={viewer.id}
              src={viewer.avatarUrl}
              size="sm"
            />
          </Button>
        ) : (
          <Button asChild variant="ghost" className="h-11 px-4">
            <Link href="/masuk">Masuk</Link>
          </Button>
        )}
        <Link
          href="/"
          aria-label="Grafikarsa, ke beranda"
          className="absolute left-1/2 flex size-8 -translate-x-1/2 items-center justify-center rounded-[10px] bg-foreground text-sm font-extrabold text-background"
        >
          G
        </Link>
        <Link
          href="/cari"
          aria-label="Cari"
          className="flex size-11 items-center justify-center rounded-full hover:bg-muted"
        >
          <Search aria-hidden="true" className="size-5" />
        </Link>
      </header>

      <Drawer
        open={menuOpen}
        onOpenChange={setMenuOpen}
        direction="left"
      >
        <DrawerContent>
          <DrawerHeader className="text-left">
            <DrawerTitle>Menu</DrawerTitle>
            <DrawerDescription className="sr-only">
              Navigasi utama Grafikarsa
            </DrawerDescription>
          </DrawerHeader>

          <div className="min-h-0 flex-1 overflow-y-auto px-3 pb-4">
            {viewer ? (
              <Link
                href={`/@${viewer.username}`}
                onClick={() => setMenuOpen(false)}
                className="mb-4 flex items-center gap-3 rounded-2xl bg-muted p-3 hover:bg-border"
              >
                <UserAvatar
                  name={viewer.displayName}
                  seed={viewer.id}
                  src={viewer.avatarUrl}
                  size="md"
                />
                <span className="min-w-0">
                  <span className="block truncate text-sm font-bold">
                    {viewer.displayName}
                  </span>
                  <span className="block truncate text-[13px] text-foreground-muted">
                    @{viewer.username}
                  </span>
                </span>
              </Link>
            ) : null}

            <nav aria-label="Navigasi utama" className="flex flex-col gap-4">
              {groups.map((group) => (
                <div key={group.key}>
                  {group.label ? (
                    <p className="mb-1 px-3 text-[13px] font-semibold text-foreground-muted">
                      {group.label}
                    </p>
                  ) : null}
                  <ul className="flex flex-col gap-1">
                    {group.items.map((item) => {
                      const isActive = item.key === active;

                      return (
                        <li key={item.key}>
                          <Link
                            href={item.href}
                            onClick={() => setMenuOpen(false)}
                            aria-current={isActive ? "page" : undefined}
                            className={cn(
                              "flex h-11 items-center gap-3 rounded-full px-3 text-[15px] hover:bg-muted",
                              isActive ? "font-bold" : "font-normal",
                            )}
                          >
                            <item.icon
                              aria-hidden="true"
                              className="size-5 shrink-0"
                              strokeWidth={isActive ? 2.5 : 2}
                            />
                            <span>{item.label}</span>
                          </Link>
                        </li>
                      );
                    })}
                  </ul>
                </div>
              ))}
            </nav>
          </div>

          <div className="border-t border-border p-3">
            {viewer ? (
              <Link
                href="/keluar"
                onClick={() => setMenuOpen(false)}
                className="flex h-11 items-center rounded-full px-3 text-[15px] font-semibold hover:bg-muted"
              >
                Keluar
              </Link>
            ) : (
              <Button asChild className="w-full">
                <Link href="/masuk" onClick={() => setMenuOpen(false)}>
                  Masuk
                </Link>
              </Button>
            )}
          </div>
        </DrawerContent>
      </Drawer>

      <nav
        aria-label="Navigasi bawah"
        className="fixed inset-x-0 bottom-0 z-30 border-t border-border bg-background/95 backdrop-blur md:hidden"
      >
        <ul
          className={cn(
            "grid h-16",
            viewer ? "grid-cols-4" : "grid-cols-3",
          )}
        >
          {bottomItems.map((item) => {
            const isActive = item.key === active;

            return (
              <li key={item.key}>
                <Link
                  href={item.href}
                  aria-current={isActive ? "page" : undefined}
                  className={cn(
                    "flex h-16 flex-col items-center justify-center gap-1 text-[11px]",
                    isActive
                      ? "font-bold text-foreground"
                      : "text-foreground-muted",
                  )}
                >
                  <item.icon
                    aria-hidden="true"
                    className="size-6"
                    strokeWidth={isActive ? 2.5 : 2}
                  />
                  <span>{item.label}</span>
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>

      {viewer ? (
        <Button
          asChild
          size="icon"
          className="fixed right-4 bottom-20 z-40 size-14 rounded-full shadow-lg md:hidden"
        >
          <Link href="/studio?baru=1" aria-label="Buat karya">
            <Plus aria-hidden="true" className="size-7" />
          </Link>
        </Button>
      ) : null}
    </>
  );
}
