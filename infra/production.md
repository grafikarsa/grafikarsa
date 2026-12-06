# Stack produksi

Stack produksi rebuild Grafikarsa berjalan lewat Docker Compose di `infra/compose/prod.yml` dengan project
`grafikarsa-next`. Hanya Caddy yang membuka port, dan hanya di loopback host; TLS dipegang Nginx host.

## Layanan

| Layanan | Image | Jaringan | Keterangan |
|---|---|---|---|
| `caddy` | `caddy:2.11.9-alpine` | `edge`, `media` | Satu-satunya port host: `127.0.0.1:${GK_PROXY_PORT:-8081}` |
| `web` | `ghcr.io/grafikarsa/grafikarsa-web:${GK_IMAGE_TAG}` | `edge` | Next.js standalone, `:3000` |
| `api` | `ghcr.io/grafikarsa/grafikarsa-api:${GK_IMAGE_TAG}` | `edge`, `data` | API Go, `:8091` |
| `migrate` | image API | `data` | Profil `tools`, sekali jalan |
| `postgres` | `postgres:18.4-alpine` | `data` | Tanpa port host |
| `rustfs` | `rustfs/rustfs:1.0.4` | `data`, `media` | Tanpa port host; konsol internal hanya lewat SSH tunnel |

Semua layanan memakai `restart: unless-stopped`, `mem_limit`, log `json-file` 10 MB × 3, dan image
yang dikunci ke tag pasti. Caddy, web, api, dan migrate berjalan dengan filesystem read-only dan `/tmp`
sebagai tmpfs. Caddy juga memakai tmpfs `/config`; data Caddy disimpan di volume `caddydata`.

## Jaringan

Subnet tetap dipakai supaya daftar proxy tepercaya API pasti:

| Jaringan Docker | Subnet | Anggota | Alasan |
|---|---|---|---|
| `edge` | `172.30.10.0/24` | caddy, web, api | Jalur request dari luar |
| `media` | `172.30.11.0/24` | caddy, rustfs | Caddy hanya perlu membaca bucket publik |
| `data` | `172.30.12.0/24`, `internal: true` | api, migrate, postgres, rustfs | Tanpa akses internet; web tidak bisa menyentuh database atau storage |

```
internet ──443──> Nginx host ──127.0.0.1:8081──> caddy ─┬─> web:3000      (/*)
                                                         ├─> api:8091      (/api/*)
                                                         └─> rustfs:9000   (/media/*, hanya GET/HEAD bucket publik)

web ──> api:8091            render di server memanggil API lewat jaringan internal
api, migrate ──> postgres:5432, rustfs:9000
```

`GK_TRUSTED_PROXIES` di API diisi subnet `edge` (`172.30.10.0/24`), jadi hanya Caddy yang boleh mengirim
header proxy. Postgres dan RustFS tidak punya port yang dipublikasikan ke host; akses admin hanya lewat SSH tunnel.

## Uji lokal

Override `infra/compose/prod.local.yml` membangun image web dan api dari sumber repo, lalu menjalankan stack
produksi yang sama di project `grafikarsa-prodlocal`.

```sh
cp .env.prod.example .env.prod
# isi GK_SECRET_KEY, GK_ENCRYPTION_KEY, POSTGRES_PASSWORD, kredensial S3, dan GK_DATABASE_URL
# dengan nilai acak. Jangan commit .env.prod.

make prod-local-up    # build image, nyalakan stack, jalankan migrasi
curl -i http://127.0.0.1:8081/api/v1/health
curl -i http://127.0.0.1:8081/
make prod-local-down  # matikan stack dan hapus volume uji
```

Bucket dibuat manual satu kali. Untuk uji lokal, jalankan container AWS CLI di jaringan `data`
(container stack tidak membuka port S3 ke host):

```sh
set -a; . ./.env.prod; set +a

docker run --rm --network grafikarsa-prodlocal_data \
  -e AWS_ACCESS_KEY_ID="$GK_S3_ACCESS_KEY" \
  -e AWS_SECRET_ACCESS_KEY="$GK_S3_SECRET_KEY" \
  -e AWS_DEFAULT_REGION="$GK_S3_REGION" \
  amazon/aws-cli:2.40.1 --endpoint-url http://rustfs:9000 s3 mb "s3://$GK_S3_BUCKET_PUBLIC"

# izinkan baca objek publik
cat > /tmp/gk-public-policy.json <<'JSON'
{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::gk-public/*"]}]}
JSON
docker run --rm --network grafikarsa-prodlocal_data \
  -e AWS_ACCESS_KEY_ID="$GK_S3_ACCESS_KEY" \
  -e AWS_SECRET_ACCESS_KEY="$GK_S3_SECRET_KEY" \
  -e AWS_DEFAULT_REGION="$GK_S3_REGION" \
  -v /tmp/gk-public-policy.json:/policy.json:ro \
  amazon/aws-cli:2.40.1 --endpoint-url http://rustfs:9000 \
  s3api put-bucket-policy --bucket "$GK_S3_BUCKET_PUBLIC" --policy file:///policy.json
```

Bucket privat (`gk-private`) tidak perlu policy; hanya API yang mengaksesnya dengan kredensial.

## Deploy

Deploy dijalankan manual lewat `.github/workflows/deploy-production.yml` dengan input `tag` image
(`sha-<7 karakter>` atau `vX.Y.Z`). Workflow menarik image, menjalankan migrasi, menyalakan stack, lalu
memeriksa `http://127.0.0.1:${GK_PROXY_PORT:-8081}/api/v1/health` di server.

Sampai go-live, deploy **belum aktif** dan dilindungi tiga lapis:

1. Workflow hanya bisa dijalankan manual (`workflow_dispatch`), tidak pernah dari push atau tag.
2. Job hanya berjalan bila variabel repo `DEPLOY_ENABLED` bernilai `true`.
3. Job memakai environment `production` yang wajib disetujui owner; secret `PROD_SSH_*` hanya disimpan di
   environment itu.

Variabel `DEPLOY_ENABLED` dan seluruh secret `PROD_SSH_*` sengaja belum dibuat. Server produksi saat ini masih
menjalankan v1 dan tidak boleh tersentuh sebelum go-live.
