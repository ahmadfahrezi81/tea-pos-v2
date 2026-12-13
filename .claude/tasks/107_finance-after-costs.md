# Task 107 — After costs and Expected on the month card

**Status: built 2026-12-12 on `feat/finance-after-costs`; lint, typecheck and unit tests pass. PR into staging 2026-12-13.**

## The goal

The month card's big number is sales less the costs someone recorded; with supply and other costs not always entered, calling it Profit overstates it. Show it as **After costs**, with **Expected (50%)**, half of sales, beside it at the same size. The gap says how complete the records are: After costs above Expected means costs are likely missing.

## The plan

1. `apps/backoffice/src/finance/MonthCard.tsx`: the top becomes two equal columns, After costs (`m.left`, red below 0) and Expected (`Math.round(m.in / 2)`). Insight keeps its "Last month" line under After costs. Expected has an ⓘ that opens a sheet with what it means. Not recorded moves from the corner to a chip under the two numbers, since the corner is now Expected's.
2. `packages/i18n/areas/finance.{en,id}.json`: `finance.left` "After costs" / "Sisa setelah biaya"; new `finance.expected`, `finance.expectedWhat`.
3. `packages/shell/whats-new.json`: a line in 2026.12.11.

## Sketch

```
After costs           Expected (50%) ⓘ
Rp 12.400.000         Rp 15.500.000
Last month: Rp 10.100.000             ← Insight only
[⚠ Not recorded]                      ← only when there is a gap
─────────────────────────────────────
↗ Sales               ↘ Spent
  Rp 31.000.000         Rp 18.600.000
```

ⓘ: "Half of sales: what the month makes if it keeps 50% of sales. If After costs is higher, some costs are likely not recorded yet."

## Done when

- Finance tab and Insight show both numbers at the same size; the words are right in both languages.
- `pnpm lint`, `pnpm typecheck`, `pnpm test` pass.

## Not in this task

- A margin setting, or the real margin worked out from supply.
- The API: Expected is worked out on the phone from `in`.
