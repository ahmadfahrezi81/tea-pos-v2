# Task 173 — Schedules

**Status: built 2027-01-02 on `feat/schedules`; the messages something triggers added the same day, at the owner's request, and the page renamed Automations.**

## The goal

The owner: what the app sends by itself is invisible; see every schedule in the Office, turn one on or off, change its time. Simple, good on a phone, the look of GitHub's workflow runs. Those of the system are view only.

## The screens (More → Settings → Automations)

```
│ MESSAGES                       │      │ On                       [ ●─] │
│ ● Day summary           23:30  │      │ Sends to                  VIP  │
│   ran 14 h ago · 2 sent      › │      │ From                    10:00 ›│
│ ● Low stock       every 2 h    │      │ Until                   20:00 ›│
│   ran 1 h ago · nothing      › │      │ Every                 2 hours ›│
│ ✕ Supply news            8:00  │      │ Next run          today 14:00  │
│ ○ Stock check     Mon    8:00  │      │ LAST RUNS                      │
│ SYSTEM (view only)             │      │ ● 2 Jan 12:00   1.7 s          │
│ ● Weather        every 20 min  │      │   Sent: Sugar                  │
```

## The plan

1. **Tables:** `schedule_settings` (a row per business and message it changed; no row: the code's own times) and `schedule_runs` (a log: when, how long, how it ended, what was sent; removed after 30 days by `cleanup`)
2. **The times in code** (`internal/domain/schedule.go`, pure): each message's normal times, the hours it may be moved within, its latest due time and its next one
3. **The worker:** one job, `messages`, every 5 minutes, instead of five separate ones. For each business and message that is on and due, it writes the run first (one per business, message and time, so never twice), then sends. A failure is tried again, 3 times at most; a time missed while the worker was down is caught up within 2 hours. Turned on or moved after its time: from the next one. One business failing does not stop the others
4. **System jobs** (weather, cleanup, the morning checks, the release message, the nightly backup) keep their own schedules; a small River middleware writes their runs, and the backup writes its own already
5. **Routes:** `GET /schedules`, `GET /schedules/{id}`, `PUT /schedules/{id}` (Office admins; the rest view)
6. **Screens:** the list and one schedule's page, in both languages. A change saves at once

## What a change sends (added 2027-01-02)

The owner: also show the messages something triggers (a payout), and where each one goes. View only. A section "When something happens" between Messages and System:

```
│ WHEN SOMETHING HAPPENS         │      │ Starts when   You pay someone  │
│ ⚡ Someone is paid  Inbox, VIP ›│      │ Sends to      Their Inbox, VIP │
│ ⚡ A day is fixed   Store chat ›│      │ Notifies      Them, VIP        │
│ ⚡ Rain is coming   Store chat ›│      │ Last sent     1 Jan, 16:20     │
│ ⚡ Someone wants in Owner's In ›│      │                                │
```

`chatevent.Triggered` lists them; `GET /schedules` gives each one's last time, read from the chat's own messages (an index on the event type). Their words (what starts one, where it goes, who is notified) are the app's. No switch: people rely on them, like their own payout.

## Decisions

- **Per business,** so one business's admin never changes another's
- **Day summary stays in the evening** (18:00–23:30), or it would count half a day. The rest: 5:00–21:00
- **The days of the stock check** (Monday, and Tuesday when it was not done) are view only
- **Times are picked on two wheels** (hours, half hours) with a Done button, not a grid of every half hour; the same picker in Tasks and a store's opening hours (`packages/ui/form/Wheel.tsx`)
- **No "Run now"**: it could tell VIP the same thing twice
- **Why a run failed is not shown,** only that it did; the reason goes to the logs, as today

## Done when

- A test per rule: on/off, a new time, never twice, caught up, tried again, one business apart from another
- Turning one off in the Office stops it
- Both screens look right at 360 px (the Office shows English only; the Indonesian words are there)

## Not in this task

Who gets each message, new kinds of messages, changing the system's own schedules.
