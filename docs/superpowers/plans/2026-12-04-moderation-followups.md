# Moderation — follow-ups after plans 1 (library and realm) and 2 (indexer)

Plan 1 finished on 2026-12-04 and plan 2 (`2026-12-07-moderation-indexer.md`) on 2026-12-07, both on branch `feat/moderation`. What later plans must know, and what was knowingly left for later.

## Done in plan 2 (indexer)

- The indexer applies `Block` (follows end both ways, and the blocked account's posts, past ones too, leave the blocker's feed as in the realm's `GetJsonHomePosts`), keeps hidden posts and accounts out of `GetHomePosts` (`nPosts` counts visible posts only), and does not stream a reply to an author who blocked the replier, nor a reply from a hidden account.
- It reads realm **calls**, not chain events: a moderation act done through a contract authority (`ProposeAdminContract`, `SetModeratorsContract`) is not seen. For the beta every act is a `gnokey maketx call` on the realm.
- The notification service is unchanged and does not push reports (decision D8a).

## For the team's report bot (D8a)

- `StreamReport` on the indexer (connect protocol, schema `tools/indexer-service/api/indexerservice.proto`): reporter, `kind` (`post` or `account`), target, reason, comment, and the report's `blockHeight`/`txIndex`.
- Keep the last report's `blockHeight`/`txIndex` and send them back as `sinceHeight`/`sinceIndex` when reconnecting: the indexer replays every report after them, then streams the new ones, each once. Without a position, only new reports come.
- Reconnect whenever the stream ends: a client too slow to read is cut off with `resource_exhausted`; the indexer answers `unavailable` while it starts.
- After a chain reset (local or Berty gnodev only; onyx-1 is not reset), start again without a position: a saved one may be above every new report.
- Checked end to end on a local gnodev on 2026-12-07 with `buf curl` (live report, replay from a position).

## For plan 3 (app)

- `GetJsonTopPostsByID` returns `{}` in place of a hidden thread (the array is positional per requested id).
- `GetThreadPosts` returns stubs `{"id","thread_id","parent_id","user_posts_addr","hidden":true}` for hidden posts, in threads **and** in a user's thread list (`threadID 0`); a hidden repost's stub has `parent_id` ≠ 0.
- App reads: `GetTermsText()`, `GetTermsHash()`, `HasAcceptedTerms(addr)`, `GetJsonModerationState(addr)`, `GetJsonSanctions(addr)`; realm JSON is now strict (`jsonQuote`).
- Error strings the app may map: `terms of use not accepted`, `banned until <RFC3339>`, `banned permanently`, `blocked by the author`, `post is hidden`, `account is hidden`, library `moderation: …` errors.
- A write costs a storage deposit (~1.5 GNOT per write on gnodev): check on onyx-1 and size test-account funding.

## For plan 4 (onyx-1 deployment)

- Guest feed on onyx-1 (decided by the user 2026-12-07): `GUEST_FEED_ADDRESS` (gnodev's test1 today) becomes a dedicated editorial account held by Berty (e.g. `dsocial`), separate from the admin/moderator account. It follows the active, interesting accounts; the guest reads its home feed. No code beyond the constant: the realm already drops from its home feed the accounts it blocks and the hidden posts. Rejected: ranking accounts by number of posts (needs indexer work, rewards spam) and asking the guest to follow (a guest cannot sign). Optional, same plan or later: on a signed-in user's empty feed, suggest accounts to follow (as X and Bluesky do).
- Run the tx-indexer and the dSocial indexer against onyx-1 (`-realm gno.land/r/nym-berty000/social`, the default); the report bot connects to that indexer.

- The first admin **and** moderator is fixed in the realm source: Berty's account `g1qynsu9dwj9lq0m5fkje7jh6qy3md80ztqnshhm` (`initialAdmin`, decided by the user 2026-12-04), whatever key submits the package. Never deploy a tree where the integration patch replaced it with test1 (`make gno.integration` restores it; check `grep initialAdmin realm/moderation.gno` before deploying).
- The realm path is `gno.land/r/nym-berty000/social` on every network (user's decision 2026-12-04): onyx-1, the Berty server, local gnodev. Deploy `gno.land/p/nym-berty000/moderation/v0` before the realm.
- The Berty server (`tools/infra`, a gnodev) must be redeployed from this tree to serve the new path; its gnodev now loads `/dsocial/moderation` before `/dsocial/realm`. Posts made on the old `r/berty/social` do not move to the new path.
- Run the moderator page's gnokey commands verbatim on gnodev, then on onyx-1, to confirm `-gas-wanted 50000000`.
- A contract proposed with `ProposeAdminContract` must be able to call every admin act it will need.

## Knowingly left for later

- Pre-existing, found reading the realm during plan 2's end-to-end run (not reproduced): `follow` returns the global post counter, 0 before the chain's first post, also when it records the follow (the followed account has a `UserPosts` without posts, e.g. created by its own `Follow`). The indexer reads 0 as "not followed" and ignores it. Only possible on a chain without any post yet.

- CI does not run `gno lint` (only `make gno.lint` locally).
- A hidden account's own JSON lists (followers, following, home, `GetJsonUserPostsInfo`) still answer (addresses and counts, not hidden content).
- Replies, gnods and reposts on hidden posts are allowed.
- Moderators can sanction one another and the admin (sanctions never remove authority).
- Pending admin proposals never expire (the admin can cancel or replace them).
- Test gaps: block/mute events, sorted order of lists, a `Pending` ordering test that can fail, non-ASCII `CheckText` cases, several moderator-page paths, a strict-parser test of a full `GetThreadPosts`.
- Code polish: limit values repeated as literals in error strings and docs; generic helper names (`check`, `splitLines`); page work copies all reports and history before slicing; `make gno.integration` port check matches clients, no fail-fast on a crashed gnodev.
