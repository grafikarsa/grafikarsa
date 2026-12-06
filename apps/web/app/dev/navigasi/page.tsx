import Link from "next/link";
import { notFound } from "next/navigation";

import { AppShell } from "@/components/layout/app-shell";
import { PageHeader } from "@/components/layout/page-header";
import {
  AccountType,
  Lifecycle,
  type Capability,
} from "@/lib/api/gen/model";
import type { Viewer } from "@/lib/auth/viewer";
import { cn } from "@/lib/cn";

const ROLES = [
  { value: "tamu", label: "Tamu" },
  { value: "siswa", label: "Siswa" },
  { value: "guru", label: "Guru" },
  { value: "moderator", label: "Moderator" },
  { value: "koordinator", label: "Koordinator" },
  { value: "admin", label: "Admin" },
] as const;

type Role = (typeof ROLES)[number]["value"];
type SignedInRole = Exclude<Role, "tamu">;

const ALL_CAPABILITIES: Capability[] = [
  "kelola_proyek",
  "template",
  "moderasi",
  "laporan",
  "kelola_jurusan",
  "admin",
];

const VIEWERS = {
  siswa: {
    id: "0190f3a0-0000-7000-8000-000000000001",
    username: "siswa",
    displayName: "Siswa Contoh",
    avatarUrl: null,
    accountType: AccountType.siswa,
    lifecycle: Lifecycle.aktif,
    activationRequired: false,
    passwordChangeRequired: false,
    roles: [],
    capabilities: [],
  },
  guru: {
    id: "0190f3a0-0000-7000-8000-000000000002",
    username: "guru",
    displayName: "Guru Contoh",
    avatarUrl: null,
    accountType: AccountType.guru,
    lifecycle: Lifecycle.aktif,
    activationRequired: false,
    passwordChangeRequired: false,
    roles: [],
    capabilities: ["kelola_proyek", "template", "moderasi"],
  },
  moderator: {
    id: "0190f3a0-0000-7000-8000-000000000003",
    username: "moderator",
    displayName: "Moderator Contoh",
    avatarUrl: null,
    accountType: AccountType.siswa,
    lifecycle: Lifecycle.aktif,
    activationRequired: false,
    passwordChangeRequired: false,
    roles: [{ role: "moderator_konten" }],
    capabilities: ["moderasi", "laporan"],
  },
  koordinator: {
    id: "0190f3a0-0000-7000-8000-000000000004",
    username: "koordinator",
    displayName: "Koordinator Contoh",
    avatarUrl: null,
    accountType: AccountType.guru,
    lifecycle: Lifecycle.aktif,
    activationRequired: false,
    passwordChangeRequired: false,
    roles: [{ role: "koordinator_jurusan", majorCode: "rpl" }],
    capabilities: [
      "kelola_proyek",
      "template",
      "moderasi",
      "laporan",
      "kelola_jurusan",
    ],
  },
  admin: {
    id: "0190f3a0-0000-7000-8000-000000000005",
    username: "admin",
    displayName: "Admin Contoh",
    avatarUrl: null,
    accountType: AccountType.tendik,
    lifecycle: Lifecycle.aktif,
    activationRequired: false,
    passwordChangeRequired: false,
    roles: [{ role: "admin" }],
    capabilities: ALL_CAPABILITIES,
  },
} satisfies Record<SignedInRole, Viewer>;

export default async function NavigasiPage({
  searchParams,
}: {
  searchParams: Promise<{ peran?: string }>;
}) {
  if (process.env.NODE_ENV === "production") {
    notFound();
  }

  const params = await searchParams;
  const role = ROLES.find((item) => item.value === params.peran)?.value ?? "siswa";
  const viewer = role === "tamu" ? null : VIEWERS[role];

  return (
    <AppShell viewer={viewer}>
      <PageHeader title="Pratinjau navigasi" />
      <div className="border-b border-border px-4 py-3">
        <p className="text-[13px] text-foreground-muted">
          Pilih peran untuk melihat menu yang tampil. Data di halaman ini
          fiktif.
        </p>
        <div className="mt-3 flex flex-wrap gap-2">
          {ROLES.map((item) => {
            const isActive = item.value === role;

            return (
              <Link
                key={item.value}
                href={`/dev/navigasi?peran=${item.value}`}
                aria-current={isActive ? "page" : undefined}
                className={cn(
                  "inline-flex h-9 items-center rounded-full px-4 text-[13px] font-semibold",
                  isActive
                    ? "bg-foreground text-background"
                    : "bg-muted text-foreground hover:bg-border",
                )}
              >
                {item.label}
              </Link>
            );
          })}
        </div>
      </div>
      <div className="px-4 py-6 text-[15px] text-foreground-muted">
        {viewer
          ? `Navigasi untuk ${viewer.displayName} (@${viewer.username}) dengan wewenang: ${viewer.capabilities.length > 0 ? viewer.capabilities.join(", ") : "bawaan"}.`
          : "Navigasi untuk tamu yang belum masuk."}
      </div>
    </AppShell>
  );
}
