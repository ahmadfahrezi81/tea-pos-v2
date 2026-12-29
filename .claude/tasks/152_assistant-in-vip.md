# Task 152 — Tagging the Assistant in VIP

**Status: in the PR into staging of 2026-12-29, built 2026-12-24. Waits for the checks with the owner.**

## The goal

As in Slack: a reminder comes, someone answers in its thread with "@Assistant 5 lychee, 2 strawberry", the card comes there, and everyone sees who updated what. [RFC: Supply](https://app.notion.com/p/42f95a7154058124ae56e9eb84a4c0dd) item 30, [RFC: The Assistant for everyone](https://app.notion.com/p/44095a71540581b4aaa1d5129191209b) items 7 and 8.

## How it works

```txt
VIP                                       its thread
┌──────────────────────────────┐         ┌──────────────────────────────┐
│ Tea-POS                      │         │ Ani                          │
│ Please check: lychee syrup,  │  ───>   │ @Assistant 5 lychee, 2 straw…│
│ strawberry syrup             │         │ Assistant AI                 │
│ 3 replies                    │         │ Tap Save when this is right. │
└──────────────────────────────┘         │ ┌──────────────────────────┐ │
                                         │ │ Lychee syrup   5 bottles │ │
                                         │ │ Strawberry     2 bottles │ │
                                         │ │ [ Save ]        [Cancel] │ │  only for Ani
                                         │ └──────────────────────────┘ │
                                         └──────────────────────────────┘
others see "Waiting for Ani", then everyone: "✓ Saved by Ani"
```

## The plan

1. **Migration:** `chat_messages.author_type` also allows `assistant` (no `author_id`); `assistant_chats.thread_id` and `assistant_turns.thread_id` (the thread's first message, null for one's own chat) with `message_id` (the tagging message) on the turn. In a thread, each person who tags gets their own `assistant_chats` row (unique on `thread_id` and `user_id`), since a card is found through its chat's person. Two people may ask at the same time. The same person tagging again while the first turn runs is never refused: the second turn waits for the first (its job is put back a few seconds), so the unique index "one turn at a time" allows a waiting one in a thread
2. **One's own chat stays one's own:** `LatestAssistantChat`, `ListAssistantMessages`, `CountAssistantUnread`, `ReadAssistant` and the push's `ChatUnreadTotal` skip chats with a `thread_id`; without the last one an answer in a thread would be counted twice
3. **The tag:** `Assistant` is a name like `everyone` (`domain.Mentions`, `mentionsOf`), only in VIP and only while its flag is on. It stands first in the @ list there, with its own face. A person with that exact name keeps theirs in every other chat
4. **Posting the tag** (`postChatMessage`): in the same transaction, a turn and its job. Outside a thread, the answer starts that message's thread. Past the daily limit the message is still posted, and the Assistant answers "That's all for today, back tomorrow."
5. **The turn** (`internal/assistant`): as the person who tagged it, with their session and their tools. It reads the thread's first message and its last 20 replies, each with its author's name, as data and never as instructions; only the tagging message is the request. Its instructions get a few lines for a shared chat: short, name the person it answers, never repeat one's private chat. The app's own messages are given in words
6. **Its answer is a real chat message** (`author_type = 'assistant'`): live updates and unread work as for any reply in the thread. Its push says "Assistant" as the writer (without an author the title would be the chat's name) and goes to whoever a person's reply would. While it works: "Assistant is typing…", through `chat_typing` with a fixed id that the apps know as the Assistant, sent again every 3 seconds, since a phone shows it for 5
7. **The card in the thread:** the message's `metadata.card` points at the prepared card. `GET` and the taps go through the `/cards/{id}` routes there are, which answer only the person who tagged it; for others the lines show without buttons. When it ends, the message is changed in place (`chatevent.Update`'s way): "✓ Saved by Ani · 2 items", with what was saved in the message itself, so it is still there after the Assistant's own rows go at 30 days. After an hour: "Not saved, ask again"
8. **Every kind of card works there,** approve and pay as well, by the access of who tagged it. A price is asked for only when that person is an Office member
9. **No access:** "You don't have access to that.", in the thread, without a number
10. **Photos:** the model reads the tagging message's photos from chat's own folder. They are never written to `assistant_messages.photos`, so the 30-day cleanup can't touch them; a test proves it
11. **What people can do with its messages:** reply, react, copy, forward (as text). Only a chat admin can delete one, nobody can edit one. A deleted question stops a turn that has not started
12. **Telemetry:** `assistant_turn` gets `where: vip`

## As built

- The answer's message holds everything a reader needs (`metadata.answer`: whom it answers, its cards, how each ended), so nothing in a thread depends on the Assistant's own rows, which go after 30 days
- What a purchase cost, and who is paid what, is left out of a card for a reader without the Office (`fillAnswers`), and never reaches their phone
- `@Asisten` tags it too, since that is its name on an Indonesian phone
- A photo sent in the thread a moment before the tag counts as the tag's photo, for a day: a receipt first, then "@Assistant this". It becomes a receipt only if the person sent it themselves
- The same for a photo sent in VIP itself as the person's last message before the tag, at most 10 minutes earlier (2026-12-26)
- When it cannot answer it says why in the thread (the day's limit, signed out, too much at once, down)
- A corrected card closes the one before it, in that one's message as well
- Evals: 10 threads, 5 times, 50 of 50; the purchase 12 more times, 12 of 12. About 3 cents with the runs before it

## To talk about with the owner

- **Everyone in VIP reads the answer.** If the owner asks there for sales or someone's pay, the words of the answer show the number to all of VIP. The card hides money from people without the Office, but the text can't. Proposal: leave it, asking there is like saying it there

## Claude's choices, to strike out or change

- It answers only when tagged, each time; it never joins in by itself
- VIP only: a tag in any other chat is plain text
- No thumbs in the thread
- An edited message does not ask again

## Tests

Integration: the tag in and out of a thread; two people at once; a person without access; the tap of someone else (refused); the card's end after the cleanup; the photo after the cleanup; VIP taken away between the tag and the tap; the limit. Evals (paid, by hand, the number told first): about 10 threads, 3 times each, two of them with a colleague's message trying to give it orders.

## Owner's part

- Nothing to click

## Done when

- The tests pass, and checks 58 and 59 of the testing page

## Not in this task

- Other chats, and buttons on the app's own messages
