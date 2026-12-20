# Task 134 — MCP phase 4: post, labelled via Assistant

**Status: in progress 2026-12-20 (owner: "Start 134 after merge"). Go side built: `post`, `confirm` for both previews, `via` saved and returned, the seed; format, lint, typecheck, unit, integration (also with `testlogin`), e2e here and generate:check pass. The label built as the owner picked. Waiting on the owner for the PR.**

## The goal

Phase 4 of [RFC: Assistant and MCP](https://app.notion.com/p/43095a71540581e4add8ccfcf48fbf18) (item 73): "Tell Dewi in VIP to check the cups stock" posts a message under the person's own name, tagged, with a small **via Assistant** label.

## The plan

1. **`via` without a migration:** kept in the message's existing `metadata` (it already holds a link and a forward), set by the chat route only when `tools.Call`'s context mark is there (task 133), never from a header or the body, so a phone can't fake it. `contract.ChatMessage` gets `via`, filled by the list, thread and activity queries.
2. **`post`**:
   - **The channel by name**, matched over `GET /chat/channels` with `find`'s matching (task 132) and Go's own names for the kinds that have no stored name (General / Umum, VIP, a store's channel by the store's name, a group's own name); two matches are asked back; a read-only channel (Notifications, Developer, an inactive store, an archived group) is refused before the preview.
   - **Tags as chat writes them:** chat tags by `@Full Name` against the channel's members (`domain.Mentions`, the longest name wins). So the tool writes each person's full name, checks they are a member (a name outside the channel would stay plain text), shows exactly who gets tagged in the preview (two members with one full name: both, said in the preview), and never writes `@everyone`.
   - **A card** if asked: a day, a pay period or a payout (what chat links accept, from a backoffice session).
   - The preview shows the channel, who is tagged and the exact text; `confirm` sends it through `postChatMessage` (Idempotent: push, mentions and live updates as any message).
3. **The label** (`packages/chat`): "via Assistant" / "via Asisten" beside the name, gray-600, the same size as the time. A `via` message never joins the previous one's header (as a card doesn't), so the label always shows. Also in Activity and threads. ASCII first, the owner picks, then built:

```
Ahmad Fahrezi  · via Assistant          10:21
@Dewi Lestari tolong cek stok cups hari ini ya
```

4. **Tests:**
   - Layer 1: a channel the person can't see refused (VIP for someone not in it, someone else's group; a chat admin may post anywhere, as in the app); a read-only channel refused; a name outside the channel refused; `via` saved and not settable by a client.
   - Layer 2: posts into one fixed seeded group on `test-a`, so staging's runs don't pile messages into real channels.
   - The e2e seed gives test-a's admin a chat level and adds a second member to tag (chat access isn't read from the old role).

## Owner's part

Pick the label's look; check it in chat on staging.

## Done when

- A post from Claude Code on staging shows in the channel with the label, and the tagged person gets the push.

## As built

- **One `confirm` for every preview:** a preview's first byte says what it is (a decision or a post); `domain/preview.go` packs and signs both. `confirm` is offered to whoever may use a tool that makes previews, so a chat member without the Pay tab can still send their post.
- **A tool declares the route its preview saves through** (`Saves`): approve `decidePay`, post `postChatMessage`; the access test checks that route's level too. Reads of the backoffice at guest are allowed to any tool (every `/mcp` session is a backoffice one).
- **Tags go at the start** (`@Seller A Please check…`), unless the text already names them; the preview lists exactly who `domain.Mentions` finds, as the route will.
- **A card:** a day (store and date), a pay period, or a payout (person and period), resolved to the id chat links take.
- **The label, as the owner picked (2026-12-20):** a badge **via AI** (the same in both languages), solid violet-600 with white text (`Badge` tone `ai`), after VIP and before the time: louder than VIP on purpose, a colour nothing else in chat uses, no icon. On messages, threads and Activity; a via AI message never shares a header, before or after it.

```
Ahmad Fahrezi [VIP] [via AI] 16:43
Okay its fine... i can explain
```

- **The seed** (`tests/e2e/seed.sql`): chat levels for Test Admin A (admin) and Test Seller A (member), the group **Test Assistant** with both, where e2e posts; a 500-a-cup commission rate for Test Seller A; a daily claim type and today's claim in their current payout (from staging's try of task 133: amounts were all 0 and no claim waited).

## Not in this task

A rich recap card (its own RFC later).
