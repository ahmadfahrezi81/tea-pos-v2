# Task 119 — A slimmer tab bar on iPhone (iOS 26 and later)

**Status: done 2026-12-17 (PR #268); on staging, iPhone 17e (iOS 27): about 82 points, words clear of the home line; Android's bar unchanged.**

## The goal

The owner, 2026-12-17: the tab bar looks fat on iOS 27. Checked: iOS did not change the home-line space (34 points on the simulator, as always); our bar is about 108 points (74 of buttons, 34 of gap) against a classic iPhone bar's 83, and next to iOS 26's small floating bars it stands out. Slim it on iPhone with iOS 26 or later only.

```
NOW (about 108 pt)               NEW (about 80 pt)
├────────────────────────┤       ├────────────────────────┤
│  ▣     ▣    ▣    ▣   ⋯ │       │  ▣     ▣    ▣    ▣   ⋯ │
│ Home Tasks Fin Chats   │       │ Home Tasks Fin Chats   │
│                        │       │         ─────          │
│         ─────          │       └────────────────────────┘
└────────────────────────┘
```

## The plan

1. `packages/ui/styles/globals.css`: under `@supports (-webkit-touch-callout: none) and (anchor-name: --tab)`, true only in iPhone Safari 26 and later: each tab's padding 12/8 to 6/4 points, and the gap under the bar 60% of the home-line space (about 20 points instead of 34). Icons and words keep their size.
2. `packages/shell/frame/MobileFooterNav.tsx`: each tab gets the class `tab-item` for it.
3. Android (no `-webkit-touch-callout`) and iPhones before iOS 26 (no `anchor-name`) are unchanged. While typing, the bar steps aside as before (that rule wins).

## Done when

On staging, iPhone 17e simulator (iOS 27): the bar is about 80 points, the words above the home line. The Android emulator's bar looks as before.
