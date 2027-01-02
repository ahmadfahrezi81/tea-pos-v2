import { formatCount } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";

// How Supply says an amount and how long it lasts; the Assistant's cards say it the same way.

/** What an item is counted in, in whole ones; Go's names for them. */
export const UNITS = ["pack", "bottle", "box", "sack", "pcs", "gram"] as const;
export type Unit = (typeof UNITS)[number];

/** The reader's word for a unit; said for `n` of them, "bottles" for more than one. */
export function useUnitWord() {
    const t = useT();
    return (unit: Unit, n = 1) => t(n === 1 ? `supply.units.${unit}` : `supply.unitsMany.${unit}`);
}

/** How far − and + go, and what a new line starts with. */
export const stepOf = (unit: Unit) => (unit === "gram" ? 100 : 1);

/** Behind a number: "packs", and "g" for grams. */
function useShortUnit() {
    const word = useUnitWord();
    return (unit: Unit, n: number) => (unit === "gram" ? "g" : word(unit, n));
}

/** `1.640 packs`, in the reader's word for the unit. */
export function useAmount() {
    const short = useShortUnit();
    return (n: number, unit: Unit) => `${formatCount(n)} ${short(unit, n)}`;
}

/** What is left, as an amount; the last one still in use is "less than 1 bottle". */
export function useLeftAmount() {
    const t = useT();
    const amount = useAmount();
    return (i: { left?: number; lastOpen?: boolean; unit: Unit }) =>
        i.lastOpen
            ? t("supply.underOne").replace("{amount}", amount(1, i.unit))
            : amount(Math.max(0, i.left ?? 0), i.unit);
}

/** What a week takes: "14 packs", small ones with a decimal ("1,5 packs"). */
export function useWeekAmount() {
    const locale = useLocale();
    const short = useShortUnit();
    return (n: number, unit: Unit) => {
        const shown = n < 10 ? Math.max(0.1, Math.round(n * 10) / 10) : Math.round(n);
        const text = Number.isInteger(shown)
            ? formatCount(shown)
            : shown.toLocaleString(locale, { maximumFractionDigits: 1 });
        return `${text} ${short(unit, shown)}`;
    };
}

/** "About 3 days". */
export function useDays() {
    const t = useT();
    return (n: number) =>
        n === 0
            ? t("supply.outToday")
            : n === 1
              ? t("supply.oneDay")
              : t("supply.days").replace("{n}", String(n));
}

/** "3 days left". */
export function useShortDays() {
    const t = useT();
    return (n: number) =>
        n === 0
            ? t("supply.outToday")
            : n === 1
              ? t("supply.oneDayShort")
              : t("supply.daysShort").replace("{n}", String(n));
}
