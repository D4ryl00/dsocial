# Home feed: a dSocial tab and a Following tab

Short design, 2026-12-11. Branch `feat/moderation`.

## Why

A new account opens the app on an empty home feed ("No posts yet"), with nothing to read and no hint of what to do.
Following someone does not help: the realm and the indexer only add the posts made after the Follow, so the feed stays
empty until the followed account posts again.

## What

Modeled on X ("For you" / "Following"):

1. **Two tabs at the top of the home feed** (a selector under the header, not a bottom tab bar, which the redesign
   ruled out):
   - **dSocial**: the home feed of the editorial account `GUEST_FEED_ADDRESS` (`mobile/src/constants/guest-feed.ts`),
     the same feed a guest reads. Never empty on a network where that account posts or follows.
   - **Following**: the signed-in user's home feed, as today.
2. **The tab shown first**: dSocial while the account follows nobody, else Following.
3. **An empty Following tab** says so and offers "Write your first post" (the new post screen) and "Find people" (the
   search screen), instead of a bare "No posts yet".
4. **Following someone brings their 5 latest posts** into the follower's home feed, at their place in time (sorted by
   post ID), as X does. **Only the indexer does this** (user's decision): the realm is unchanged, and its own home feed
   (`GetJsonHomePosts`, unused by the app) keeps ignoring posts made before a Follow.

## Approaches considered for (4)

- **A. Indexer only (chosen).** On a Follow, the indexer inserts the followed account's last 5 posts into the follower's
  home posts. No realm change; the indexer replays the chain when it starts, so existing follows get them too. The
  realm's home feed and the indexer's disagree, which is accepted: the app reads only the indexer's.
- B. Realm and indexer. The realm would stay the source of truth, at the cost of a second copy of the rule to keep in
  step. Cheap today (the realm is not on onyx-1 yet), but the user wants the indexer alone responsible for it.
- C. App side, merging each followed account's latest posts. One query per followed account and a harder pagination.
  Dropped.

## Decided

- Labels: "dSocial" and "Following" (the app's UI is in English).
- A guest sees no tabs: only the dSocial feed, as today.
- Backfill count: 5. "Posts" means what reaches a home feed today: the account's threads and reposts
  (`PostMessage`, `RepostThread`), not its replies.

## Calls made by Claude (to check)

- **The first tab is chosen when the feed opens** (sign-in, app launch) from the account's number of follows
  (`GetJsonUserPostsInfo`'s `n_following`; an account the realm does not know yet counts as following nobody). A tab
  the user picks stays picked for the rest of the session; it is not stored.
- **Demo mode keeps a single feed, no tabs**: its world has no editorial account, its user already follows seeded
  accounts, and the guide is scripted on that feed. Its world's Follow (`src/demo/world.ts`, which today brings every
  earlier post, appended at the end) is aligned on the indexer: the 5 latest, at their place in time.
- **Backfill rules in the indexer**: the 5 latest posts of the followed account up to the Follow, skipping any already
  in the follower's home posts (a re-follow after an unfollow, since an unfollow removes nothing). Hidden posts and
  blocked accounts are filtered when the feed is read, as today, so a hidden post still takes one of the 5 places.
- **A signed-in editorial account** sees two identical tabs. Accepted.
- **A network without an indexer** shows today's "needs an indexer" message, in place of either tab.

## Left to the builder

- The look of the tab selector, within the redesign's theme (`mobile/src/styles/theme`).
- After a Follow, the inserted posts sit in the middle of the feed, which shifts the indexes the feed pages by:
  coming back to the Following tab must show them (e.g. start over from the newest when the count grew by more than
  what came on top).
- Tests: the indexer's backfill (`tools/indexer-service/index_test.go`), the demo world's Follow, the choice of the
  first tab.
