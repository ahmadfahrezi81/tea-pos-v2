# Task 174 — A clean version after talking

**Status: on staging since 2027-01-02 (PR #319); the owner tried the mic there and it seems fine. The three fixes below are built on `fix/caret-after-talking`, tried in the local Office. Left: production, with release 2027.01.2.**

## The goal

Talking to the Assistant (task 170) keeps the live words as they are, with every "um", repeat and restart. The owner (2027-01-02): the words while talking may be rough, but what ends up in the box should be one clean version, as when talking to Claude. Not a summary: what was meant, once.

## What it looks like

```
Talking      ┌──────────────────────────────────────────┐
             │ um berapa cups, berapa cups kemarin di…  │  (grey)
             │ ··ıIıı·ıIIı··ıı·ıIı··ıIı·ıIı··  (■ Stop) │
             └──────────────────────────────────────────┘

After Stop   ┌──────────────────────────────────────────┐
             │ um berapa cups, berapa cups kemarin di…  │  (the same words, breathing)
             │ Tidying up…                              │
             └──────────────────────────────────────────┘

Then         ┌──────────────────────────────────────────┐
             │ Berapa cups kemarin di Cirata?           │  (black)
             │ (+) (@) (store)               (mic) (➤)  │
             └──────────────────────────────────────────┘
```

- No Undo button (the owner, 2027-01-02): a wrong text is deleted and said again
- **It never holds the box:** 3 seconds at most, then the words stay as they were said, without a message
- Nothing is sent by itself, as before

## The plan

1. `POST /tenants/{tenant}/assistant/dictation/recap` takes what was said and answers with the clean version. Same access as dictation; its cost counts toward the Assistant's daily limit (`assistant_dictations`, no new table). No words are saved or logged
2. The model is the Assistant's own (`ASSISTANT_MODELS`, `ASSISTANT_HOSTS`), without thinking, on hosts that keep nothing and train on nothing. Its instructions: `api/internal/dictation/recap.md`, with the same word list as listening
3. **Two checks in Go** (`domain.RecapKeeps`) before the clean version is used, else the words as said stay: no number that was not said, and not clearly longer than what was said (an answer instead of a clean version)
4. The phone (`packages/chat/dictation.ts`, `talking.tsx`) asks for it after the last live word, or after the whole recording is written down. What was typed before talking is never touched. Under three words nothing is asked
5. Evals: `api/tests/evals/recap_test.go`, messy sentences; run before any change to the model or the instructions

## The model, tested 2027-01-02

Invented sentences in Indonesian, English, both mixed, Javanese and Sundanese: fillers, repeats, corrections ("3 packs, no, 5 packs"), slang that must stay, misheard shop words, names nobody told it, orders it must not obey, questions it must not answer.

| Model | Meaning right, of 22 | Typical wait | Each |
| --- | --- | --- | --- |
| **DeepSeek V4.1 Flash** (the Assistant's) | 22 | 0.6 s | $0.00004 |
| Claude Haiku 5.5 | 22 | 1.3 s | $0.00007 |
| Gemini 3.1 Flash-Lite | 18: dropped a doubt and a second place | 0.9 s | $0.00012 |
| Mistral Small | 18: dropped "I'm not sure", turned Javanese into Indonesian | 1.0 s | $0.00007 |

DeepSeek then got 40 sentences three times on our own hosts, and nothing changed meaning in the 120 answers. The slowest took 11 s, hence the 3 seconds. The whole test cost $0.013. GPT and Mistral nano always think, and Gemini 2.5 has no host that keeps nothing.

## Found in the review before release 2027.01.2

- After talking, @ or a picked store goes after the words, not where the caret once was
- What is typed or sent while the phone opens its microphone stays typed or sent
- A receipt with no weight for something counted in grams leaves its number empty (it said 2 g for 2 packs; task 171)

## Done when

- On staging, on a real phone: a messy sentence becomes a clean one within about a second
- Without the model, or too slow: the words stay, and nothing is in the way
- Format, lint, typecheck, unit and integration tests, the recap evals and the first screen's size pass

## Not in this task

- The mic in chats
- Choosing between Soniox and OpenRouter only, when Soniox's credit runs low
