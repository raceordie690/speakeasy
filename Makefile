SHELL := /bin/bash

DATABASE_URL ?= postgres://speakeasy:speakeasy@localhost:5432/speakeasy?sslmode=disable

.PHONY: dev test lint migrate build web-dev web-build sqlc

## dev: run the API server against the compose Postgres
dev:
	DATABASE_URL="$(DATABASE_URL)" go run ./cmd/speakeasy

## web-dev: run the Vite dev server (proxies /api to :8080)
web-dev:
	cd web && npm run dev

## test: run all Go tests (integration tests need TEST_DATABASE_URL)
test:
	go test ./...

## lint: vet Go code and typecheck the frontend
lint:
	go vet ./...
	@if [ -d web/node_modules ]; then cd web && npx tsc --noEmit; else echo "web/node_modules missing — skipping tsc"; fi

## migrate: apply migrations to DATABASE_URL
migrate:
	go run ./cmd/speakeasy -migrate-only

## sqlc: regenerate typed queries
sqlc:
	cd internal/store && sqlc generate

## build: build the production binary with the embedded frontend
build: web-build
	rm -rf internal/webdist/dist
	cp -r web/dist internal/webdist/dist
	go build -tags embedweb -o bin/speakeasy ./cmd/speakeasy

web-build:
	cd web && npm ci && npm run build
