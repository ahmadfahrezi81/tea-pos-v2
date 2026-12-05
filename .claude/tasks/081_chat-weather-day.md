# Task 081 — Weather: one card per store per day, rain in its thread

**Status: built 2026-12-02 (decided with the owner the same night); integration tests pass. Next: a day of it on staging, then production.**

## The goal

Item 2 of [[Feedback] RFC: What chat says by itself](https://app.notion.com/p/42995a715405813c89e9fc0e727e7b82) (2, 2a, 2c). Today a new rain card is posted each time 20% is crossed: five or six a day.

## The plan

1. **The card** (`internal/chatevent`): at the first weather run from 06:00 (WIB), every active store's chat gets today's card (`weather_day`, posted once a day by its key, no push). Every run after updates the same card in place (its hours from now, the day's rain), and tells the phones; no new message.
2. **The thread** (`weather_line`, System's replies in the card's thread, pushed to the store's people as a chat message is):
   - **coming:** an hour in the next two at 90% or more: "Rain from 14:00, about 3 hours (99%)";
   - **until:** the end moves by an hour or more: "Rain now until about 18:00";
   - **stopping:** the next hour falls below 70%: "Rain stopping around 18:00".
   - A spell starts at 90% and lasts while its hours stay at 70% or more (kept in the card), so it never flips.
3. **Pushes for System's threads:** a reply in a thread whose first message is System's goes to the chat's people (their notify level), not the thread's (it has none).
4. **The old rain messages stop** (`rain_started`, `rain_stopped`); old ones still show.
5. **The phone** (`packages/chat`): the card's title "Today's weather" with the date; no temperature; the chance of rain the hour's main number, larger, dark blue with white text. The weather sheet in the app the same.

## Done when

- Integration tests: the card once a day, updated in place; the three lines and their pushes; no flip at 85-95%.
- The owner sees a day of it on production.

## Not in this task

Minute forecasts (2b), payouts (3), which kinds stay (4).
