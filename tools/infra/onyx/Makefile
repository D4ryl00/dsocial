# dSocial's onyx-1 services (tx-indexer, indexer, notification). See README.md.
RPC ?= https://rpc.onyx.testnets.gno.land

.PHONY: help up down restart logs ps sync

help:
	@echo "make up       build the images from this checkout and start the services"
	@echo "make down     stop them (the data in ./data stays)"
	@echo "make restart  down, then up"
	@echo "make logs     follow the logs"
	@echo "make ps       show the services"
	@echo "make sync     the tx-indexer's height against onyx-1's"

up: .env
	docker compose up -d --build

down:
	docker compose down

restart: down up

logs:
	docker compose logs -f

ps:
	docker compose ps

sync:
	@printf "onyx-1:     "; curl -s $(RPC)/status | sed -n 's/.*"latest_block_height": *"\([0-9]*\)".*/\1/p'
	@printf "tx-indexer: "; docker compose exec -T tx-indexer wget -qO- --header 'Content-Type: application/json' \
		--post-data '{"query":"{ latestBlockHeight }"}' http://localhost:8546/graphql/query; echo

.env:
	@echo "copy .env.example to .env and adjust it first"; exit 1
