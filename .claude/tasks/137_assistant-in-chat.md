# Task 137 — The Assistant in chat

**Status: built 2026-12-23, in the same PR as 138 to 141. Checked on a local copy of staging: asked, approved on a card, worst-case cards on a 320 px phone. Still to see on staging, on a phone.**

Built a little differently: the routes are `/assistant/cards/{id}/confirm` and `/cancel`; a question carries its time to the model, an answer does not (the model copied it into its own); "Wrong?" cannot be taken back.

## The goal

The screen for [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18) (items 3, 6, 12, 16, 42, 53, 58): ask in the backoffice's Chats, read the answer, tap Approve, Reject or Post on a card. Backoffice admins only, behind `feature-assistant`, which stays off in production.

## The plan

0. **The 6th question in a chat fails** when it needs a tool: `loop` in `internal/assistant/turn.go` counts the chat's earlier answers as this turn's model calls. Count only the turn's own steps; a test with 12 questions in one chat. With it, the RFC's item 22: `instructions.md` says older messages exist that it cannot see, so it says so and asks; evals for "that store we talked about this morning" and "what did you tell me earlier?" in a long chat.
   **One long chat (items 6 and 7, the owner, 2026-12-23):** no new chat after 30 minutes (`assistantKeepChat` goes) and no button. Each of the last 10 messages goes to the model with its time, and `instructions.md` says to work out whether the question carries on, to ask when it can't tell, and never to repeat an older answer's numbers. The `cleanup` job then removes messages by their own age, since one chat never goes 30 days unused. Evals: a follow-up after midnight, a new topic after 5 minutes, "today's sales" asked twice in a day.
1. **A card remembers its end.** A migration: `assistant_messages` gains `decided_at` and `result` (confirmed, cancelled), so a reload shows the ✓, and the model is told which cards were confirmed or cancelled instead of guessing. The same migration adds what steps 3 and 5 save: when the person last read the chat, the cards under an answer, and an answer marked wrong.
2. **Routes:** `POST /tenants/{tenant}/assistant/previews/{id}/confirm` and `/cancel`, for the person's own cards only. Confirm runs the `confirm` tool in Go with the signed id kept on the row (never sent to the phone); its save-once key comes from that id (item 53), so a double tap saves once. Both are `.Repeatable()`, not `.Idempotent()`: the save inside has its own transaction, and an outer one would hold a second connection (the pool is 4) and could undo `decided_at` after the save went through. `decided_at` is written after the save, and a second tap repairs it. An ended or changed card is refused with its own code; today those refusals are plain text in `internal/tools`, so they become typed errors.
3. **Reading:** one route for the person's messages across their chats, newest first, paged like every list (one long chat). The model's own notes between tools stay out of it. **Unread** (items 4 and 11): a `.Repeatable()` route saves how far the person has read, and the Chats list gets the count of answers after that. It counts in the Chats tab's number too, as Notifications does.
4. **While it works** (items 9-11): a small moving icon with "Thinking…", then the whole answer at once; after 10 seconds "Still working on it…". No steps, no Stop. The box stays open, Send waits. The turn goes on when the person leaves; the row shows it unread. The end of a turn is already announced (`user:`, kind `assistant`).
5. **The screen** in `packages/chat`, loaded only when opened, from its row in the Personal section, above Notifications (item 4; the section comes here, since task 138 is after this):
   - top bar: icon, Assistant with its AI badge, "Only you see this"; no search or ⋯ (36)
   - blank at first, the hint "Ask the Assistant…"; text and Send only (8, 13); holding a message offers Copy (12); day lines, no threads, no New chat (5, 6)
   - **the card** (15-18, 32): exactly what changes, with totals; the button says Approve, Reject or Post, with Cancel under it; only the button saves. After the tap it shrinks to one line. After an hour, or when something changed, it says so and offers Ask again. More than 5 people: "See all and approve" opens a full page with everyone and the total. `instructions.md` stops saying "Confirm" and uses the button's word
   - **nothing is cut off** (32): only downwards, amounts on their own line; checked with a very long name, a very big amount, 50 rows, a small phone and large text before the owner sees it
   - **cards under an answer** (14): a store's day, a pay period, a payout, and a new kind for what is waiting for approval. The model only picks which; Go fills them from the database, as chat's links (`KINDS` in `links.tsx` and Go's twin). How it picks: a tool's result names the cards it can open, the model ends its answer with the one it wants, and Go takes that line out, checks it came from this turn's tools, and saves the kind and id with the message. No extra model call; evals check the right card, and none where none fits
   - **when it goes wrong** (19-21): "I can't answer right now" with Try again; "That's all for today, back tomorrow" with the box closed; a small "Wrong?" under an answer that marks its turn (a `.Repeatable()` route). The question, the answer and the steps stay in our database, where we read them; PostHog gets only the turn's id, since the text can hold names and pay. It goes after 30 days, as every Assistant chat does. The words for every error code in both languages
6. **Local:** `scripts/local-db.sh` also runs the worker, or nobody answers on the local copy. The copy holds staging's phones and queued jobs, so the worker runs without the push keys and with the schedules off, and the copied queue is emptied first: no real phone may ring. Until the migration is needed, the screen is built on staging's database, whose worker answers.
7. **Tests:** integration (confirm, double tap, cancel, ended, changed, someone else's card, flag off, unread until read, marked wrong), an eval for "did that go through?", e2e reads the new list.

## Owner's part

The look, live on localhost. No settings to click.

## Done when

- On staging, on a phone: ask, get an answer, approve on a card, and reopen the app to the same ✓.
- Tests and evals pass; the Chats tab and first screen load no more than before.

## Not in this task

More tools and the honesty rule (task 136), photos and receipts, a voice button (the keyboard's own dictation works), the seller app, the weekly Developer card, and turning it on in production. The threads switch per chat (the RFC's items 23, 24 and 27) is its own task, not written yet.
