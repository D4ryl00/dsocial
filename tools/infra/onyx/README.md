# dSocial services for onyx-1

The dSocial indexer and the notification service for the onyx-1 testnet, on a server that runs Traefik (the
external network `traefik_default`, a certificate resolver).

- **indexer**: the dSocial indexer (`tools/indexer-service`) for the realm `gno.land/r/nym-berty000/social`, on
  `https://$INDEXER_HOST`. It reads the onyx-1 tx-indexer at `http://onyx-tx-indexer:8546/graphql/query`.
- **notification**: the notification service (`tools/notification-service`), on `https://$NOTIFICATION_HOST`,
  with its database in `./data/notification`.

The onyx-1 node and its tx-indexer are not here: they run on the same machine from Berty's infra repository
(`svc-ams-1/gno`), which creates the Docker network `gno-onyx` this stack joins. Start them first.

The images are built from this checkout: check out the ref to run (e.g. `feat/moderation` before it is merged)
and pull before `make up`.

## Run

```bash
cd tools/infra/onyx
cp .env.example .env   # set the two hostnames, and their DNS records
make up
```

Update: `git pull && make up`. The app's `onyx` preset (`mobile/src/constants/networks.ts`) uses the two hostnames.
