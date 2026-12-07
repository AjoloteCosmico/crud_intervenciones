COMPOSE ?= docker compose

.PHONY: up down logs build test fmt migrate

up:
	$(COMPOSE) up --build

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f app

build:
	cd app && go build ./...

test:
	cd app && go test ./...

fmt:
	cd app && gofmt -w cmd internal

migrate:
	$(COMPOSE) run --rm app migrate
