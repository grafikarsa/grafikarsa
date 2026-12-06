.DEFAULT_GOAL := help

COMPOSE_DEV := docker compose --env-file .env -f infra/compose/dev.yml -p grafikarsa-dev
COMPOSE_PROD_LOCAL := docker compose --env-file .env.prod -f infra/compose/prod.yml -f infra/compose/prod.local.yml -p grafikarsa-prodlocal

.PHONY: help dev-init dev-up dev-down dev-reset generate migrate-new migrate-up migrate-down lint test check

help: ## Tampilkan daftar target yang tersedia
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "} {printf "  %-16s %s\n", $$1, $$2}'

dev-init: ## Buat .env dari .env.example dengan nilai acak
	@./scripts/dev-init.sh

.PHONY: api-run
api-run: ## Jalankan API di :8091
	cd apps/api && go run ./cmd/api

dev-up: ## Nyalakan Postgres dan RustFS dev
	@if [ ! -f .env ]; then \
		echo "Jalankan 'make dev-init' dulu." >&2; \
		exit 1; \
	fi
	@$(COMPOSE_DEV) up -d --wait
	@./scripts/dev-buckets.sh

dev-down: ## Matikan Postgres dan RustFS dev
	@$(COMPOSE_DEV) down

dev-reset: ## Hapus data dev lalu nyalakan ulang layanan dev
	@echo "Peringatan: semua data Postgres dan RustFS dev akan dihapus."
	@$(COMPOSE_DEV) down -v
	@$(MAKE) dev-up

.PHONY: web-dev
web-dev: ## Jalankan web di :3020
	pnpm --filter web dev

.PHONY: prod-local-up
prod-local-up: ## Uji stack produksi secara lokal (butuh .env.prod)
	@if [ ! -f .env.prod ]; then \
		echo "Berkas .env.prod belum ada. Salin dulu: cp .env.prod.example .env.prod, lalu isi nilainya." >&2; \
		exit 1; \
	fi
	GK_IMAGE_TAG=local $(COMPOSE_PROD_LOCAL) up -d --build --wait
	GK_IMAGE_TAG=local $(COMPOSE_PROD_LOCAL) run --rm migrate up

.PHONY: prod-local-down
prod-local-down: ## Matikan stack produksi lokal beserta volumenya
	GK_IMAGE_TAG=local $(COMPOSE_PROD_LOCAL) down -v

generate: ## Generate kode OpenAPI (Go dan web) serta sqlc
	cd apps/api && go generate ./internal/http/apigen/
	./apps/api/scripts/sqlc.sh
	@if [ -f apps/web/package.json ]; then pnpm --filter web api:generate; fi

.PHONY: generate-check typecheck contracts-check
generate-check: ## Pastikan kode hasil generate tidak basi
	$(MAKE) generate
	@git diff --exit-code || (echo "Kode hasil generate berubah. Jalankan 'make generate' dan commit hasilnya." >&2; exit 1)
	@test -z "$$(git status --porcelain --untracked-files=all)" || (git status --porcelain; echo "Ada file hasil generate yang belum di-commit." >&2; exit 1)

contracts-check: ## Lint OpenAPI dan validasi contoh skema block
	./scripts/contracts-check.sh

migrate-new: ## Buat file migrasi goose baru (name=<nama>)
	@test -n "$(name)" || (echo "Pakai: make migrate-new name=<nama>" >&2; exit 2)
	cd apps/api && go run ./cmd/migrate create $(name)
migrate-up: ## Jalankan migrasi di DB dev
	cd apps/api && go run ./cmd/migrate up
migrate-down: ## Batalkan migrasi terakhir di DB dev
	cd apps/api && go run ./cmd/migrate down

.PHONY: sqlc migrate-status
sqlc: ## Generate kode sqlc dari db/queries
	./apps/api/scripts/sqlc.sh
migrate-status: ## Status migrasi di DB dev
	cd apps/api && go run ./cmd/migrate status

.PHONY: seed
seed: ## Isi data awal (idempoten)
	cd apps/api && go run ./cmd/migrate seed

.PHONY: admin-create
admin-create: ## Buat admin pertama: make admin-create NAME="Nama" USERNAME=admin.sekolah
	@test -n "$(NAME)" -a -n "$(USERNAME)" || (echo 'Pakai: make admin-create NAME="Nama Admin" USERNAME=admin.sekolah' >&2; exit 2)
	cd apps/api && go run ./cmd/admin create --name "$(NAME)" --username "$(USERNAME)"

typecheck: ## Typecheck web
	pnpm --filter web typecheck

lint: ## Jalankan golangci-lint, ESLint, dan lint OpenAPI
	@command -v golangci-lint >/dev/null || (echo "golangci-lint belum terpasang (lihat apps/api/README.md)." >&2; exit 1)
	cd apps/api && golangci-lint run ./...
	pnpm --filter web lint
	$(MAKE) contracts-check

test: ## Jalankan test Go (termasuk integrasi)
	cd apps/api && go test -race -count=1 ./...

check: ## Generate tanpa perubahan, lint, typecheck, dan test (yang dijalankan CI)
	$(MAKE) generate-check
	$(MAKE) lint
	$(MAKE) typecheck
	$(MAKE) test
