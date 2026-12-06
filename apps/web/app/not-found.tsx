import Link from "next/link";

export default function NotFound() {
  return (
    <main className="mx-auto flex min-h-dvh max-w-3xl flex-col items-start justify-center px-4 py-12">
      <h1 className="text-2xl font-extrabold tracking-tight">
        Halaman tidak ditemukan
      </h1>
      <p className="mt-2 text-[15px] text-foreground-muted">
        Halaman yang kamu cari tidak ada atau sudah dipindahkan.
      </p>
      <Link
        href="/"
        className="mt-6 inline-flex h-10 items-center justify-center rounded-full bg-primary px-5 text-sm font-semibold text-primary-foreground transition-opacity hover:opacity-90"
      >
        Kembali ke beranda
      </Link>
    </main>
  );
}
