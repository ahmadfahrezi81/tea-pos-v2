# Task 171 — Supply in grams, and told the same day

**Status: built 2027-01-02, PR open into `staging`. Format, lint, typecheck, unit and integration tests pass, and the 34 Supply questions on the real model (about 5 cents). Seen on the local copy at phone size.**

## The goal

- Loose things (tea) can be counted in grams. "Let's just add grams for now and see how we use it."
- VIP hears about a low item the same day. On 2027-01-02 the cups turned red ("2 days left") and nobody was told: the app looks once a day, at 8:00, and at 8:00 there were still 3 days of cups.

## The plan

1. **Gram is a sixth unit**, next to pack, bottle, box, sack and pcs. The screens say `2.400 g`; − and + move by 100. An item's unit still can't change once it has purchases or counts
2. **The recipe:** a cup takes the line's own amount (`2 g`) of an item counted in grams, so what one holds is not asked. The line then says "Every cup takes 2 g". The stock checks replace it after 500 g, where the others need 5
3. **The Assistant:** passes grams for what is counted in grams ("2 kg" is 2000). Everything else stays in whole ones, never kg
4. **A receipt's photo:** an item counted in grams gets its whole weight
5. **Low, in the day:** a second line in `jobs.Schedules` (`supply_low`, every 2 hours from 10:00 to 20:00, after the 8:00 one; the owner: "every couple of hours, from 8 to 8") that only tells what got low since. Once per item, as now; holidays, prices and telling a second time after too little was bought stay in the morning
6. Help, the Low stock page and What's new say so

## Done when

- An item in grams can be added, bought, counted, used by the recipe and turn low, in both languages
- An item that gets low at 14:30 is in VIP by 16:00, once; nothing at night
- Format, lint, typecheck, unit and integration tests pass, and the evals on Supply

## Not in this task

- Packs and grams of one item side by side
