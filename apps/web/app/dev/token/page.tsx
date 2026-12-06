import { notFound } from "next/navigation";

import { ThemeToggle } from "@/components/theme-toggle";
import { cn } from "@/lib/cn";

const neutralTokens = [
  { name: "background", className: "bg-background" },
  { name: "surface", className: "bg-surface" },
  { name: "muted", className: "bg-muted" },
  { name: "border", className: "bg-border" },
  { name: "foreground", className: "bg-foreground" },
  { name: "foreground-muted", className: "bg-foreground-muted" },
];

const statusBadges = [
  { label: "Draf", className: "bg-muted text-foreground" },
  { label: "Menunggu review", className: "bg-info-bg text-info-fg" },
  { label: "Perlu revisi", className: "bg-warning-bg text-warning-fg" },
  { label: "Tayang", className: "bg-success-bg text-success-fg" },
  { label: "Ditolak", className: "bg-danger-bg text-danger-fg" },
];

export default function TokenPage() {
  if (process.env.NODE_ENV === "production") {
    notFound();
  }

  return (
    <main className="mx-auto max-w-3xl px-4 py-12">
      <header>
        <h1 className="text-2xl font-extrabold tracking-tight">Grafikarsa</h1>
        <p className="mt-2 text-[15px] text-foreground-muted">
          Fondasi web rebuild · token design system
        </p>
      </header>

      <section className="mt-10">
        <h2 className="text-[17px] font-bold">Token netral</h2>
        <div className="mt-4 grid grid-cols-2 gap-4 sm:grid-cols-3">
          {neutralTokens.map((token) => (
            <div key={token.name}>
              <div
                className={cn(
                  "h-16 rounded-lg border border-border",
                  token.className,
                )}
              />
              <p className="mt-2 text-[13px] font-semibold text-foreground-muted">
                --{token.name}
              </p>
            </div>
          ))}
        </div>
      </section>

      <section className="mt-10">
        <h2 className="text-[17px] font-bold">Badge status</h2>
        <div className="mt-4 flex flex-wrap gap-2">
          {statusBadges.map((badge) => (
            <span
              key={badge.label}
              className={cn(
                "inline-flex items-center rounded-full px-3 py-1 text-[13px] font-semibold",
                badge.className,
              )}
            >
              {badge.label}
            </span>
          ))}
        </div>
      </section>

      <section className="mt-10">
        <h2 className="text-[17px] font-bold">Tombol</h2>
        <div className="mt-4 flex flex-wrap gap-3">
          <button
            type="button"
            className="inline-flex h-10 items-center justify-center rounded-full bg-primary px-5 text-sm font-semibold text-primary-foreground transition-opacity hover:opacity-90"
          >
            Tombol utama
          </button>
          <button
            type="button"
            className="inline-flex h-10 items-center justify-center rounded-full border border-border-strong bg-background px-5 text-sm font-semibold text-foreground transition-colors hover:bg-muted"
          >
            Tombol sekunder
          </button>
        </div>
      </section>

      <section className="mt-10">
        <h2 className="text-[17px] font-bold">Tema</h2>
        <p className="mt-2 text-[15px] text-foreground-muted">
          Pilihan tema disimpan di perangkat ini dan mengikuti setelan sistem bila
          memilih Sistem.
        </p>
        <div className="mt-4">
          <ThemeToggle />
        </div>
      </section>
    </main>
  );
}
