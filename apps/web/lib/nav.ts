import {
  Bell,
  Building2,
  Flag,
  Folder,
  FolderPlus,
  Home,
  LayoutGrid,
  LayoutTemplate,
  PenLine,
  ShieldCheck,
  SlidersHorizontal,
  User,
  type LucideIcon,
} from "lucide-react";

import type { Capability } from "@/lib/api/gen/model";
import type { Viewer } from "@/lib/auth/viewer";

export type NavItem = {
  key: string;
  label: string;
  href: string;
  icon: LucideIcon;
};

export type NavGroup = {
  key: string;
  label?: string;
  items: NavItem[];
};

function can(viewer: Viewer | null, capability: Capability): boolean {
  return viewer?.capabilities.includes(capability) ?? false;
}

export function buildNav(viewer: Viewer | null): NavGroup[] {
  const groups: NavGroup[] = [
    {
      key: "utama",
      items: [
        { key: "beranda", label: "Beranda", href: "/", icon: Home },
        { key: "karya", label: "Karya", href: "/karya", icon: LayoutGrid },
        { key: "proyek", label: "Proyek", href: "/proyek", icon: Folder },
      ],
    },
  ];

  if (viewer) {
    groups.push({
      key: "akun",
      items: [
        {
          key: "notifikasi",
          label: "Notifikasi",
          href: "/notifikasi",
          icon: Bell,
        },
        { key: "studio", label: "Studio", href: "/studio", icon: PenLine },
        {
          key: "profil",
          label: "Profil",
          href: `/@${viewer.username}`,
          icon: User,
        },
        {
          key: "pengaturan",
          label: "Pengaturan",
          href: "/pengaturan/profil",
          icon: SlidersHorizontal,
        },
      ],
    });
  }

  if (can(viewer, "kelola_proyek")) {
    const items: NavItem[] = [
      {
        key: "kelola-proyek",
        label: "Kelola proyek",
        href: "/studio/proyek",
        icon: FolderPlus,
      },
    ];

    if (can(viewer, "template")) {
      items.push({
        key: "template",
        label: "Template",
        href: "/studio/template",
        icon: LayoutTemplate,
      });
    }

    groups.push({ key: "mengajar", label: "Mengajar", items });
  }

  if (can(viewer, "moderasi")) {
    const items: NavItem[] = [
      {
        key: "antrian-review",
        label: "Antrian review",
        href: "/moderasi",
        icon: ShieldCheck,
      },
    ];

    if (can(viewer, "laporan")) {
      items.push({
        key: "laporan",
        label: "Laporan",
        href: "/moderasi/laporan",
        icon: Flag,
      });
    }

    groups.push({ key: "moderasi", label: "Moderasi", items });
  }

  if (can(viewer, "admin")) {
    groups.push({
      key: "admin",
      items: [{ key: "admin", label: "Admin", href: "/admin", icon: Building2 }],
    });
  } else if (can(viewer, "kelola_jurusan")) {
    groups.push({
      key: "admin",
      items: [
        {
          key: "admin",
          label: "Kelola jurusan",
          href: "/admin",
          icon: Building2,
        },
      ],
    });
  }

  return groups;
}
