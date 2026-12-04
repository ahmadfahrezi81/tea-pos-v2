# Task 083 — Chat fixes, weekend of 2026-12-05

**Status: built 2026-12-04 from the owner's feedback the same day.**

## The goal

What the owner found on their iPhone after 2026.12.2, and item 5 of [[Feedback] RFC: Chat polish after threads](https://app.notion.com/p/42995a7154058157bda5d229a4fbc735).

## The plan

1. **Back from a thread lands where you were** (`packages/chat/scroll.ts`): opening a thread keeps the message at the top of the chat in the chat's own history entry; back, the chat opens there, as Slack's; a chat opened anew (a new entry) starts at its newest. (Kept in memory first, it stayed after leaving the thread another way: found in the review before the PR.) The owner's iPhone showed a blank chat after back when deep in it, until a scroll.
2. **Safari's blank after a jump:** after the chat places itself, and after the scroll is reset on leaving, the scroll area moves a pixel on the next frame so Safari paints it.
3. **Sharper photo previews** (`packages/chat/outbox.ts`): 720 px on the longest side (was 320), about 50 KB. Photos sent before keep their small previews.
4. **A weather day that is over:** the card keeps the hours it rained (`rained`); once its day is past, it shows "Rained 13:00–19:00" (or "No rain this day") in place of the hours, titled "Weather". Cards from before say their rain was not kept.

## Not in this task

- **Safari, rarely:** back, the page white and grey and nothing tappable until the app is killed. Not found yet; next time, the owner notes which screen, whether a sheet was open, and Safari or the app.
