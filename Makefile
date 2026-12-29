SHELL := /bin/sh

.PHONY: up down logs test migrate-status migrate-down

up:
	docker compose up --build -d

down:
	docker compose down

logs:
	docker compose logs -f api db

test:
	cd api && go test ./...

migrate-status:
	cd api && go run ./cmd/api migrate status

migrate-down:
	cd api && go run ./cmd/api migrate down