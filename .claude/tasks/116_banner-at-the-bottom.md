# Task 116 — The connection banner at the very bottom

**Status: done 2026-12-17 (PR #266); on staging, Android (Tea-Seller, airplane mode, What's New): the banner sits at the very bottom.**

## The goal

The owner, 2026-12-17: on a page with tabs the banner stays over the tabs. On a page without tabs it sat above the phone's bottom gap (the home line), leaving an empty white strip under it. Put it at the very bottom there, its colour running into that gap.

```
NOW (page without tabs)        NEW
│▓▓▓ Slow connection ▓▓▓│      │                       │
│                       │ gap  │▓▓▓ Slow connection ▓▓▓│
│        ─────          │      │▓▓▓▓▓▓▓ ───── ▓▓▓▓▓▓▓▓▓│
```

## The plan

1. `packages/shell/frame/OfflineBanner.tsx`: an `edge` prop. With it, the banner's own bottom padding covers the gap (the footer's `env(safe-area-inset-bottom)` share), so the words stay above the home line and the colour reaches the edge.
2. `packages/shell/frame/MobileShell.tsx`: on a page without tabs, the banner gets `edge`, and the footer drops its own bottom padding while the banner shows (`:has`). A page's Save button stays above the banner.
3. Phones without a gesture bar (gap 0) look as before.

## Done when

On staging, iPhone 17e simulator: `?preview=slow` on a page without tabs shows the banner at the bottom with no white strip; on a tab page it is over the tabs as before.
