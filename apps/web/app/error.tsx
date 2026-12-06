"use client";

import { Button } from "@/components/ui/button";

export default function ErrorPage({ reset }: { reset: () => void }) {
  return (
    <main className="flex min-h-dvh flex-col items-center justify-center gap-4 px-6 py-16 text-center">
      <h1 className="text-xl font-extrabold">Terjadi kesalahan</h1>
      <p className="text-[15px] text-foreground-muted">
        Coba muat ulang halaman ini.
      </p>
      <Button onClick={() => reset()}>Coba lagi</Button>
    </main>
  );
}
