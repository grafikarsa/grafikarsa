"use client"

import {
  FlagIcon,
  LinkIcon,
  MoreHorizontalIcon,
  Trash2Icon,
} from "lucide-react"
import { toast } from "sonner"

import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from "@/components/ui/alert-dialog"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { Input } from "@/components/ui/input"
import { Label } from "@/components/ui/label"
import { RadioGroup, RadioGroupItem } from "@/components/ui/radio-group"
import {
  ResponsiveDialog,
  ResponsiveDialogClose,
  ResponsiveDialogContent,
  ResponsiveDialogTrigger,
} from "@/components/ui/responsive-dialog"
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select"
import { Switch } from "@/components/ui/switch"
import { Checkbox } from "@/components/ui/checkbox"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { Textarea } from "@/components/ui/textarea"

export function TabsDemo() {
  return (
    <Tabs defaultValue="terbaru">
      <TabsList aria-label="Contoh tab beranda">
        <TabsTrigger value="terbaru">Terbaru</TabsTrigger>
        <TabsTrigger value="mengikuti">Mengikuti</TabsTrigger>
        <TabsTrigger value="jurusanku">Jurusanku</TabsTrigger>
      </TabsList>
      <TabsContent
        value="terbaru"
        className="pt-3 text-[15px] text-foreground-muted"
      >
        Karya terbaru dari seluruh jurusan.
      </TabsContent>
      <TabsContent
        value="mengikuti"
        className="pt-3 text-[15px] text-foreground-muted"
      >
        Karya dari orang yang kamu ikuti.
      </TabsContent>
      <TabsContent
        value="jurusanku"
        className="pt-3 text-[15px] text-foreground-muted"
      >
        Karya dari jurusanmu.
      </TabsContent>
    </Tabs>
  )
}

export function FormDemo() {
  return (
    <div className="grid gap-6">
      <div className="grid gap-2">
        <Label htmlFor="contoh-judul">Judul karya</Label>
        <Input id="contoh-judul" placeholder="Misalnya, Poster Hemat Energi" />
      </div>

      <div className="grid gap-2">
        <Label htmlFor="contoh-judul-salah">Judul karya (contoh error)</Label>
        <Input
          id="contoh-judul-salah"
          aria-invalid
          aria-describedby="contoh-judul-salah-pesan"
          defaultValue="Poster"
        />
        <p
          id="contoh-judul-salah-pesan"
          className="text-[13px] font-medium text-danger-fg"
        >
          Judul minimal 5 karakter.
        </p>
      </div>

      <div className="grid gap-2">
        <Label htmlFor="contoh-ringkasan">Ringkasan</Label>
        <Textarea
          id="contoh-ringkasan"
          placeholder="Ceritakan singkat tentang karyamu."
        />
      </div>

      <div className="grid gap-2">
        <Label htmlFor="contoh-kelas">Kelas</Label>
        <Select defaultValue="x-rpl-1">
          <SelectTrigger id="contoh-kelas" aria-label="Kelas">
            <SelectValue placeholder="Pilih kelas" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="x-rpl-1">X RPL 1</SelectItem>
            <SelectItem value="xi-tkj-2">XI TKJ 2</SelectItem>
            <SelectItem value="xii-dkv-1">XII DKV 1</SelectItem>
          </SelectContent>
        </Select>
      </div>

      <div className="flex items-center justify-between gap-4">
        <Label htmlFor="contoh-notifikasi">Terima notifikasi</Label>
        <Switch id="contoh-notifikasi" defaultChecked />
      </div>

      <div className="flex items-center gap-2.5">
        <Checkbox id="contoh-setuju" defaultChecked />
        <Label htmlFor="contoh-setuju">Saya menyetujui ketentuan karya</Label>
      </div>

      <div className="grid gap-3">
        <p className="text-[13px] font-semibold text-foreground-muted">
          Jenis karya
        </p>
        <RadioGroup defaultValue="bebas">
          <div className="flex items-center gap-2.5">
            <RadioGroupItem id="contoh-jenis-bebas" value="bebas" />
            <Label htmlFor="contoh-jenis-bebas">Karya bebas</Label>
          </div>
          <div className="flex items-center gap-2.5">
            <RadioGroupItem id="contoh-jenis-proyek" value="proyek" />
            <Label htmlFor="contoh-jenis-proyek">Tugas proyek</Label>
          </div>
        </RadioGroup>
      </div>
    </div>
  )
}

export function DialogDemo() {
  return (
    <div className="flex flex-wrap gap-3">
      <ResponsiveDialog>
        <ResponsiveDialogTrigger asChild>
          <Button>Buka formulir</Button>
        </ResponsiveDialogTrigger>
        <ResponsiveDialogContent
          title="Tambah karya"
          description="Isi judul dan ringkasan singkat. Kamu bisa melengkapinya nanti."
          footer={
            <>
              <ResponsiveDialogClose asChild>
                <Button variant="secondary">Batal</Button>
              </ResponsiveDialogClose>
              <ResponsiveDialogClose asChild>
                <Button>Simpan</Button>
              </ResponsiveDialogClose>
            </>
          }
        >
          <div className="grid gap-4">
            <div className="grid gap-2">
              <Label htmlFor="dialog-judul">Judul</Label>
              <Input id="dialog-judul" placeholder="Judul karya" />
            </div>
            <div className="grid gap-2">
              <Label htmlFor="dialog-ringkasan">Ringkasan</Label>
              <Textarea
                id="dialog-ringkasan"
                placeholder="Ringkasan singkat"
              />
            </div>
          </div>
        </ResponsiveDialogContent>
      </ResponsiveDialog>

      <AlertDialog>
        <AlertDialogTrigger asChild>
          <Button variant="danger-outline">Hapus karya</Button>
        </AlertDialogTrigger>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Hapus karya ini?</AlertDialogTitle>
            <AlertDialogDescription>
              Karya akan dipindahkan ke sampah. Tindakan ini tidak bisa
              dibatalkan.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Batal</AlertDialogCancel>
            <AlertDialogAction>Hapus</AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

export function MenuDemo() {
  return (
    <div className="flex flex-wrap gap-3">
      <DropdownMenu>
        <DropdownMenuTrigger asChild>
          <Button variant="secondary">
            <MoreHorizontalIcon />
            Buka menu
          </Button>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start">
          <DropdownMenuItem>
            <LinkIcon />
            Salin tautan
          </DropdownMenuItem>
          <DropdownMenuItem>
            <FlagIcon />
            Laporkan
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem variant="danger">
            <Trash2Icon />
            Hapus
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>

      <Button
        variant="secondary"
        onClick={() => toast.success("Perubahan disimpan.")}
      >
        Tampilkan notifikasi
      </Button>
    </div>
  )
}
