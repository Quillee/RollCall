SHELL := /usr/bin/env bash

.DEFAULT_GOAL := dev

.PHONY: install dev dev-web dev-server build typecheck test fmt vet clean

# Exports server/.env (if present) into the shell that starts air; air itself does not load it.
RUN_AIR := cd server && if [ -f .env ]; then set -a; . ./.env; set +a; fi && air

install:
	yarn install

## Run frontend + backend together; Ctrl+C stops both.
dev:
	@trap 'kill 0' EXIT INT TERM; \
	yarn workspace web dev & \
	($(RUN_AIR)) & \
	wait

dev-web:
	yarn workspace web dev

## Rebuilds and restarts the server on save; see server/.air.toml.
dev-server:
	$(RUN_AIR)

build:
	yarn build
	go -C server build -o bin/server ./cmd/server

typecheck:
	yarn typecheck

test:
	go -C server test ./...

fmt:
	go -C server fmt ./...

vet:
	go -C server vet ./...

clean:
	rm -rf bin apps/web/dist
