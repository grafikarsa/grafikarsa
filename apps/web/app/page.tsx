import { LayoutGrid } from "lucide-react";

import { AppShell } from "@/components/layout/app-shell";
import { PageHeader } from "@/components/layout/page-header";
import { EmptyState } from "@/components/ui/empty-state";
import { getViewer } from "@/lib/auth/viewer";

export default async function HomePage() {
  const viewer = await getViewer();

  return (
    <AppShell
      viewer={viewer}
      active="beranda"
      aside={
        <div className="rounded-2xl bg-surface p-4">
          <p className="text-[15px] font-bold text-foreground">
            Grafikarsa sedang dibangun ulang.
          </p>
        </div>
      }
    >
      <PageHeader title="Beranda" />
      <EmptyState
        icon={LayoutGrid}
        title="Belum ada karya untuk ditampilkan"
        description="Feed beranda dibuat di M6."
      />
    </AppShell>
  );
}
