# Moderation — onyx-1 deployment (plan 4) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Everything dSocial needs on onyx-1 is ready and tested on the Berty server first, so that deploying the moderation library and the realm on onyx-1 is the last step.

**Architecture:** The app's `onyx` preset gets its services and a guest feed account of its own. The Berty server runs this tree's gnodev (new realm path) plus a tx-indexer, the dSocial indexer and the notification service that follow onyx-1. The whole moderation path is tested on the Berty server. The onyx deployment is prepared up to the broadcast (tests, lint, signer, simulated gas, editorial account), then done only on the user's go: two `gnokey maketx addpkg` signed with Berty's key by the user, then an end-to-end run on onyx-1.

**Tech Stack:** Gno (toolchain pinned in the root `Makefile` to onyx-1's release `v1.8.1-rc.1`), gnokey, Docker Compose + Traefik, Go services in `tools/`, Expo / TypeScript (`node --test`).

**Spec:** `docs/superpowers/specs/2026-12-04-ugc-moderation-design.md` (§11) and `docs/superpowers/plans/2026-12-04-moderation-followups.md` ("For plan 4"), with the decisions below.

## Decisions (user, 2026-12-08)

- **Order: test on the Berty server first; the onyx-1 deployment comes last**, once everything else is ready and checked (Tasks 1 to 5). Task 6 starts only on the user's explicit go.
- The onyx services run on the **Berty server**, all of them our own: a tx-indexer reading onyx-1, the dSocial indexer, the notification service. The public onyx tx-indexer is not used.
- The guest feed on onyx-1 is an editorial account held by Berty: `g1hgtc8gdlz0d4s22qes5fs5aszcp6w7u2h3y298`. On 2026-12-08 it has no account on onyx-1 yet (never funded, no name). Other networks keep gnodev's test1.
- The user signs every deploy and admin act with **gnokey on this Mac**, in their own terminal (a `!` command has no TTY for the password prompt), and pastes the output back.
- The Berty server's gnodev is **redeployed in this plan** (Task 3).

## Global Constraints

- Library path `gno.land/p/nym-berty000/moderation/v0`, realm path `gno.land/r/nym-berty000/social`, on every network. The library goes live **before** the realm is submitted.
- `initialAdmin` in `realm/moderation.gno` must read `g1qynsu9dwj9lq0m5fkje7jh6qy3md80ztqnshhm` in any tree that is deployed, and `realm/gnomod.toml` must read `module = "gno.land/r/nym-berty000/social"` (`make gno.integration` patches both while it runs).
- A package deployed on onyx-1 cannot be fixed: treat each onyx `addpkg` as one-shot. The tree deployed on onyx is the one tested on the Berty server (same commit for `moderation/` and `realm/`).
- Sign only with the gnokey built from the pinned commit (`.gno/bin/gnokey`); older signers are refused by onyx (`tx decode error`).
- onyx-1: RPC `https://rpc.onyx.testnets.gno.land:443`, chain id `onyx-1`, gnoweb `https://onyx.testnets.gno.land`, gas price `1ugnot/1000gas`. Berty's account holds ~598 GNOT there (2026-12-08); the namespace `nym-berty000` is already authorized for it.
- Berty server: RPC `https://api.gno.berty.io`, chain id `dev`, indexer `https://indexer.gno.berty.io`.
- Public hostnames for the onyx services: `indexer-onyx.gno.berty.io` and `notification-onyx.gno.berty.io` (Claude's proposal; the user may change them). The onyx tx-indexer is not exposed publicly.
- Claude never runs gnokey with the user's keys and never reads a keystore. Claude checks on-chain state with the gnomcp read tools.

## Review Focus

- **A stored custom network has no guest feed field** (persisted before this change): the guest still reads test1's feed, nothing crashes. Task 1's test pins it.
- **A redeployed Berty gnodev starts a new chain**: its tx-indexer must start again from scratch (the existing entrypoint does), and the old `r/berty/social` posts are gone. Task 3 checks the Berty indexer answers for the new path.
- **The onyx tx-indexer syncs ~1.7 M blocks from the public RPC**, slowly or throttled: started in Task 3 so it has caught up before the deployment; Task 5 checks its height against the chain.
- **The moderator page's `-gas-wanted 50000000` is too low**: Task 4 runs its commands verbatim on the Berty server; Task 6 runs an admin act and Task 7 moderator acts with the same values on onyx-1.
- **A package parks instead of going live** (the realm submitted while the library is still parked, or a check fails at enable): Task 6 checks `package_status` after each submission and does not submit the realm until the library reads `live`.

---

### Task 1: The app on onyx-1: services and guest feed

**Files:**
- Create: `mobile/src/constants/guest-feed.ts`
- Test: `mobile/src/constants/__tests__/guest-feed.test.ts`
- Modify: `mobile/src/constants/networks.ts`
- Modify: `mobile/redux/features/accountSlice.ts:23-47`

**Interfaces:**
- Produces: `Network.guestFeed?: string` (bech32 address whose home feed a guest reads; absent means gnodev's test1), and `guestFeedAddress(network: { guestFeed?: string }): string` and `GNODEV_TEST1` in `guest-feed.ts`.

- [ ] **Step 1: Write the failing tests**

```ts
import assert from "node:assert/strict";
import { test } from "node:test";
import { GNODEV_TEST1, guestFeedAddress } from "../guest-feed.ts";

test("a network with a guest feed account uses it", () => {
  assert.equal(
    guestFeedAddress({ guestFeed: "g1hgtc8gdlz0d4s22qes5fs5aszcp6w7u2h3y298" }),
    "g1hgtc8gdlz0d4s22qes5fs5aszcp6w7u2h3y298"
  );
});

test("a network without one, as a stored custom network, uses gnodev's test1", () => {
  assert.equal(guestFeedAddress({}), "g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5");
  assert.equal(GNODEV_TEST1, "g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5");
});
```

- [ ] **Step 2: Run them to see them fail**

Run: `cd mobile && npm test`
Expected: FAIL, `guest-feed.ts` not found.

- [ ] **Step 3: Implement**

`guest-feed.ts`: `GNODEV_TEST1` and `guestFeedAddress`, no imports (so `node --test` can load it). In `networks.ts`: the optional `guestFeed` field on `Network` with a doc comment; the `onyx` preset gets `indexer: "https://indexer-onyx.gno.berty.io"`, `notification: "https://notification-onyx.gno.berty.io"`, `guestFeed: "g1hgtc8gdlz0d4s22qes5fs5aszcp6w7u2h3y298"`, and its "Plan 4 sets…" comment goes. In `accountSlice.ts`: drop `GUEST_FEED_ADDRESS`; `browsedAsGuest` loads `guestFeedAddress(getActiveNetwork())`.

- [ ] **Step 4: Run the tests and the type check**

Run: `cd mobile && npm test && npx tsc --noEmit`
Expected: all PASS, no type error.

- [ ] **Step 5: Commit**

```bash
git add mobile/src/constants/guest-feed.ts mobile/src/constants/__tests__/guest-feed.test.ts mobile/src/constants/networks.ts mobile/redux/features/accountSlice.ts
git commit -m "feat(mobile): onyx indexer and notification service; a guest feed account per network"
```

### Task 2: TestFlight test information and review notes

**Files:**
- Create: `docs/store/testflight.md`

**Interfaces:**
- Consumes: nothing from code. Source: `~/bubblerumble/docs/store/testflight/README.md` (gno.world), adapted.

- [ ] **Step 1: Write the page**

Same structure and rule as gno.world's (no credentials, phone numbers or personal contacts): ASC app id `6499041564`, bundle `tech.berty.dsocial.ios`, external group "dSocialApp External Testers"; a status table; beta app description (dSocial on onyx-1, guest browsing, demo mode, sign-in through Gnokey Mobile); feedback email `contact@berty.tech`; contact person from the password manager; sign-in unchecked; review notes: demo mode for everything that needs a wallet, **report and block from the `...` menu of a post and from a profile**, mute words in Profile, terms of use with zero tolerance shown before the first action, reports handled within 24 hours. Mark the privacy policy URL as missing (no dSocial page yet).

- [ ] **Step 2: Check the paths it names exist in the app**

Run: `grep -rn "Report\|Block\|Muted words\|Demo mode" mobile/app mobile/components --include=*.tsx | head -30`
Expected: each screen or menu label the review notes name appears; fix the notes where a label differs.

- [ ] **Step 3: Commit**

```bash
git add docs/store/testflight.md
git commit -m "docs(store): TestFlight test information and review notes for dSocial on onyx-1"
```

### Task 3: The Berty server: new gnodev and the onyx services

**Files:**
- Modify: `tools/infra/docker-compose.yml`
- Modify: `tools/infra/Makefile`

**Interfaces:**
- Produces: the Berty gnodev serving `gno.land/r/nym-berty000/social` (Task 4 tests on it); `https://indexer-onyx.gno.berty.io` (dSocial indexer, connect/gRPC, same API as `indexer.gno.berty.io`) and `https://notification-onyx.gno.berty.io`, following onyx-1's realm path (empty until Task 6). Task 1 already points the app at them.

- [ ] **Step 1: Build the dSocial images from a chosen ref**

In `tools/infra/Makefile`, add `DSOCIAL_REF ?= main` and make `indexer.pull` fetch and check out `$(DSOCIAL_REF)` in the `indexer` clone (the indexer of plan 2 is on `feat/moderation` until it is merged). `make indexer.build notification.build DSOCIAL_REF=feat/moderation` then builds the moderation-aware images.

- [ ] **Step 2: Add the three onyx services**

In `docker-compose.yml`, copying the existing blocks:
- `tx-indexer-onyx`: image `gno.tx-indexer-dsocial`, `REMOTE=https://rpc.onyx.testnets.gno.land`, volume `./indexer-db-onyx:/data`, same healthcheck, no `depends_on` gnodev, no Traefik labels (`traefik.enable=false`).
- `indexer-onyx`: image `gno.indexer`, `-remote=http://tx-indexer-onyx:8546/graphql/query -listen=:26660 -realm=gno.land/r/nym-berty000/social`, `depends_on` `tx-indexer-onyx` healthy, Traefik labels of `indexer` with router and service names suffixed `-onyx` and env `INDEXER_ONYX_DOMAIN_MAIN` / `INDEXER_ONYX_DOMAIN_SANS`.
- `notification-onyx`: image `gno.notification`, `-indexer-addr=http://indexer-onyx:26660 -db-path=/data/notification.db`, volume `./notification-db-onyx:/data`, labels as `notification` suffixed `-onyx`, env `NOTIFICATION_ONYX_DOMAIN_MAIN` / `NOTIFICATION_ONYX_DOMAIN_SANS`.

Keep the gnodev stack as it is (it already loads `/dsocial/moderation` then `/dsocial/realm`).

- [ ] **Step 3: Validate the compose file**

Run: `cd tools/infra && INDEXER_ONYX_DOMAIN_SANS=x NOTIFICATION_ONYX_DOMAIN_SANS=y docker compose config --services`
Expected: the existing services plus `tx-indexer-onyx`, `indexer-onyx`, `notification-onyx`, no error.

- [ ] **Step 4: Check whether the tx-indexer can start at a height**

Build the tx-indexer as in `tx-indexer.build` (or a clone in the scratchpad) and run `indexer start --help`.
Expected: the list of flags. If one sets a starting height, leave it unset for now (the realm's height is not known before Task 6) and note the flag in the follow-ups; the service syncs from block 1.

- [ ] **Step 5: Commit**

```bash
git add tools/infra/docker-compose.yml tools/infra/Makefile
git commit -m "feat(infra): tx-indexer, indexer and notification service for onyx-1; build from a chosen dSocial ref"
```

- [ ] **Step 6: The user deploys on the Berty server**

The user (Claude has no access to the server unless they say so): DNS records for the two hostnames; the four `*_ONYX_DOMAIN_*` variables in the server's `.env`; `moderation/` and `realm/` of this tree into the gnodev's `./dsocial` volume (check `grep '^const initialAdmin' realm/moderation.gno` there); `make build DSOCIAL_REF=feat/moderation`; `make re`.
Expected: `docker compose ps` shows every service running or healthy.

- [ ] **Step 7: Check the Berty gnodev and its indexer**

Claude adds a profile for `https://api.gno.berty.io` (`gno_profile_add`), then `gno_eval` `GetTermsHash()` on `gno.land/r/nym-berty000/social`, and `buf curl --protocol connect --schema tools/indexer-service/api/indexerservice.proto https://indexer.gno.berty.io/<GetHomePosts path> -d '{"userPostAddr":"g1jg8mtutu9khhfwc4nxmuhcpftf0pajdhfvsqf5"}'` (method and field names from the proto).
Expected: the hash equals `TERMS_HASH` in `mobile/src/constants/terms.ts`; the indexer answers without error.

- [ ] **Step 8: Check the onyx tx-indexer syncs**

Run: `curl -s https://rpc.onyx.testnets.gno.land/status | grep latest_block_height`, and on the server `docker compose logs tx-indexer-onyx | tail`.
Expected: the indexed height moves; note its rate in the follow-ups (to know when it catches up).

### Task 4: End to end on the Berty server

**Files:**
- Modify: `docs/superpowers/plans/2026-12-04-moderation-followups.md`

**Interfaces:**
- Consumes: Tasks 1 and 3. Manual run with the user, dev build on the Berty network (iOS simulator and the Android device, see the local e2e setup memory). Gnokey Mobile on `https://api.gno.berty.io`, chain `dev`. The moderator is Berty's account (`initialAdmin`), signing with gnokey `-chainid dev -remote https://api.gno.berty.io`.

- [ ] **Step 1: Plan 3's manual checks on the Berty server**

Run the checklist "Manual checks still to run (plan 3)" of the follow-ups (Tasks 5, 6, 7, 9, 10, 11 step 6, and the review items), with fresh accounts, on the Berty network instead of a local gnodev.
Expected: each item behaves as written there; tick it in the follow-ups, or write down what differs.

- [ ] **Step 2: Moderator acts, verbatim from the page**

The user runs the moderator page's `HidePost`, `Ban` and `DismissReports` commands as printed by `:_moderation` (through the Berty gnoweb or `gno_render`), filling `<CHAIN_ID>` = `dev`, `<RPC>` = `https://api.gno.berty.io`, `<KEY>` = Berty's key name.
Expected: `OK!` within `-gas-wanted 50000000`, the effects show in the app. Record `GAS USED` of each.

- [ ] **Step 3: The report stream**

Run: `buf curl --protocol connect --schema tools/indexer-service/api/indexerservice.proto https://indexer.gno.berty.io/<StreamReport path> -d '{}'` while an account reports a post.
Expected: the report arrives once, with reporter, kind, target, reason and comment.

- [ ] **Step 4: Record and commit**

```bash
git add docs/superpowers/plans/2026-12-04-moderation-followups.md
git commit -m "docs: plan 4 end-to-end run on the Berty server"
```

Fixes found here go in their own commits; the onyx deployment waits for them (Global Constraints: the tested tree is the deployed tree).

### Task 5: Ready for onyx-1 (everything but the broadcast)

**Files:**
- Modify: `docs/superpowers/plans/2026-12-04-moderation-followups.md`

**Interfaces:**
- Consumes: the commit tested in Task 4.
- Produces: the measured gas for both submissions (filled into Task 6's commands), a funded and named editorial account on onyx-1, and a "ready" record.

- [ ] **Step 1: Check the tree that will be deployed**

Run (repo root): `git status --short moderation realm; grep -n '^const initialAdmin' realm/moderation.gno; grep module realm/gnomod.toml moderation/gnomod.toml; git log -1 --format=%H -- moderation realm`
Expected: no changes under `moderation/` or `realm/`; `initialAdmin = address("g1qynsu9dwj9lq0m5fkje7jh6qy3md80ztqnshhm")`; the two module paths of the Global Constraints; the last commit touching them is the one deployed on the Berty server in Task 3 (or redeployed after Task 4's fixes).

- [ ] **Step 2: Test and lint against onyx's release**

Run: `make gno.setup && make gno.test && make gno.lint`
Expected: every test PASS, lint prints nothing and exits 0.

- [ ] **Step 3: Build the pinned gnokey**

Run: `cd .gno && GOBIN=$PWD/bin go install ./gno.land/cmd/gnokey && cd .. && .gno/bin/gnokey --help >/dev/null && echo ok`
Expected: `ok`.

- [ ] **Step 4: The user simulates both submissions (nothing is broadcast)**

The user replaces `<BERTY_KEY>` with the name `gnokey list` shows for `g1qynsu9…`, and runs from the repo root in their terminal:

```bash
.gno/bin/gnokey maketx addpkg -pkgdir moderation -pkgpath gno.land/p/nym-berty000/moderation/v0 \
  -gas-wanted 200000000 -gas-fee 400000ugnot -simulate only \
  -chainid onyx-1 -remote https://rpc.onyx.testnets.gno.land:443 <BERTY_KEY>
```

then the same with `-pkgdir realm -pkgpath gno.land/r/nym-berty000/social`.
Expected: `GAS USED:` below 200000000 for each (onyx parks submissions, so the simulation measures the submission only, not the type check). If one reports out of gas, raise `-gas-wanted` (and `-gas-fee` to gas-wanted/500 ugnot) and simulate again. Claude writes each simulated gas ×1.3, rounded up, and its fee (gas-wanted/500 ugnot) into Task 6's commands.

- [ ] **Step 5: The editorial account on onyx-1**

The user funds `g1hgtc8gdlz0d4s22qes5fs5aszcp6w7u2h3y298` from the onyx faucet (or a transfer from Berty's account) and registers its name `nym-[a-z]{5,13}\d{3}` through `gno.land/r/sys/namereg/v0` **before** its first dSocial action (else the realm stores it under its address).
Expected: Claude reads a balance with `gno_account` and the name with `gno_eval` `ResolveAddress(address("g1hgtc8gdlz0d4s22qes5fs5aszcp6w7u2h3y298"))` on `gno.land/r/sys/users` (profile `testnet`).

- [ ] **Step 6: The onyx tx-indexer has caught up**

Expected: its indexed height (server logs) is within a few blocks of `latest_block_height` from onyx's `/status`.

- [ ] **Step 7: Record and commit**

In the follow-ups, a "Ready for onyx-1" entry: the commit to deploy, the simulated gas, the editorial account's name.

```bash
git add docs/superpowers/plans/2026-12-04-moderation-followups.md docs/superpowers/plans/2026-12-08-moderation-onyx-deployment.md
git commit -m "docs: ready to deploy the moderation library and realm on onyx-1"
```

### Task 6: Deploy the library and the realm on onyx-1 (on the user's go)

**Files:**
- Modify: `mobile/src/constants/terms.ts` (only if the snapshot differs)
- Modify: `docs/superpowers/plans/2026-12-04-moderation-followups.md` (deploy record)

**Interfaces:**
- Consumes: Task 5's "ready" record. Start only when the user says to deploy.
- Produces: `gno.land/p/nym-berty000/moderation/v0` and `gno.land/r/nym-berty000/social` live on onyx-1, admin and moderator `g1qynsu9dwj9lq0m5fkje7jh6qy3md80ztqnshhm`.

- [ ] **Step 1: The user broadcasts the library**

Task 5's library command with `-simulate only` replaced by `-broadcast` and the measured `-gas-wanted` / `-gas-fee`.
Expected: `OK!` with a `TX HASH` and `HEIGHT`. Record both.

- [ ] **Step 2: Wait for the library to go live**

Claude calls `gno_read` (profile `testnet`) on `gno.land/p/nym-berty000/moderation/v0` every 30 s for up to 5 minutes.
Expected: an outline of the package (live). `package_parked` after 5 minutes: stop and follow `package_status` in the gno skill's `networks.md` (Deploying, step 7) with the user; do not submit the realm.

- [ ] **Step 3: Broadcast the realm and wait for it**

Steps 1 and 2 with the realm's command.
Expected: the realm outline reads back through `gno_read`.

- [ ] **Step 4: Prove the realm answers**

Claude calls `gno_eval` on the realm: `GetTermsHash()` and `HasAcceptedTerms(address("g1qynsu9dwj9lq0m5fkje7jh6qy3md80ztqnshhm"))`; and `gno_render` with path `:_moderation`.
Expected: a 64-hex hash equal to `TERMS_HASH` in `mobile/src/constants/terms.ts`; `(false bool)`; the moderator page renders with no pending report.

- [ ] **Step 5: The user proves Berty is admin, with the moderator page's gas values**

```bash
.gno/bin/gnokey maketx call -pkgpath gno.land/r/nym-berty000/social -func SetForbiddenTerms -args "" \
  -gas-fee 1000000ugnot -gas-wanted 50000000 -broadcast \
  -chainid onyx-1 -remote https://rpc.onyx.testnets.gno.land:443 <BERTY_KEY>
```

Expected: `OK!` (the forbidden-terms list stays empty). Record `GAS USED` and the storage deposit. An `unauthorized` error means the deployed admin is wrong: stop and tell the user.

- [ ] **Step 6: Snapshot the terms from onyx**

Run: `cd mobile && npm run terms:snapshot -- --rpc https://rpc.onyx.testnets.gno.land && git diff --stat src/constants/terms.ts`
Expected: no diff (the terms come from the same `realm/terms.gno`). A diff means the deployed tree differs from the repo: stop and tell the user.

- [ ] **Step 7: Record the deployment and commit**

Under a "Done in plan 4" section of the follow-ups: both tx hashes and heights, the gas each used, the gas and deposit of Step 5.

```bash
git add docs/superpowers/plans/2026-12-04-moderation-followups.md mobile/src/constants/terms.ts
git commit -m "docs: moderation library and realm deployed on onyx-1"
```

### Task 7: End to end on onyx-1

**Files:**
- Modify: `docs/superpowers/plans/2026-12-04-moderation-followups.md`

**Interfaces:**
- Consumes: Task 6. Manual run with the user (iOS simulator and Gnokey Mobile on `https://rpc.onyx.testnets.gno.land:443`, chain `onyx-1`).

- [ ] **Step 1: A fresh account on onyx-1**

A new key in Gnokey Mobile, funded from the onyx faucet, a name registered through `gno.land/r/sys/namereg/v0` before its first post.
Expected: the account and name read back with `gno_account` and `ResolveAddress` on `r/sys/users`.

- [ ] **Step 2: The editorial account seeds the guest feed**

The user, as the editorial account: accept the terms, follow the fresh account and a few active ones.
Expected: the app as a guest (dev build, Onyx selected) shows those accounts' posts; `buf curl … https://indexer-onyx.gno.berty.io/<GetHomePosts path> -d '{"userPostAddr":"g1hgtc8gdlz0d4s22qes5fs5aszcp6w7u2h3y298"}'` answers with them.

- [ ] **Step 3: The whole path with the fresh account**

Sign in, terms sheet on the first action, post, gnod, reply, report a post with "Other" and a comment, block, mute a word.
Expected: as on the Berty server (Task 4); `https://onyx.testnets.gno.land/r/nym-berty000/social:_moderation` lists the report; `StreamReport` on `indexer-onyx.gno.berty.io` delivers it; a reply from another account reaches the onyx notification service.

- [ ] **Step 4: Moderator acts, verbatim from the page**

The user runs the page's `HidePost` and `DismissReports` commands as printed, with `<CHAIN_ID>` = `onyx-1`, `<RPC>` = `https://rpc.onyx.testnets.gno.land:443`.
Expected: `OK!` within `-gas-wanted 50000000`; the post shows "Hidden by moderation" in the app; the report leaves the pending list.

- [ ] **Step 5: A release build**

Run: `cd mobile && MY_ENVIRONMENT=production npx expo run:ios --configuration Release`
Expected: the Network screen lists only "Onyx testnet"; the guest feed and the fresh account work as in a dev build.

- [ ] **Step 6: Record and commit**

In the follow-ups' "Done in plan 4": what was checked, the storage deposit of a post on onyx-1 (to size test-account funding), the tx-indexer sync time, and any difference from the spec.

```bash
git add docs/superpowers/plans/2026-12-04-moderation-followups.md
git commit -m "docs: plan 4 end-to-end run on onyx-1"
```
