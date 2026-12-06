import { notFound } from "next/navigation"
import { InboxIcon, PlusIcon } from "lucide-react"

import { DialogDemo, FormDemo, MenuDemo, TabsDemo } from "./demo-client"

import { Badge } from "@/components/ui/badge"
import { Button } from "@/components/ui/button"
import { EmptyState } from "@/components/ui/empty-state"
import { Skeleton } from "@/components/ui/skeleton"
import { UserAvatar } from "@/components/ui/user-avatar"

const BUTTON_VARIANTS = [
  { value: "primary", label: "Utama" },
  { value: "secondary", label: "Sekunder" },
  { value: "ghost", label: "Tanpa latar" },
  { value: "danger", label: "Bahaya" },
  { value: "danger-outline", label: "Garis bahaya" },
] as const

const BUTTON_SIZES = [
  { value: "sm", label: "Kecil" },
  { value: "default", label: "Sedang" },
  { value: "lg", label: "Besar" },
  { value: "icon", label: "Ikon" },
  { value: "icon-sm", label: "Ikon kecil" },
] as const

const AVATARS = [
  { name: "Ayu Lestari", seed: "ayu-lestari", size: "sm", label: "24 px" },
  { name: "Bagas Pratama", seed: "bagas-pratama", size: "md", label: "40 px" },
  { name: "Citra Dewi", seed: "citra-dewi", size: "lg", label: "56 px" },
  { name: "Dimas Saputra", seed: "dimas-saputra", size: "xl", label: "134 px" },
] as const

function Section({
  title,
  children,
}: {
  title: string
  children: React.ReactNode
}) {
  return (
    <section className="rounded-2xl border border-border p-6">
      <h2 className="text-[17px] font-bold text-foreground">{title}</h2>
      <div className="mt-5">{children}</div>
    </section>
  )
}

export default function KomponenPage() {
  if (process.env.NODE_ENV === "production") {
    notFound()
  }

  return (
    <main className="mx-auto max-w-3xl px-4 py-12">
      <header>
        <h1 className="text-2xl font-extrabold tracking-tight">
          Galeri komponen
        </h1>
        <p className="mt-2 text-[15px] text-foreground-muted">
          Halaman ini hanya tersedia saat pengembangan untuk memeriksa komponen
          dasar sistem desain.
        </p>
      </header>

      <div className="mt-8 space-y-6">
        <Section title="Tombol">
          <div className="grid gap-5">
            {BUTTON_VARIANTS.map((variant) => (
              <div key={variant.value} className="grid gap-2">
                <p className="text-[13px] font-semibold text-foreground-muted">
                  {variant.label}
                </p>
                <div className="flex flex-wrap items-center gap-2">
                  {BUTTON_SIZES.map((size) => {
                    const isIconSize =
                      size.value === "icon" || size.value === "icon-sm"

                    return (
                      <Button
                        key={size.value}
                        variant={variant.value}
                        size={size.value}
                        aria-label={
                          isIconSize
                            ? `Tambah, ${variant.label}, ${size.label}`
                            : undefined
                        }
                      >
                        {isIconSize ? <PlusIcon /> : `Tombol ${size.label}`}
                      </Button>
                    )
                  })}
                  <Button variant={variant.value} disabled>
                    Nonaktif
                  </Button>
                </div>
              </div>
            ))}
          </div>
        </Section>

        <Section title="Lencana">
          <div className="flex flex-wrap gap-2">
            <Badge>Draf</Badge>
            <Badge variant="success">Tayang</Badge>
            <Badge variant="warning">Perlu revisi</Badge>
            <Badge variant="danger">Ditolak</Badge>
            <Badge variant="info">Menunggu review</Badge>
          </div>
        </Section>

        <Section title="Tab">
          <TabsDemo />
        </Section>

        <Section title="Avatar">
          <div className="flex flex-wrap items-end gap-6">
            {AVATARS.map((avatar) => (
              <div key={avatar.seed} className="flex flex-col items-center gap-2">
                <UserAvatar
                  name={avatar.name}
                  seed={avatar.seed}
                  size={avatar.size}
                />
                <p className="text-[13px] text-foreground-muted">
                  {avatar.name}
                </p>
                <p className="text-xs text-foreground-muted">{avatar.label}</p>
              </div>
            ))}
          </div>
        </Section>

        <Section title="Formulir">
          <FormDemo />
        </Section>

        <Section title="Dialog dan konfirmasi">
          <DialogDemo />
        </Section>

        <Section title="Menu dan notifikasi">
          <MenuDemo />
        </Section>

        <Section title="Kerangka muat">
          <div className="grid gap-4">
            <div className="flex items-start gap-3">
              <Skeleton className="size-10 rounded-full" />
              <div className="flex-1 space-y-2">
                <Skeleton className="h-4 w-2/3" />
                <Skeleton className="h-4 w-full" />
                <Skeleton className="h-4 w-4/5" />
              </div>
            </div>
            <Skeleton className="h-40 w-full" />
          </div>
        </Section>

        <Section title="Keadaan kosong">
          <EmptyState
            icon={InboxIcon}
            title="Belum ada karya"
            description="Karya yang kamu unggah akan muncul di sini."
            action={<Button variant="secondary">Unggah karya</Button>}
          />
        </Section>
      </div>
    </main>
  )
}
