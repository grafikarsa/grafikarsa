import Link from "next/link";

import { AppShell } from "@/components/layout/app-shell";
import { PageHeader } from "@/components/layout/page-header";
import { Button } from "@/components/ui/button";
import { getViewer } from "@/lib/auth/viewer";

export default async function NotFound() {
  const viewer = await getViewer();

  return (
    <AppShell viewer={viewer}>
      <PageHeader title="Halaman tidak ditemukan" />
      <div className="flex flex-col items-center gap-4 px-6 py-16 text-center">
        <p className="text-[15px] text-foreground-muted">
          Halaman ini tidak ada atau kamu tidak punya akses.
        </p>
        <Button asChild>
          <Link href="/">Ke beranda</Link>
        </Button>
      </div>
    </AppShell>
  );
}
