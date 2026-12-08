# dSocial's onyx-1 services (indexer, notification). See README.md.
.PHONY: help up down restart logs ps

help:
	@echo "make up       build the images from this checkout and start the services"
	@echo "make down     stop them (the data in ./data stays)"
	@echo "make restart  down, then up"
	@echo "make logs     follow the logs"
	@echo "make ps       show the services"

up: .env
	@docker network inspect gno-onyx >/dev/null 2>&1 || { echo "no gno-onyx network: start the onyx tx-indexer first (svc-ams-1/gno, make up)"; exit 1; }
	docker compose up -d --build

down:
	docker compose down

restart: down up

logs:
	docker compose logs -f

ps:
	docker compose ps

.env:
	@echo "copy .env.example to .env and adjust it first"; exit 1
