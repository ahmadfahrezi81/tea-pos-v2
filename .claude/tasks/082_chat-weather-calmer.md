# Task 082 — Weather calmer, and fixes after 2026.12.1

**Status: built 2026-12-02, the owner's feedback the same day (local app on production's data, read only).**

## The goal

What the owner found trying 2026.12.1, and what its first day on production showed: Laladon Indah's weather thread said 10 lines by 16:20, one of them wrong ("Rain stopping around 12:00" when it never rained).

## The plan

1. **Fewer weather lines** (`internal/chatevent/weather.go`): the hourly forecast changes often between runs, so
   - **coming** is said when two runs in a row agree;
   - **until** when the end moves two hours or more from the one last said;
   - **stopping** once, only while it rains (this hour at 70%+) and the next hour is under 70%;
   - **off** ("no rain after all") when two runs agree its rain is gone, before it was seen raining. Today's wrong "stopping" was this case.
2. **The card** (`packages/chat`): its message says the day and week ("Wed 2 Dec · Week 49"); the card's title line says its rain; the hours in one font size, a bigger weather icon, the chance as dark blue text, no pill (the weather sheet too).
3. **The replies line:** text a size smaller (15 and 14); System's face leads on System's messages' threads (its lines have no person's face).
4. **A thread's first message** is not held (its ⋮ has the menu).
5. **The photo preview:** zooming or holding it never holds the message under it, and a tap in it never opens the thread (React passes events up from the preview's portal).

## Done when

- The weather integration test passes, with a wobble before rain, a false start, and no rain after all; the owner sees a day of it on production.
