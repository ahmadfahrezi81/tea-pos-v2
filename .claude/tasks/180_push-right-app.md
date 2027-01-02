# Task 180 — A notification rings in the app that can open it

**Status: built 2027-01-02 on `fix/push-right-app`; all checks pass. Left: a real phone with both apps, on staging.**

## The goal

The owner: a low stock message rings in Tea-POS, and a tap opens it there, where Supply does not exist. It should ring in Tea-Office.

## What was found

With two of our apps on one phone, only the one used last rings (task 068d), whatever the message is about. In production on 2 January, a reply under a low stock message rang in Tea-POS for someone who has both. Inside Tea-POS the message already shows without its button; that stays.

## The plan

1. **Which app rings** (`ChatPushTargets`): still one per phone, but first an app that can open what the message links to, then the one used last
   - Supply: Tea-Office or Tea-Center
   - a day, a pay period, the balance check: Tea-Office
   - a payslip, What's new, permissions, a message without a link: any, as today
2. **A reply in a thread** follows the message the thread is under
3. Someone without Tea-Office on that phone, or with its notifications off, still hears it in the app they have
4. The list lives beside the links (`chatevent.LinkApps`), so a new kind of link says where it opens

## Done when

- `TestPushRingsWhereItOpens` passes, with the format, lint, typecheck, unit and integration tests
- On the owner's phone with both apps, a low stock message opens Tea-Office
