# Qué es: comandos para levantar el backend y manejar la base.
# Por qué: los mismos atajos del monorepo, ya sin el frontend.
# Lo uso en la raíz de CDATTG-WEB-BACK.
# @author Cristian Deysdayr Jiménez

DB_USER ?= cdattg
DB_NAME ?= cdattg_web
COMPOSE_VOLUME_PREFIX ?= cdattg_go
POSTGRES_VOLUME := $(COMPOSE_VOLUME_PREFIX)_postgres_data
COMPOSE_LOCAL := docker compose -f docker-compose.yml -f docker-compose.local.yml

.PHONY: docker-up docker-down docker-local-up docker-local-down docker-local-setup db-drop-recreate db-seed db-reset db-fresh help

docker-up:
	docker compose up -d --build

docker-local-setup:
	@test -f .env || cp .env.local.example .env

docker-local-up: docker-local-setup
	$(COMPOSE_LOCAL) up -d --build

docker-local-down:
	$(COMPOSE_LOCAL) down

docker-down:
	docker compose down
	-docker volume rm $(POSTGRES_VOLUME) 2>/dev/null || true

db-drop-recreate:
	docker compose exec -T postgres psql -U $(DB_USER) -d postgres -c "DROP DATABASE IF EXISTS $(DB_NAME);"
	docker compose exec -T postgres psql -U $(DB_USER) -d postgres -c "CREATE DATABASE $(DB_NAME);"

db-seed:
	docker compose run --rm --entrypoint /app/seed backend

db-reset: docker-down docker-up
	@echo "Esperando a Postgres..."
	@sleep 5
	$(MAKE) db-seed

db-fresh: db-drop-recreate db-seed

help:
	@echo "  make docker-local-up    - Stack local"
	@echo "  make docker-local-down  - Detener stack local"
	@echo "  make docker-up          - Levantar API, Postgres y bot Sofia"
	@echo "  make docker-down        - Parar y borrar volumen de Postgres"
	@echo "  make db-seed            - Migraciones y seeders"
	@echo "  make db-fresh           - Recrear la base y sembrar"
	@echo "  make db-reset           - Borrar volumen, levantar y sembrar"
