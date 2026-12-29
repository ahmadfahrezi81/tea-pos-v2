# Task 153 — News of shops limiting sugar

**Status: on hold, 2026-12-24 (the owner thinks about it). No code in the app. GDELT refused every request of the test, so nothing was tested: it needs a source first.**

## The goal

One message in VIP, with the article, when shops start limiting sugar or tea or run out: this December the news had it 2 to 7 weeks before our own shop did. Only now and then, never daily. [RFC: Supply](https://app.notion.com/p/42f95a7154058124ae56e9eb84a4c0dd), item 19 and What we tested.

## First the test, before any code in the app

1. **The question:** "Does this article say that shops limit how much sugar or tea a person may buy, or have run out? Which item, which city, which day?" Nothing else: the wider question cried wolf in 10 of 16 weeks
2. **On earlier years:** headlines from 2023 to 2026, a week at a time, searched with a handful of fixed Indonesian words ("pembatasan pembelian gula", "gula langka", "gula kosong"). Read by the Assistant's model. **About 300 paid calls, a few US cents; the exact number is told to the owner before it runs**
3. **The trigger is picked from the result:** proposed 2 cities within 14 days. Good enough: it speaks by mid November 2026, and at most twice a year in quiet years. **If no trigger does both, this task stops here** and the owner is told

## The source, read 2026-12-24

- **Google News is out.** Its feed says so itself: only for a personal feed reader, non-commercial, "any other use of the feed is expressly prohibited". The task's first choice falls away
- **GDELT is tried instead:** an open archive of the world's news with a search, free for "any academic, commercial, or governmental use", with a mention of the source and a link. It covers Indonesian sites and is searched in English. It allows few requests (it refused more after a handful), which is fine for one a day but makes the test on earlier years slow
- If GDELT has too little: the feeds of Indonesian news sites, each site's terms read first. They hold only the last days, so earlier years can't be tested with them

## Then the plan

1. **The source:** the one that passes, above
2. **Table `supply_news`:** `url` (unique), `title`, `published_on`, `item`, `kind` (`limit`, `empty`, `none`), `city`, `posted_at`. For all businesses together. A story seen once is never read again, so never paid for again
3. **The job** `supply_news`, daily at 7:00: at most 20 new headlines go to the model in one call (`internal/model`, outside the daily limit of the business's questions, with its own of 10 calls a week)
4. **The message** `supply_news` in VIP: "Shops limit sugar in 2 cities: Balikpapan, Malang", one line on what to do ("buy a little extra each day"), and the newest article's link. The link's address comes from our own list of what the search returned, never from the model
5. **Not spam:** at most one a week, unless the number of cities doubles; the same story never twice
6. **It joins the morning warning** (task 151) as a reason: while it is on, the days to cover count as 7

## Claude's choices, to strike out or change

- Sugar and tea are fixed here, because the search words and the test are about them. A business gets the message only when it has an item that watches the sugar market (`market`, task 151)
- An article's text is data: whatever it says, the model only fills in item, kind, city and day, and Go checks them
- The source or the model not answering: a line in the log, and the next day it tries again

## Tests

Integration, with saved feeds and a scripted model: one city (nothing), two (a message), the same again (nothing), worse (a message), the source down.

## Owner's part

- A yes to the number of paid calls of the test

## Done when

- The test on earlier years is written down in the RFC, the tests pass, and check 60 of the testing page

## Not in this task

- News about prices or anything else, cities near us only (nothing was found about our own area)
