# Task 172 — A smooth message box

**Status: built 2027-01-02 on `feat/dictation-words`, checked in Chrome slowed 6 times. Left: the feel on a real iPhone and an old Android, on staging.**

## The goal

The owner, after trying dictation: the voice bars and the words filling in are laggy, typing and dragging a selection in the box are too, and the microphone is missing from Account → Permissions while the phone keeps asking for it.

## Why it lagged

- **The bars** were drawn ten times a second, each a full step, from 5 ms of sound
- **The words** came in lumps and popped in
- **The box** is the phone's own (`textarea`), but its letters were see-through: a copy drawn under it showed the text, to colour the @names. So each letter, scroll and selection waited for the app, and moving the caret drew the whole box again

## What changed

1. **Bars** (`packages/chat/talking.tsx`): one row gliding left, moved by the phone's GPU; each bar's height from the average of the last 85 ms
2. **Words while talking:** each fades in; the sound goes out in pieces of 100 ms instead of 250, so words come sooner
3. **The box** (`packages/chat/box.tsx`), in chats and the Assistant: the phone draws its own letters. A name gets a light green tint behind it instead of green letters, drawn only when there is a name. Moving the caret or selecting draws nothing again. The box grows by itself (`field-sizing`); older phones still measure
4. **Account → Permissions → Microphone,** as the camera's row, and Help points there

## Measured (6 times slower)

| | Before | After |
|---|---|---|
| Bars moving | 10 times a second | 60 |
| The app's work when moving the caret | 9.2 ms | 0.4 ms |
| The app's work when selecting | 9.6 ms | 0.8 ms |
| The app's work per letter | 16.6 ms | 12.1 ms; 4.3 ms in the real build |

Before and after are the development build, which is heavier than the real one.

## Not possible

An iPhone forgets the microphone each time a Home Screen app closes ([WebKit 215884](https://bugs.webkit.org/show_bug.cgi?id=215884), new request 327237); no setting or code is confirmed to change that. Only an App Store app keeps it. Android's Chrome remembers.

## Done when

- On a real iPhone and an old Android, on staging: the bars glide, typing and dragging a selection follow the finger
- Names, emoji, drafts, editing and replying work as before
