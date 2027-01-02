# Task 178 — Dictation hears better, and a weekly balance check reminder

**Status: built 2027-01-02 on `feat/clearer-dictation`; all checks pass. Not tried with a real voice or phone yet. Left: staging, then the owner's phone.**

## The goal

The owner's feedback on release 2027.01.2: [RFC: release 2027.01.2 in production](https://app.notion.com/p/44995a71540581bb8f40d2883a26359c), items 3 and 7. "Per store" was heard as "for store", "they" as "day"; and nobody is asked to check the balance.

## What was measured

Soniox's own recorder turns the phone's filters off and sets no quality limit; ours had all three filters on and 24 kbps. 30 clips (5 voices: fast English in several accents, Indonesian, both mixed; half of the sentences written after the settings were chosen), each clean, with people talking behind, and as a cheap phone in a noisy street. Words wrong, spelling of the same word not counted:

| | Clean | People behind | Cheap phone | All |
| --- | --- | --- | --- | --- |
| Before, through Chrome: filters on, 24 kbps | 1.9% | 5.5% | 21.1% | 9.5% |
| Filters on, 64 kbps, description, through Chrome | 0.4% | 1.9% | 13.6% | 5.3% |
| Filters off, 64 kbps, description, through Chrome | 0.6% | 2.1% | 7.6% | 3.4% |
| The same, recorded a second time in mono | 0.6% | 2.5% | 8.2% | 3.8% |
| Only the loudness filter on, mono | 0.8% | 2.7% | 8.8% | 4.1% |

The sound sent straight, without Chrome's recorder, with the description:

| | All |
| --- | --- |
| 24 kbps | 5.1% |
| **64 kbps** | **2.8%** |
| 128 kbps | 3.0% |
| Not compressed at all (256 kbps) | 2.9% |
| 64 kbps, made louder first | 3.4% |
| 64 kbps, no language hints | 3.2% |
| 64 kbps, Sundanese among the hints | 3.1% |
| 64 kbps, neither description nor word list | 4.5% |
| 64 kbps, a longer description | 2.7% |
| Soniox's slower model, on the whole recording | 4.5%, and 2.5 s of waiting |

Differences under about half a percent are chance. So 64 kbps loses nothing, more would only cost data, and what is still wrong is mostly noise and English and Indonesian mixed mid-sentence. Computer voices, not people, and Chrome only: an iPhone filters in its own way. Soniox takes 10 recordings at once for the whole business; past that a phone's recording is written down after Stop, as on a weak signal.

## The plan

1. **The sound** (`packages/chat/dictation.ts`): echo and noise filters off; the loudness one stays on, since it changes the words by no more than chance and keeps the bars moving on a quiet phone (8.8% either way on one 20 dB quieter); 64 kbps, about 0.5 MB a minute instead of 0.2
2. **What people talk about** goes to Soniox with the word list: `api/internal/dictation/about.json`, sent as `about` by `POST /assistant/dictation`. Together with the word list it takes a noisy phone from 10.9% to 6.8%
3. **Balance check reminder:** a new automation, Mondays at 9:00, in the Inbox of the Office's members and admins; its button opens Finance's balance check. Every week, no other rules; an admin moves it or turns it off in Automations
4. What's new says so

## Done when

- On the owner's phone on staging, a fast "per store" is written "per store"
- On Monday at 9:00 Office members and admins get the message, a seller does not, and its button opens the balance check
- Format, lint, typecheck, unit and integration tests pass
