# Task 134 — MCP phase 4: post, labelled via Assistant

**Status: planned 2026-12-20, waiting on the owner's review. Starts after task 133.**

## The goal

Phase 4 of [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18) (item 73): "Tell Dewi in VIP to check the cups stock" posts a message under the person's own name, tagged, with a small **via Assistant** label.

## The plan

1. **Migration** (`supabase migration new chat_message_via`): `chat_messages.via text` (null, or `'assistant'`).
2. **`post`**: a channel by name (through `find`'s matching: two matches are asked back), the text, `@` tags by person, and optionally a card that already exists (a day, a pay period). The preview shows the channel, who is tagged and the exact text; `confirm` sends it through chat's own send path (push, mentions, live updates as any message).
3. **The label** (`packages/chat`): a message with `via` shows "via Assistant" / "via Asisten" beside the name, gray-600, same size as the time. ASCII first, the owner picks, then built:

```
Ahmad Fahrezi  · via Assistant          10:21
@Dewi tolong cek stok cups hari ini ya
```

4. **Tests:** layer 1 (a channel the person isn't in refused, a tag of someone outside the channel refused, `via` saved); layer 2 posts on a `test-` business.

## Owner's part

Check the label in chat on staging.

## Done when

- A post from Claude Code on staging shows in the channel with the label, and the tagged person gets the push.

## Not in this task

A rich recap card (its own RFC later).
