# API

> Bagian dari [prd.md](prd.md). Kontrak resmi: [`packages/contracts/openapi.yaml`](../packages/contracts/openapi.yaml).
> Kontrak ditulis bertahap per milestone; daftar di bawah adalah rencana lengkap fase 1.

## 1. Konvensi

| Hal | Aturan |
|---|---|
| Basis | `https://grafikarsa.com/api/v1` |
| Format | JSON, field `camelCase`, waktu ISO 8601 UTC |
| ID | UUID; URL publik memakai `username` dan `slug` |
| Sesi | Cookie `__Host-gk_session` (`HttpOnly`, `Secure`, `SameSite=Lax`) |
| CSRF | Cookie `__Host-gk_csrf` + header `X-CSRF-Token` dengan nilai sama, wajib untuk `POST`/`PUT`/`PATCH`/`DELETE` |
| Paginasi | Kursor: `?limit=20&cursor=…` → `{ "items": [...], "nextCursor": "…" \| null }` |
| Error | `application/problem+json` (RFC 9457) dengan `code` dan `title` berbahasa Indonesia; error validasi menyertakan `errors: [{ field, message }]` |
| Tidak berwenang | **404**, termasuk endpoint pengelola. 401 hanya bila belum masuk pada endpoint yang wajib masuk |
| Flag penonton | Respons sumber daya menyertakan `viewer` berisi izin untuk penonton saat ini (mis. `canEdit`, `canReview`) |
| Batas | 429 + header `Retry-After` |
| Pelacakan | Setiap respons punya header `X-Request-Id` |

Kode error yang dipakai lintas endpoint:

| `code` | HTTP | Arti |
|---|---|---|
| `UNAUTHENTICATED` | 401 | Belum masuk |
| `ACTIVATION_REQUIRED` | 403 | Akun wajib aktivasi dulu |
| `PASSWORD_CHANGE_REQUIRED` | 403 | Wajib ganti password sementara |
| `CSRF_FAILED` | 403 | Token CSRF tidak cocok |
| `NOT_FOUND` | 404 | Tidak ada, atau tidak berwenang melihat |
| `VALIDATION_FAILED` | 422 | Isi request tidak valid |
| `CONFLICT` | 409 | Bentrok data (mis. username dipakai) |
| `STALE_VERSION` | 409 | `lockVersion` sudah usang (diubah di tab lain) |
| `ALREADY_DECIDED` | 409 | Kasus review sudah diputuskan orang lain |
| `RATE_LIMITED` | 429 | Terlalu banyak percobaan |
| `NOT_IMPLEMENTED` | 501 | Endpoint sudah ada di kontrak tetapi belum dibuat |

## 2. Rencana endpoint fase 1

**Autentikasi** (M1)

| Metode dan path | Keterangan |
|---|---|
| `POST /auth/login` | Masuk dengan username/NIS/NIP/email + password |
| `POST /auth/logout` | Keluar dari sesi ini |
| `GET /auth/session` | Penonton saat ini (atau `null`), status aktivasi, wewenang |
| `POST /auth/activation` | Aktivasi: password baru, username (opsional), mengembalikan 8 recovery code |
| `POST /auth/password` | Ganti password (butuh password lama, atau mode wajib ganti) |
| `POST /auth/recovery` | Reset password dengan recovery code |
| `POST /auth/recovery-codes` | Buat ulang recovery code |
| `GET /auth/sessions` · `DELETE /auth/sessions/{id}` · `POST /auth/sessions/revoke-others` | Kelola sesi |
| `POST /auth/email/verification` · `POST /auth/email/verify` | Verifikasi email (hanya bila SMTP aktif) |
| `POST /auth/password/forgot` · `POST /auth/password/reset` | Lupa password lewat email (hanya bila SMTP aktif dan email terverifikasi) |

**Akun sendiri** (M1, M3): `GET /me` · `PATCH /me/profile` · `PATCH /me/account` · `PUT /me/social-links` ·
`GET|PATCH /me/preferences` · `GET|PATCH /me/notification-preferences` · `GET /me/feedback`

**Pengguna dan grup** (M3, M6): `GET /users` · `GET /users/{username}` · `GET /users/{username}/followers` ·
`GET /users/{username}/following` · `PUT|DELETE /users/{username}/follow` · `GET /users/{username}/works` ·
`GET /majors` · `GET /majors/{code}` · `GET /classes/{slug}` · `GET /classes/{slug}/members`

**Media** (M2): `POST /media` (multipart, streaming) · `GET /media/{id}` (status dan metadata) ·
`GET /media/{id}/content` (file privat, dicek aksesnya)

**Karya** (M4, M6)

| Metode dan path | Keterangan |
|---|---|
| `GET /works` | Katalog: filter jurusan, kelas, proyek, tag; urut `terbaru`/`populer_7h`/`populer_30h`/`populer` |
| `GET /users/{username}/works/{slug}` | Detail karya (redirect bila slug/username lama) |
| `POST /studio/works` | Buat karya (bebas atau untuk proyek, template opsional) |
| `GET /studio/works` · `GET /studio/works/{id}` | Karya sendiri per status, detail untuk editor |
| `PATCH /studio/works/{id}/draft` | Simpan versi terbuka (wajib `lockVersion`) |
| `POST /studio/works/{id}/submit` · `/withdraw` | Kirim review, tarik kembali |
| `POST /studio/works/{id}/revision` · `DELETE /studio/works/{id}/revision` | Buat revisi dari versi tayang, buang revisi |
| `POST /studio/works/{id}/archive` · `/unarchive` · `DELETE /studio/works/{id}` | Arsip, buka arsip, hapus lunak |
| `PUT\|DELETE /works/{id}/appreciation` · `PUT\|DELETE /works/{id}/save` · `GET /works/{id}/appreciations` | Apresiasi, simpan |
| `POST /works/{id}/views` | Catat tayangan |
| `GET\|POST /works/{id}/comments` · `PATCH\|DELETE /comments/{id}` | Komentar |
| `POST /reports` | Laporkan karya, komentar, atau profil |

**Proyek dan template** (M4): `GET /projects` · `GET /projects/{slug}` · `GET /projects/{slug}/works` · `GET /templates` ·
`GET /templates/{id}` · `POST|PATCH /studio/projects…` · `GET /studio/projects/{id}/submissions` ·
`POST /studio/projects/{id}/reminders` · `PUT /studio/projects/{id}/reviewers` · `POST|PATCH /studio/templates…`

**Moderasi** (M5): `GET /moderation/queue` · `GET /moderation/cases/{id}` · `POST /moderation/cases/{id}/open` ·
`POST /moderation/cases/{id}/notes` · `POST /moderation/cases/{id}/decision` · `POST /moderation/works/{id}/takedown` ·
`GET /moderation/reports` · `POST /moderation/reports/{id}/resolve`

**Penemuan dan notifikasi** (M6): `GET /feed?tab=terbaru|mengikuti|jurusanku` · `GET /search?q=&type=` · `GET /tags` ·
`GET /notifications` · `GET /notifications/unread-count` · `POST /notifications/read`

**Masukan** (M6): `POST /feedback`

**Admin** (M1, M7; semua 404 bagi yang tidak berwenang)

| Area | Endpoint |
|---|---|
| Pengguna | `GET|POST /admin/users` · `GET|PATCH /admin/users/{id}` · `POST /admin/users/{id}/reset-password` · `POST /admin/users/{id}/deactivate` · `/reactivate` |
| Wewenang | `GET /admin/roles` · `POST /admin/roles` · `DELETE /admin/roles/{grantId}` |
| Impor | `POST /admin/imports` (unggah) · `GET /admin/imports/{id}` (pratinjau) · `POST /admin/imports/{id}/commit` |
| Akademik | `…/admin/majors` · `…/admin/academic-years` · `…/admin/classes` · `…/admin/teaching-assignments` |
| Kenaikan kelas | `POST /admin/promotions` · `GET /admin/promotions/{id}` · `PATCH /admin/promotions/{id}/items` · `POST /admin/promotions/{id}/schedule` · `/execute` · `/rollback` |
| Konten | `GET /admin/works` · `POST /admin/works/{id}/restore` · `…/admin/tags` · `PATCH /admin/groups/{type}/{id}` |
| Masukan | `GET /admin/feedback` · `PATCH /admin/feedback/{id}` |
| Pengaturan | `GET|PATCH /admin/settings` · `GET|PUT /admin/smtp` · `POST /admin/smtp/test` |
| Audit | `GET /admin/audit` |

**Operasional**: `GET /health` (tanpa detail), detail kesehatan dan metrik hanya dari jaringan internal.
