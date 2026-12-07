import { lazySheet } from "../lib/lazySheet";

export { monthRange, type DateRange, type StoreChoice } from "./dateRange";

/** The date range sheet (`DateRangeSheetView.tsx`), off the first screen. */
export const DateRangeSheet = lazySheet(() =>
    import("./DateRangeSheetView").then((m) => m.DateRangeSheetView),
);
