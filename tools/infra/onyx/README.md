# dSocial services for onyx-1

The tx-indexer, the dSocial indexer and the notification service for the onyx-1 testnet, on a server that runs
Traefik (the external network `traefik_default`, a certificate resolver). Nothing else: the chain is onyx-1's
public RPC.

- **tx-indexer**: reads every block of onyx-1 (from block 1: it has no starting height) into `./data/tx-indexer`.
  Not exposed. It fetches gently (`TX_INDEXER_MAX_SLOTS`, `TX_INDEXER_MAX_CHUNK_SIZE`): the public RPC blocks a
  client that sends too much at once.
- **indexer**: the dSocial indexer (`tools/indexer-service`) for the realm `gno.land/r/nym-berty000/social`, on
  `https://$INDEXER_HOST`.
- **notification**: the notification service (`tools/notification-service`), on `https://$NOTIFICATION_HOST`,
  with its database in `./data/notification`.

The indexer and notification images are built from this checkout: check out the ref to run (e.g. `feat/moderation`
before it is merged) and pull before `make up`.

## Run

```bash
git clone https://github.com/gnoverse/dsocial.git && cd dsocial/tools/infra/onyx
cp .env.example .env   # set the two hostnames, and their DNS records
make up
make sync              # the tx-indexer catches up with onyx-1; the indexer serves partial data until then
```

Update: `git pull && make up`. The app's `onyx` preset (`mobile/src/constants/networks.ts`) uses the two hostnames.
