# Task 170 — Dictation in the Assistant

**Status: built 2027-01-02 on `feat/dictation` (on top of PR 315); PR 316 merged into `staging` 2027-01-02. Checked with a recorded voice in Chrome and on the iPhone simulator (local copy): live, Stop, a double tap on Stop, Soniox blocked, dropped midway, both failing, microphone refused. Left: the Android emulator, staging, and the owner's own voice on a real phone.**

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
             │ ··ıIıı·ıIIı··ıı·ıIı··ıIı·ıIı··  (■ Stop) │
             └──────────────────────────────────────────┘

Done         ┌──────────────────────────────────────────┐
             │ Berapa cups kemarin di Citra?   (black)  │
             │ (+) (@) (store)               (mic) (➤)  │
             └──────────────────────────────────────────┘

Weak signal  ┌──────────────────────────────────────────┐
             │ Writing it down…                         │
             └──────────────────────────────────────────┘
```

- **Mic:** starts. The first time, the phone asks for the microphone
- **■ Stop:** the words stay in the box, to fix or add to. Nothing is sent
- Only Stop while talking, no Send and no x (the owner, 2027-01-02): simpler, and the words are always seen before they are sent. Send ignores taps for half a second after it comes back in Stop's place
- New words go after what is already in the box. At most 60 seconds: it stops by itself, keeps the words, and a short pop-up says so
- Leaving the app or a phone call stops it and keeps the words

## The plan

1. **A short key from our server.** `POST /tenants/{tenant}/assistant/dictation`: Go asks Soniox for a temporary key (one use, 60 seconds to start, a stream of at most 65 seconds) and answers with it, the languages (`id`, `en`) and our words. Our real key never leaves the server. Same access as the Assistant; the daily limit holds the number of starts (the rate limit counts per address, and phones on one network share it)
2. **Our words:** the store names the person may see, the drinks' names, both read from the database at each start, and a fixed list in `api/internal/dictation/words.json` (the ones heard wrong without it: 12 shop sentences tried on 2027-01-02, 5 wrong with no list, none with it). No people's names, no amounts
3. **The phone talks to Soniox directly** (`packages/chat/dictation.ts`): the browser's own recorder, small pieces of compressed sound, final words kept, the rest redrawn with every answer. No new package. Part of the chat's own code, which loads only when Chats opens, so the first screen stays as it is
4. **When live does not work** (no connection to Soniox, it drops out, no money left there, or a phone that cannot record this way): the phone kept the whole recording, and after Stop sends it to `POST .../assistant/dictation/recording`, which has Voxtral write it down through OpenRouter. If that fails too: a message, and what was already heard stays in the box. It gives up after 20 seconds
5. **The box** (`packages/chat/box.tsx`, `AssistantScreen.tsx`): the mic, the bars (transform only, for old phones), and Stop; no time (the owner, 2027-01-02)
6. **The cost** counts toward the Assistant's daily limit: a small table (`assistant_dictations`: business, person, when, cost), each start counted as a full minute. No sound and no words are saved there; rows are logs, removed after 30 days with the others
7. **The mic shows only where the key exists,** so production stays without it until its key is added
8. `SONIOX_API_KEY` declared in `.railway/railway.ts` and the config; Help and What's new in both languages

## Checked first

Chrome's and the iPhone simulator's (iOS 27.2) own recorders, sent to Soniox in pieces with the real key: 4 sentences each, every word right, first words about 1.5 s after starting, about 0.4 to 0.6 s behind the voice, the last ones about half a second after Stop.

## Owner's part

- Save `SONIOX_API_KEY` in Infisical (`staging`, top level; I give the command to copy it to `/app` once `railway.ts` has it)
- Before the release: a second Soniox key for production, in `prod`, `/app`
- Keep autopay off at Soniox. When the money runs out, dictation falls back to point 4

## Done when

- On the iPhone simulator and the Android emulator, on staging: words show while talking, Stop keeps them, and Send sends them after
- With Soniox blocked, the same recording still becomes words through Voxtral
- Microphone refused: a clear message, and typing still works
- The owner talks to it on a real phone, in a shop
- Format, lint, typecheck, unit, integration tests and the first screen's size pass

## Not in this task

- The box in chats: after people have used it in the Assistant
- The Assistant answering with a voice
- Talking to the Assistant by tagging it in VIP
