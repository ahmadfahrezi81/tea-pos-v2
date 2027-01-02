# Task 178 — Dictation hears better, and a weekly balance check reminder

**Status: built 2027-01-02 on `feat/clearer-dictation`; all checks pass. Not tried with a real voice or phone yet. Left: staging, then the owner's phone.**

## The goal

The owner's feedback on release 2027.01.2: [RFC: release 2027.01.2 in production](https://app.notion.com/p/44995a71540581bb8f40d2883a26359c), items 3 and 7. "Per store" was heard as "for store", "they" as "day"; and nobody is asked to check the balance.

## What was measured

Soniox's own recorder turns the phone's filters off and sets no quality limit; ours had all three filters on and 24 kbps. Ten sets of computer-spoken sentences (fast English in several accents, Indonesian, both mixed), each clean, as a cheap phone in a noisy street, and with people talking behind, recorded through Chrome's real microphone path. Words wrong:

| | First sentences | New sentences |
| --- | --- | --- |
| Before: filters on, 24 kbps | 7.3% | 14.0% |
| Filters on, 64 kbps, description | 3.4% | 9.7% |
| Filters off, 64 kbps, no description | 4.6% | 6.7% |
| Filters off, 64 kbps, description | 2.6% | 6.2% |
| Only the loudness filter, 64 kbps, description | | 6.5% |

Computer voices, not people, and Chrome only: an iPhone filters in its own way.

## The plan

1. **The sound** (`packages/chat/dictation.ts`): echo and noise filters off, the loudness one stays on (quiet phones, and the bars' height); 64 kbps, about 0.5 MB a minute instead of 0.2
2. **What people talk about** goes to Soniox with the word list: `api/internal/dictation/about.json`, sent as `about` by `POST /assistant/dictation`. It helps phrases like "per store"; on other sentences it hardly matters, and does no harm
3. **Balance check reminder:** a new automation, Mondays at 9:00, in the Inbox of the Office's members and admins; its button opens Finance's balance check. Every week, no other rules; an admin moves it or turns it off in Automations
4. What's new says so

## Done when

- On the owner's phone on staging, a fast "per store" is written "per store"
- On Monday at 9:00 Office members and admins get the message, a seller does not, and its button opens the balance check
- Format, lint, typecheck, unit and integration tests pass
