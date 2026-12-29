# Task 162 — The Assistant can do what the person can do

**Status: built 2026-12-29, waiting on the PR. Integration, end to end: pass. Evals: 180 of 205, about 20 of the 25 misses only because the staging key ran out of its month's $2; the cut-off ones and `TestHonesty` run again once it has budget.**

## The goal

Item 3 of the [feedback page](https://app.notion.com/p/44595a7154058121b0dfcf183dc3c790): the Assistant has the person's own capabilities, by their level in People. Today it reaches about 24 of 159 actions.

## The plan

1. **Reading.** New tools: `chats` (the person's own chats: the list, one chat, a search), `tasks`, `mine` (one's own pay, claims and cups), `products`, `pay_settings`, `weather`. More in the ones we have: `finance` with its entries and counts, `sales` by the hour, `pay` day by day with what was rejected, `supply` with the recipe
2. **Saving, one way for all.** A change is a request to our own route, signed as a preview: method, address, body, and what the person sees (a title, one line per thing that changes, old and new). One card draws them all; the button says Save, or Delete in red. Confirming sends exactly that request, once. A route that refuses says why on the card's chat, and nothing is saved
3. **The daily saves:** tasks, Finance, fixing a day, one's own claims, the rest of Supply, one's own chat messages
4. **The admin saves:** pay (paid, settings), products, stores, people, chat groups. The riskiest (someone's level, deleting a store, emptying a chat) name every consequence on the card
5. **Nothing forgotten:** a test lists every route; each has a tool or a written reason, so a new action without either fails
6. **Evals** for each new tool, before and after; `instructions.md` and `about.md` say what it can do now

## Found on the way

- **Doubleword drops fields from tool calls** and InferenceNet no longer answers: the hosts are now Fireworks, BaseTen and Together (US, zero data retention)
- A number the model leaves out is asked for, never taken as 0; a tool that refuses three times the same way is not asked again

## Owner's part

- Infisical, staging: `ASSISTANT_HOSTS` = `fireworks/us,baseten/us,together/us`, or delete it. It wins over the code
- OpenRouter: raise the staging key's monthly limit, or wait for 1 January

## Left out, with the reason written in the test

- A product's photo and a store's place on the map: set in the Office

- Selling (opening, orders, closing): done at the counter, with cash and photos. The page's proposal, not this round
- Signing in and out, this phone's notifications, uploading a photo to a day: only the phone can
- Bank details, phones and emails: never sent to the model

## Privacy

Reading a chat sends what others wrote to the model's provider: only when the person asks about it, only chats they are in, at most 40 messages a call.

## Done when

- Each level can do through the Assistant what its screens let it do, and nothing more (tested per level)
- Every save shows its card first
- The coverage test is green, and fails when a route is added without a decision
