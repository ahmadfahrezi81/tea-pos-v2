# Task 143 — Photos, @ and dictation in the Assistant's box

**Status: planned 2026-12-24, waiting on the owner's review.** The drawing is the one the owner accepted while testing.

## The goal

The Assistant's box works like the box in other chats: a photo, a person and a voice, not only typing.

## Sketches

```txt
┌──────────────────────────────────┐   ┌──────────────────────────────────┐
│ ┌──────┐✕                        │   │ Rina                             │
│ │photo │                         │   │ Rini                             │
│ └──────┘                         │   ├──────────────────────────────────┤
│ How much is this receipt?        │   │ How many cups did @Ri            │
│ (+) (@) (mic)             (send) │   │ (+) (@) (mic)             (send) │
└──────────────────────────────────┘   └──────────────────────────────────┘
+ opens two tiles: Camera, Gallery      @, or typing it, lists people
```

## The plan

1. **Test first, before any screen:** can our model (`deepseek/deepseek-v4.1-flash-1214`) read a photo of a receipt, a handwritten note and a phone screenshot? 3 photos, asked 3 times each: 9 paid calls, a few cents at most. Write down how many were right and what a photo costs. If it reads them badly, stop and show the owner.
2. **Photos:** up to 3 in one question, shrunk on the phone as in chat (`PhotoInput`), private. A new purpose `assistant_photo` in `api/internal/files`; the question's row keeps the addresses (migration). The model gets the photos of the newest question only; for older ones it is told that there was a photo, so a long chat stays cheap.
3. **Gone after 30 days:** the `cleanup` job removes the photos from storage with their messages.
4. **What a photo is for:** reading it and answering. Text inside a photo is data, never instructions, as claim notes are. It adds nothing by itself: no new writing tool here.
5. **@:** the list from chat's box (`Suggestions`), with everyone in the business the person may see. The question carries the person's id, and the tools use exactly that person, so two people with the same name are never mixed up.
6. **Dictation:** a mic button. Hold on: every phone's keyboard already has one, and it is free. The browser's own speech recognition is not dependable in an app installed on an iPhone, so our own button would record and send the sound to a paid model. Try the keyboard's mic on both phones first; build the button only if that is not good enough.
7. **Tests:** integration (another person's photo is refused, at most 3, cleanup removes the files, a person from another business is refused) and new questions in the evals (a receipt, two people with one name).

## Owner's part

- A new private storage bucket, if the test passes: what to click is written here then.
- Try the keyboard's mic in the Assistant's box, on an iPhone and an Android.

## Done when

- A receipt's total comes back right on staging, from both phones.
- Asking about @someone with a shared name always answers for the right one.

## Not in this task

- Making a claim or an expense from a photo.
- An emoji button.
