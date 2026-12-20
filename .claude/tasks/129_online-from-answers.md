# Task 129 — Connection check, light and smart

**Status: built 2026-12-20 (steps 1-9). Unit tests for the rules pass. Checked locally in the Browser pane: no `/api/health` while healthy; after an `offline` event one check at 2 s cleared it, then "Back online"; `?preview=offline` held; a timed-out read fails as `TimeoutError`, a cancelled one as `AbortError`. Staging on both test phones after the merge.**

## The goal

The connection banner notices trouble and recovery on its own, close to YouTube and Spotify, while staying as light as today on a healthy phone. RFC: [Connection check, light and smart](https://app.notion.com/p/43c95a71540581e29611f98ceea449ae). The banner's look stays as task 128 left it.

Found 2026-12-20: the iPhone simulator on staging kept "No connection" up for good while the app worked. The app learns about the connection only from the requests it happens to make, so it can stay stuck: a missed `online` event (React Query pauses its requests too), Slow from old timings, requests with no time limit, nothing on coming back to the front, one blip shows the banner.

## The plan

All in `packages/api-client/connection.ts` unless named; about 1 KB more, no new dependency.

1. **An answer means online** (built): `noteAnswer` clears `offline`. The service worker never answers `/api` from its cache (`packages/config/sw.ts`), and the brake's own answers skip `onResponse`, so every answer came over the network.
2. **Checks only while in trouble:** while the level is not `good`, `GET /api/health` (88 bytes, touches no database) through the same client, after 2, 4, 8, 16 s, then every 30 s. Stops at `good`. Paused while `document.hidden`. A failed check is `noteTrouble`, an answer `noteAnswer`, as for any request.
3. **Checks at the right moments:** one check on `online`, on `visibilitychange` to visible, and on `navigator.connection`'s `change` (Android Chrome only; skipped where missing).
4. **React Query follows us:** `onlineManager.setEventListener` in `packages/api-client/query.ts` takes our level (online unless `offline`), so paused queries refetch the moment we see the connection back. Its own `online` / `offline` listeners go.
5. **Reads that hang:** in `index.ts`, a `GET` still waiting after 8 s notes Slow (a timer per request, cleared on answer); at 30 s it is stopped (`AbortSignal.timeout(30_000)`, combined with the request's own signal by `AbortSignal.any`) and counts as trouble. `AbortError` (cancelled by the app) still does not. A hard 15 s was dropped: it would cut off a big list loading slowly on a weak network. Writes keep no limit.
6. **Slow forgets old timings:** each sample keeps its time; samples older than 30 s are dropped before averaging. With no fresh sample, Slow stays until a check (step 2) brings one.
7. **Lasting trouble only:** `failing` shows after 2 failures in a row, or once a failure is 3 s old with no answer since. `offline` from the phone shows at once. Hiding is at once; "Back online" for 2 s as now (`OfflineBanner.tsx` unchanged).
8. **Previews hold:** `packages/shell/lib/preview.ts`'s connection previews set a hold flag so checks and answers do not clear them until reload (DEV only, as now).
9. **What's new:** the line already in 2026.12.17 ("No connection" no longer stays) becomes "The connection message notices by itself when you're back online." in both languages.

## Done when

- `pnpm format:check`, `lint`, `typecheck`, `test` pass; unit tests for the level rules (answers, the checks' timing, old samples, two failures, hold) in `packages/api-client/connection.test.ts` with fake timers.
- Browser pane, locally: DevTools Offline then online, and Slow 4G then no throttling: the banner comes and goes by itself within one check, and no `/api/health` request is sent while healthy.
- Staging, iPhone simulator and Android emulator: airplane mode on and off with the app open; with the app in the background, airplane off, back to the front; the banner clears within a few seconds each time.

## Not in this task

- Saving changes made offline to send later, a retry countdown, network quality readings, downloads (RFC item 10).
- Why the simulator's WebKit says offline at start: a simulator quirk; step 1 copes with it.
