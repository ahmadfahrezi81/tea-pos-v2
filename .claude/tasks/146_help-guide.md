# Task 146 — A better Help guide

**Status: planned 2026-12-24, waiting on the owner's pick between the drawings. Has to be done before the release.**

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
One question, one page: at most 5 numbered steps, one tap each, then "Still stuck?".
```

**Proposal: A.** Everyone can use it now; the Assistant is not in production yet, and sellers don't have it. B can be added on top of A later.

## The plan

1. The owner picks a drawing.
2. List the questions people really have, per app, and show the list to the owner before writing any answer.
3. Write them in both languages: a question as the title, numbered steps, one line for when it goes wrong. The tests keep both languages in step.
4. The Assistant's help tool reads the same files: run the evals again after.

## Done when

- The owner has read every page on a phone, in both languages.
