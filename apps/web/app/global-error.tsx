"use client";

export default function GlobalError({ reset }: { reset: () => void }) {
  return (
    <html lang="id">
      <body>
        <main>
          <h1>Terjadi kesalahan</h1>
          <p>Coba muat ulang halaman ini.</p>
          <button type="button" onClick={() => reset()}>
            Coba lagi
          </button>
        </main>
      </body>
    </html>
  );
}
