import { lazy, Suspense, useState, type ComponentProps } from "react";

import type { DateRangeSheet as View } from "./DateRangeSheetView";

export { monthRange, type DateRange, type RangePreset, type StoreChoice } from "./dateRange";

const Sheet = lazy(() =>
    import("./DateRangeSheetView").then((m) => ({ default: m.DateRangeSheet })),
);

/** The date range sheet (`DateRangeSheetView.tsx`), loaded the first time it opens; mounted after, so it can slide away. */
export function DateRangeSheet(props: ComponentProps<typeof View>) {
    const [opened, setOpened] = useState(props.open);
    if (props.open && !opened) setOpened(true);
    if (!opened) return null;
    return (
        <Suspense fallback={null}>
            <Sheet {...props} />
        </Suspense>
    );
}
