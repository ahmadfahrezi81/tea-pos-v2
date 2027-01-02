# Task 170 — Dictation in the Assistant

**Status: planned 2027-01-02, waiting on the owner's review.**

## The goal

Talk to the Assistant instead of typing, and see the words while talking, so a mistake is noticed at once. The [RFC](https://app.notion.com/p/44895a715405816d9705ebc40463b729) holds the choice of service: **Soniox** live (`stt-rt-v6`, about $0.002 a minute), tried by the owner on 2027-01-02 with 13 lines of Indonesian, English and both mixed. Without our words one number came out wrong ("2 belas" for 12); with them everything was right.

## What it looks like

```
Ready        ┌──────────────────────────────────────────┐
             │ Ask the Assistant…                       │
             │ (+) (@) (store)               (mic) (➤)  │
             └──────────────────────────────────────────┘

Talking      ┌──────────────────────────────────────────┐
             │ Berapa cups kemarin di Ci…      (grey)   │
             │ (x)  ··ıIıı·ıIIı··ıı·   0:07   (■)  (➤)  │
             └──────────────────────────────────────────┘

Done         ┌──────────────────────────────────────────┐
             │ Berapa cups kemarin di Cirata?  (black)  │
             │ (+) (@) (store)               (mic) (➤)  │
             └──────────────────────────────────────────┘

Weak signal  ┌──────────────────────────────────────────┐
             │ Writing it down…                         │
             │ (x)                                      │
             └──────────────────────────────────────────┘
```

- **Mic:** starts. The first time, the phone asks for the microphone
- **■ Stop:** the words stay in the box, to fix or add to. Nothing is sent
- **➤ Send** while talking: stops, waits for the last words, then sends
- **x:** throws away what was just said; what was typed before stays
- New words go after what is already in the box. At most 60 seconds, then it stops by itself and keeps the words
- Leaving the app or a phone call stops it and keeps the words

## The plan

1. **A short key from our server.** `POST /tenants/{tenant}/assistant/dictation`: Go asks Soniox for a temporary key (one use, 60 seconds to start, a stream of at most 65 seconds) and answers with it, the languages (`id`, `en`) and our words. Our real key never leaves the server. Same access as the Assistant, rate limited
2. **Our words:** the store names the person may see, the drinks' names, and a fixed list (VIP, cups, opening, closing, stock check, sedotan, karung). No people's names, no amounts
3. **The phone talks to Soniox directly** (`packages/chat/dictation.ts`): the browser's own recorder, small pieces of compressed sound, final words kept, the rest redrawn with every answer. No new package. Loaded on the first tap of the mic, so the first screen stays as it is
4. **When live does not work** (no connection to Soniox, it drops out, no money left there, or a phone that cannot record this way): the phone kept the whole recording, and after Stop sends it to `POST .../assistant/dictation/recording`, which has Voxtral write it down through OpenRouter. If that fails too: a message, and what was already heard stays in the box
5. **The box** (`packages/chat/box.tsx`, `AssistantScreen.tsx`): the mic, the bars (transform only, for old phones), the time, Stop and x
6. **The cost** counts toward the Assistant's daily limit: a small table (`assistant_dictations`: business, person, when, cost), each start counted as a full minute. No sound and no words are saved there; rows are logs, removed after 30 days with the others
7. **The mic shows only where the key exists,** so production stays without it until its key is added
8. `SONIOX_API_KEY` declared in `.railway/railway.ts` and the config; Help and What's new in both languages

## Check first, before building the rest

One small script with the real key: does Soniox take the browser's own recording in pieces (webm), and how long after speaking do the words come? If not, the phone sends plain sound instead (heavier on weak signal).

## Owner's part

- Save `SONIOX_API_KEY` in Infisical (`staging`, top level; I give the command to copy it to `/app` once `railway.ts` has it)
- Before the release: a second Soniox key for production, in `prod`, `/app`
- Keep autopay off at Soniox. When the money runs out, dictation falls back to point 4

## Done when

- On the iPhone simulator and the Android emulator, on staging: words show while talking, Stop keeps them, Send sends them, x removes them
- With Soniox blocked, the same recording still becomes words through Voxtral
- Microphone refused: a clear message, and typing still works
- The owner talks to it on a real phone, in a shop
- Format, lint, typecheck, unit, integration tests and the first screen's size pass

## Not in this task

- The box in chats: after people have used it in the Assistant
- The Assistant answering with a voice
- Talking to the Assistant by tagging it in VIP
