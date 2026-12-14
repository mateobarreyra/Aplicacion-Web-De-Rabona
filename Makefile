.PHONY: generate db-schema test test-api run-app
.ONESHELL:

PATH := $(PATH):$(shell go env GOPATH)/bin

DB_USER := postgres
DB_PASS := Gtr4tt44
DB_HOST := localhost
DB_PORT := 5432
DB_NAME := derabona_db
DB_TEST_NAME := derabona_test

DB_URL := postgres://$(DB_USER):$(DB_PASS)@$(DB_HOST):$(DB_PORT)/$(DB_NAME)?sslmode=disable
DB_TEST_URL := postgres://$(DB_USER):$(DB_PASS)@$(DB_HOST):$(DB_PORT)/$(DB_TEST_NAME)?sslmode=disable

generate:
	sqlc generate
	templ generate

db-schema:
	PGPASSWORD=$(DB_PASS) psql -h $(DB_HOST) -U $(DB_USER) -d $(DB_NAME) -f DataBase/schema/schema.sql

test:
	@set -e
	# 1. Limpieza automática de la BD temporal al salir
	trap 'echo "\nLimpiando base de datos de test..."; PGPASSWORD=$(DB_PASS) psql -h $(DB_HOST) -U $(DB_USER) -d postgres -c "DROP DATABASE IF EXISTS $(DB_TEST_NAME);" > /dev/null 2>&1 || true' EXIT INT TERM

	echo "1. Generando código con sqlc y templ..."
	sqlc generate
	templ generate

	echo "2. Verificando PostgreSQL local y creando $(DB_TEST_NAME)..."
	until pg_isready -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) > /dev/null 2>&1; do
		sleep 1
	done
	PGPASSWORD=$(DB_PASS) psql -h $(DB_HOST) -U $(DB_USER) -d postgres -c "DROP DATABASE IF EXISTS $(DB_TEST_NAME);" > /dev/null
	PGPASSWORD=$(DB_PASS) psql -h $(DB_HOST) -U $(DB_USER) -d postgres -c "CREATE DATABASE $(DB_TEST_NAME);" > /dev/null
	PGPASSWORD=$(DB_PASS) psql -h $(DB_HOST) -U $(DB_USER) -d $(DB_TEST_NAME) -f DataBase/schema/schema.sql > /dev/null

	echo "3. Ejecutando tests de Go..."
	DATABASE_URL="$(DB_TEST_URL)" go test -v ./...

test-api:
	@set -e
	# 1. Registro de limpieza automática (detiene el servidor Go y borra la BD temporal)
	trap 'echo "\nDeteniendo servidor y limpiando $(DB_TEST_NAME)..."; kill $$SERVER_PID 2>/dev/null || true; PGPASSWORD=$(DB_PASS) psql -h $(DB_HOST) -U $(DB_USER) -d postgres -c "DROP DATABASE IF EXISTS $(DB_TEST_NAME);" > /dev/null 2>&1 || true' EXIT INT TERM

	echo "1. Generando código con sqlc y templ..."
	sqlc generate
	templ generate

	echo "2. Preparando base de datos temporal $(DB_TEST_NAME)..."
	until pg_isready -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) > /dev/null 2>&1; do
		sleep 1
	done
	PGPASSWORD=$(DB_PASS) psql -h $(DB_HOST) -U $(DB_USER) -d postgres -c "DROP DATABASE IF EXISTS $(DB_TEST_NAME);" > /dev/null
	PGPASSWORD=$(DB_PASS) psql -h $(DB_HOST) -U $(DB_USER) -d postgres -c "CREATE DATABASE $(DB_TEST_NAME);" > /dev/null
	PGPASSWORD=$(DB_PASS) psql -h $(DB_HOST) -U $(DB_USER) -d $(DB_TEST_NAME) -f DataBase/schema/schema.sql > /dev/null

	echo "3. Levantando el servidor web en Go en segundo plano..."
	DATABASE_URL="$(DB_TEST_URL)" go run main.go &
	SERVER_PID=$$!

	echo "4. Esperando a que el servidor HTTP responda en http://localhost:8080..."
	ready=0
	for i in $$(seq 1 15); do
		if curl -s http://localhost:8080/ > /dev/null; then
			echo "¡Servidor conectado y listo!"
			ready=1
			break
		fi
		sleep 1
	done
	if [ "$$ready" -ne 1 ]; then
		echo "Error: El servidor no respondió a tiempo."
		exit 1
	fi

	echo "5. Ejecutando suite Hurl (requests.hurl)..."
	hurl --test requests.hurl

run-app:
	@set -e
	echo "1. Generando código con sqlc y templ..."
	sqlc generate
	templ generate

	echo "2. Verificando conexión con PostgreSQL local ($(DB_NAME))..."
	until pg_isready -h $(DB_HOST) -p $(DB_PORT) -U $(DB_USER) > /dev/null 2>&1; do
		sleep 1
	done

	echo "3. Arrancando la aplicación en http://localhost:8080/ (Ctrl+C para salir)"
	DATABASE_URL="$(DB_URL)" go run main.go

monitoring-up:
	docker compose up -d prometheus grafana

monitoring-down:
	docker compose stop prometheus grafana