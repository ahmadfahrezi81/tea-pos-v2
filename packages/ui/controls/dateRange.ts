/** The date range sheet's types and helpers, apart from the sheet, which loads when it opens (task 092). */

export type DateRange = { from: string; to: string };
export type RangePreset = DateRange & { key: string; label: string };

/** The screen's store, picked in the same sheet: a menu of Store and Date first, each its own view. */
export type StoreChoice = {
    /** The menu's title, and its two rows' labels. */
    menuTitle: string;
    label: string;
    dateLabel: string;
    /** On the menu's one store row: opens the stores to pick another. */
    change: string;
    /** `badge`: Demo or Inactive, on a store the picker shows only because it is the chosen one. */
    options: { id: string | null; name: string; badge?: string }[];
    picked: string | null;
    onPick: (id: string | null) => void;
};

export const utc = (date: string) => new Date(`${date}T00:00:00Z`);
export const iso = (d: Date) => d.toISOString().slice(0, 10);

/** The whole of `month` (`2026-10`), but never past `today`. */
export function monthRange(month: string, today: string): DateRange {
    const first = utc(`${month}-01`);
    const last = iso(new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 0)));
    return { from: `${month}-01`, to: last > today ? today : last };
}
