# Task 105 — Small things after task 104

**Status: in progress 2026-12-12. Parts 1-2 committed on `fix/small-things`; parts 3-4 wait for the owner's pick of the sketches.**

## The goal

Clear the small leftovers before the next feature: dependency and security bumps, readable greys, the "type on the page, not in a sheet" rule (set in task 104), and Seen by on a thread's reply ([Notion card](https://app.notion.com/p/42f95a71540581cd9e7eed0582855cf4)).

## The plan

1. **Dependencies (done):** Dependabot #239's two Go bumps (`coder/websocket` 1.8.16, `klauspost/compress` 1.20.5) folded in, since #239 was behind `staging`; Dependabot closes it once this merges. The four moderate alerts on `glob` and `minimatch` come only from `workbox-build` (the PWA build, never shipped to phones): `pnpm.overrides` `workbox-build>glob` `^14.0.9`, which brings `minimatch` 11.0.10. The PWA still precaches (222 entries).
2. **Greys (done):** the orders chart's subtitle and its count, the empty orders line, and the photo box's words go to `text-gray-600`.
3. **Type on the page:** four places still type inside a sheet. Each becomes a page with the field at the top and Save at the bottom, as the spending form. Sketch A below.
   - Rename a pocket (`finance/RenamePlace.tsx`): a page `finance/pocket/$id/name`
   - New group (`chat/groups.tsx` `NewGroupSheet`): a page `chats/new-group`
   - Rename a group (`chat/ChannelInfo.tsx`, the `rename` step): a page `chats/$id/name`
   - Share or forward (`chat/ShareSheet.tsx`): the sheet only picks the chat; the note moves to a page. Sketch B
4. **Seen by on a thread's reply:** no read mark per thread exists today (Activity uses the chat's own mark). A new table `chat_thread_reads (thread_root_id, user_id, last_read_at)`, set when someone opens a thread (`PUT /tenants/{t}/chat/threads/{id}/read`, `.Repeatable()`); a reply's Seen by lists who opened the thread after it was sent, from the same members query with the thread's mark. A link, not business data, so it is removed with the member.

## Sketches

A. A name on its own page (pocket, new group, group name):

```
┌──────────────────────────────────┐
│ ←  Name                          │
│                                  │
│  ✎  BCA_________________         │   ← keyboard opens here
│     Empty goes back to "Bank"    │
│                                  │
│                                  │
│ [            Save             ]  │
└──────────────────────────────────┘
```

B. Share: pick in the sheet, write on the page:

```
 sheet                                    page
┌──────────────────────────────────┐     ┌──────────────────────────────────┐
│ Share to                       ✕ │     │ ←  Share to General              │
│ 🔍 Search                        │ ──► │ ┌──────────────────────────────┐ │
│  # General                    >  │     │ │ 💵 Pay: 1-7 Dec, Dewi        │ │
│  # Store 3                    >  │     │ └──────────────────────────────┘ │
│  👤 Dewi                      >  │     │  ✎  Add a message (optional)___  │
└──────────────────────────────────┘     │ [            Send             ]  │
 one tap on a chat goes to the page      └──────────────────────────────────┘
```

The search box stays in the sheet: it filters, it is not writing.

## Open questions

- Sketch B, or keep sharing in one sheet without the note (most shares send no note)?

## Done when

- `pnpm lint`, `pnpm typecheck`, `pnpm test` and the integration tests pass
- No form types inside a sheet, except search boxes
- Holding a thread's reply shows Seen by with the people who opened the thread after it

## Not in this task

- The red * on required fields; the half-hour task times (open questions from task 104)
