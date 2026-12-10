# Task 103 — Chat card tweaks and a cleanup

**Status: done 2026-12-10, waiting on the PR. Integration tests, lint and typecheck pass; the owner checked the cards on the production Office (read only).**

## The goal
The owner's feedback on 2026-12-10 after release 2026.12.8, and a review of what 2026.12.8 shipped (tasks 101, 102).

## The plan
1. **@everyone on System cards:** the weather and pay cards show the yellow `@everyone` tag before their text (the tag was saved, but nothing showed it).
2. **Payslip receipt:** under the Open button, a small square photo under "1 attachment", as chat's own photos (`packages/chat/photos.tsx`, shared with messages).
3. **Pay period card:** when everyone is paid, the paid total alone, no "To pay Rp 0".
4. **Everyone paid:** a plain line with no card: "Everyone is paid for … 🎉 / Thank you all for this week, see you next week!".
5. **Today's weather card:** seven hours, the one just gone, now and five ahead; late in the day earlier hours fill the rows.
6. **Home's sales card:** the "vs before" line shows again on a range longer than a day after looking at one day (the day's query, now off, kept its old data and hid the line).
7. **Cleanup:** mentions read from the channel's members (one lookup per post or edit, none when an edit keeps the text); one tasks query and one tick for Office and Tea-Center (`useDueTasks`, `useToggleTask`); the old weather card no longer recognised by its translated text; a timing flake in `TestChatPushQueuedOncePerBurst`.

## Done when
- The cards look as above on staging.
- `pnpm lint`, `pnpm typecheck`, `pnpm test` and the integration tests pass.

## Not in this task
- One list of the apps for CI, scripts, Go and the access screens; the owner's admin rule written once; one SQL function for "in the thread"; one `index.html` for every app. A later cleanup.
