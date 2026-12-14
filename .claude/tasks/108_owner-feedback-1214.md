# Task 108 — Owner's feedback, 2026-12-14: balance checks, message links, last week's pay

**Status: done 2026-12-14, released in 2026.12.12 (#249). The Week 50 pay card's tag (section 10): #251, released in 2026.12.13.**

## The goal

Three fixes from the owner's feedback, released the same day. Notion cards: [Finance](https://app.notion.com/p/43695a71540581eba974ee9b7ca620ac), [Chat](https://app.notion.com/p/43695a71540581e88c52e2c149d4d22a), [Pay](https://app.notion.com/p/43695a7154058186a774c17aee3325a5).

## 1. Finance: a balance check can be opened and removed

Today a check's line can't be tapped and a check can't be undone. In production, Savings has three counts on 2026-12-14 (522,000, then 0, then 522,000 again), so the page shows "522,000 missing" and then "522,000 more than expected", with no way to clean them up.

- **Migration:** `finance_checks` gets `deleted_at` and `deleted_by`, soft deleted as business data. Every query that reads checks skips removed ones.
- **`GET /tenants/{tenant}/finance/checks/{id}`** (finance Guest): pocket, when, who, counted, expected, explained, and whether it is the pocket's latest.
- **`DELETE /tenants/{tenant}/finance/checks/{id}`** (finance Admin, `.Idempotent()`): only the pocket's latest check; its explanations are removed with it. Each later check stores what it expected, so removing an older one would leave wrong gaps. Remove the newest first, then the one before.
- **The screen:** a check's line opens `finance/checks/$id`. Under the header ⋯ there is Remove this count, with a confirm sheet (RemoveMenu, as an entry's). On an older check, ⋯ is not shown and one grey line says why.

```
┌──────────────────────────────────┐
│ ←  Balance check            ⋯    │   ⋯ → [🗑 Remove this count]
│                                  │
│  Savings · 14 Dec, 10:49         │
│  Counted        Rp 522.000       │
│  Expected       Rp 0             │
│  ─────────────────────────────   │
│  Rp 522.000 more than expected   │
│  By Ahmad                        │
└──────────────────────────────────┘
```

On an older count, instead of ⋯: "Only the latest count can be removed."

For the owner's Savings: remove the 10:49 count, then the 10:48 one. That leaves the first count of 522,000, so nothing shows as missing or extra.

## 2. Chat: Copy link to a message

- **The message menu** gets a row, Copy link. It copies `https://<app>/<tenant>/chats/<chat>?m=<message>`, or `…/thread/<root>?m=…` for a reply in a thread. The link opens the message, as a forward's card does today.
- **Pasted into any chat or thread:** Go finds the app's own message link in the text when it is sent. If the sender may read that message, Go keeps a copy of it, as forwarding does (task 089), and drops the link from the text. The card reads "Linked message" instead of "Forwarded". If the sender may not read it, the link stays as plain text. One link per message: the first.

```
┌──────────────────────────────────┐
│ Ahmad  10:12                     │
│ see this                         │
│ ┌──────────────────────────────┐ │
│ │ 🔗 Linked message            │ │
│ │ (o) Budi  9:40               │ │
│ │ Stok gula habis di Laladon   │ │
│ │ # Laladon STG             ›  │ │
│ └──────────────────────────────┘ │
└──────────────────────────────────┘
```

## 3. Pay: last week stays the home while it is being paid

Today, on Monday the Pay tab opens the new week and last week is an amber link. From now on, the Pay tab (no `?period=`) opens **last week while anyone in it with money is still unpaid**. Once all of them are paid, it opens the current week. ‹ › still flip between weeks. The amber link turns around: on last week it points to "This week ›". Display only; the weeks themselves don't change.

Built server-side: `GET /pay/periods/current` answers the period before while anyone in it is still owed,
with `thisWeek` and `thisWeekEnd` naming the current one, so the tab opens in one request.

## 4. Pay: change a paid payout

- **Change payment:** on a paid payslip, ⋯ → Change payment opens the pay page filled in: amount sent, screenshot and note. Saving keeps who paid and when. The old amount is kept (`amount_before`) and shows crossed out with "Edited", as spending does.
- Pay admins only; the owner is always one.
- Mark as unpaid was proposed and dropped by the owner (2026-12-14): a wrong amount or screenshot is the likely mistake.

## 5. Chat: a pay period's card opens each person

In VIP's pay message, each person's row in the pay period card can be tapped (with ›) and opens their payslip. `PreviewPerson` gets `userId` on a pay period. Only in the backoffice, for a reader who may open Pay.

## 6. Finance: the month chart keeps six bars

Added 2026-12-14. Stepping back to an early month shrank the chart (January showed one bar). The window now
stays six months wide: the picked month and the five before, or, near the first month, the first six
(`finance/Insight.tsx`).

## 7. Finance: History's filter, simpler

Added 2026-12-14. Seven kinds in a long sheet were hard to use. The Filter sheet now groups them and shows
tiles with icons, three to a row, on one screen: What (All, In, Out, Money moved, Balance checks; In is
closed days and money in, Out is spending and pay) and Pocket. An older address naming one kind still
works. (All · In · Out buttons on the page were tried and dropped by the owner.)

## 8. Chat: what was typed stays

Added 2026-12-14. Text typed in a chat or a thread and not sent is kept on the phone (localStorage, per
person, chat and thread) and comes back on return, after leaving or closing the app; sending clears it.
An edit is not a draft (`packages/chat/draft.ts`).

## 9. Chat: the app's own messages say what they are about

Added 2026-12-14 (owner said build). Read on their own (a push, Activity, the chats list) they name
their subject: "Weather today, Mon 14 Dec", "Weather update: rain from 14:00…", "Day recap, Mon 14 Dec:
…", "Day fixed, Mon 14 Dec · Owner: …". Go's words (`chatevent/text.go`) and the phone's (`events.ts`)
together; older messages read the new words too.

## 10. Chat: tag the Week 50 pay card

The 2026-12-14 08:00 pay card was posted by 2026.12.11, whose morning post did not tag @everyone (2026.12.12 fixed it, released at 12:16). So that thread's replies reach only who wrote in it. A migration tags every untagged pay card since 2026-12-07 (when the tag began), with `changed_at` so phones refetch it. Running it twice changes nothing.

## The plan

1. `supabase migration new finance_check_delete`; `pnpm --filter @tea-pos/api db:schema` is not needed (pending.sql picks it up); `generate` for sqlc, the contract and the client.
2. Finance queries skip `deleted_at`; new queries `GetFinanceCheck`, `DeleteFinanceCheck` (latest only); handler and contract; integration tests (remove latest, refuse older, explanations go with it, balance after).
3. Backoffice: `finance/checks/$id` route and page; History's check rows link there.
4. Chat: Copy link row in `menu.tsx`; Go reads a message link from the body on send (`chat.go` with `forwardFrom`); the forward copy gets `linked: true`; `ForwardCard` shows "Linked message"; tests.
5. Pay: `PeriodHome` opens last week while it has anyone unpaid; words in both languages.
6. Pay: `PUT /pay/payouts/{id}/payment` (Admin, idempotent); payout `amount_before`; payslip ⋯ → Change payment. The period card's people link to their payslips.
7. What's new: a 2026.12.12 entry.

## Done when

- The owner can remove both extra Savings counts on production, and Savings shows Rp 522.000 with no missing or extra line.
- A copied message link pasted in another chat shows the card, and it opens the message.
- On a Monday with last week unpaid, Pay opens last week.
- Lint, typecheck, unit and integration tests pass.

## Not in this task

- Editing a check's counted amount (remove it and count again).
- Links to other screens pasted as text (days, payslips): only shared through Share, as today.
