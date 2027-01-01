# Task 146 — A better Help guide

**Status: paused (the owner, 2026-12-24), Supply comes first. Wanted. The owner, the same day: Help today is not that useful and looks weird; other apps answer a question with a longer, more detailed article. Picked: whatever helps the reader most, so B, with A's full list behind "See all". After the checks, before the release.**

## The goal

Someone who is stuck finds the answer in a few seconds. Today Help is a long list of topics with dense points that describe screens, not what the person wants to do.

## Sketches

```txt
A. Questions, big and plain              B. Ask first, questions below
┌──────────────────────────────────┐   ┌──────────────────────────────────┐
│ Help                             │   │ Help                             │
│ [ Search                       ] │   │ ┌──────────────────────────────┐ │
│                                  │   │ │ Ask the Assistant…           │ │
│ Selling                          │   │ └──────────────────────────────┘ │
│  How do I take an order?       > │   │ People often ask                 │
│  An item will not add          > │   │  How do I open a store?        > │
│ Store day                        │   │  The cash is short             > │
│  How do I open a store?        > │   │  When am I paid?               > │
│  The cash is short             > │   │ See all                        > │
└──────────────────────────────────┘   └──────────────────────────────────┘

The article, the same in A and B
┌──────────────────────────────────┐
│ ← Help                           │
│ How do I open a store?           │
│                                  │
│ You open the store once a day,   │
│ before the first sale. Until     │
│ then you can't sell.             │
│                                  │
│ Before you start                 │
│  Count the cash in the box.      │
│                                  │
│ Steps                            │
│  1. Tap Open Store               │
│  2. Type the cash under          │
│     Opening Balance              │
│  3. Take the Opening Photo: the  │
│     store, ready to sell         │
│  4. Tap Open Store               │
│                                  │
│ If something goes wrong          │
│  The photo won't take            │
│   Account, Permissions, Camera   │
│                                  │
│ Read next                        │
│  How do I take an order?       > │
│  How do I close the day?       > │
└──────────────────────────────────┘
```

One question, one article: a short why, what to have ready, numbered steps, what can go wrong, what to read next.

**B:** everyone has the Assistant by then (task 148), and it answers from these same articles, so an article that helps a person helps it too. While the Assistant is off or its daily limit is reached, the box is a plain search.

## The plan

1. List the questions people really have, per app, and show the list to the owner before writing any answer. The questions typed to the Assistant on staging are one source.
2. Each article stands on its own: it uses the words people use and the exact names of the buttons, so both search and the Assistant find it. The Assistant is given only the articles that fit, never the whole guide.
3. Write them in both languages: a question as the title, then an article as drawn, as long as the question needs. The tests keep both languages in step.
4. The Assistant's help tool reads the same files: run the evals again after.

## Done when

- The owner has read every page on a phone, in both languages.
