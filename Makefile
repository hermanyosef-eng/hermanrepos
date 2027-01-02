.PHONY: up down logs ps build seed test test-unit test-integration reset

up: .env ## Build & jalankan seluruh stack
	docker compose up -d --build --wait

.env:
	cp .env.example .env

down: ## Hentikan stack (data tetap tersimpan)
	docker compose down

logs:
	docker compose logs -f --tail=100

ps:
	docker compose ps

build:
	docker compose build

seed: ## Muat data demo dan simulasi dari docs/seed (aman diulang). Urutannya penting: akun, space, booking
	docker compose exec auth-service ./server seed
	docker compose exec space-service ./server seed
	docker compose exec booking-service ./server seed

test: test-unit

test-unit: ## Unit test seluruh service Go dan frontend, tanpa Docker
	node scripts/test.mjs unit

test-integration: .env ## Keenam service diuji dengan database dan vhost khusus lockinspace_test; data dev aman
	docker compose up -d --wait postgres rabbitmq
	node scripts/test.mjs integration

migrate-inbox: ## Sekali saja: salin chat, notifikasi, dan tiket dari auth_db ke inbox_db (auth_db tidak diubah)
	docker compose exec -T postgres sh < scripts/migrate-inbox.sh
	-docker compose exec -T rabbitmq rabbitmqctl delete_queue auth-service.inbox

reset: ## PERINGATAN: menghapus seluruh data database dan file upload lokal
	docker compose down -v

backup: ## Backup semua database sekarang juga ke ./backups
	docker compose exec db-backup sh /scripts/backup.sh once

restore: ## Pulihkan satu database, isinya DIGANTI: make restore DB=auth_db FILE=auth_db-YYYYMMDD-HHMMSS.dump
	docker compose exec db-backup sh /scripts/restore.sh $(DB) $(FILE)
