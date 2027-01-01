# Task 166 — Reply to one message in a thread, and the Assistant posts in threads

**Status: done on staging 2026-12-30 ([PR 308](https://github.com/ahmadfahrezi81/tea-pos-v2/pull/308)): deploy and end-to-end tests passed. Not tried on a real phone by us; the owner tries it there. From the second round of feedback on VIP.**

## The goal

In a thread it is clear who and what a reply is about, and "message them in this thread" stays in the thread.

## The plan

1. **Reply in a thread quotes and tags.** Hold a message, Reply: a bar over the box shows whose message it is and its first words, and the box starts with their tag. The sent message shows the same quote above it, for everyone; a tap on it goes to that message. ✕ takes the bar and the tag away.
    - Replying to the Assistant tags it, so it answers. One's own message is quoted without a tag
    - Outside a thread, Reply opens the message's thread, as before
    - `chat_messages.quote_id` (a migration); `replyTo` beside `thread` in the contract; it must be of the same thread
2. **The Assistant reads the quote:** the message a question answers is named to it, so "this" means that one.
3. **The Assistant posts in a thread.** Until now `post` only knew the chat itself, so "message them in this thread" landed outside it.
    - Tagged in a thread, a post goes into that thread, unless the person asks for the chat outside it
    - From anywhere, it can reply to one message (its id from `chats`, or the message's link)
    - The card says which thread

4. **Vote from the hold menu** (the owner, the same day): holding the Assistant's answer in a thread shows Good answer and Bad answer as two big tiles under Reply, Forward and Copy, for whoever asked. The small thumbs under the answer stay

```
hold a message > Reply                 after sending
+-----------------------------+        +-----------------------------+
| | Replying to Budi        X |        | Ani   16:20                 |
| | was it busy?              |        | | Budi                      |
| @Budi _                     |        | | was it busy?              |
|  +  :)  @               (>) |        | @Budi yes, very             |
+-----------------------------+        +-----------------------------+
```

## Done when

- Integration tests: a quote only of the same thread, a deleted one shows as deleted; a post from a thread stays in it, one with a reply lands under that message
- The VIP evals, with new cases for posting in the thread, on the real model
- Tried on the local copy, then on staging

## Not in this task

- Swiping a message to reply
- The What's new line (Reply quotes and tags): written with the release, the current entry is full
