import { addDays, formatCalendarDay, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useSetSearch } from "@tea-pos/shell/searchParam";
import { useFirstMonth, useTenant } from "@tea-pos/shell/tenant";
import { DateRangeSheet, monthRange, type DateRange } from "@tea-pos/ui/DateRangeSheet";
import { PickerButton, PickerRow } from "@tea-pos/ui/PickerButton";
import { useSearch, type SearchSchemaInput } from "@tanstack/react-router";
import { useState } from "react";

import { isoWeek } from "../pay/dates";
import { ALL, useStoreId } from "./sales";

const isDay = (v: unknown): v is string => typeof v === "string" && /^\d{4}-\d{2}-\d{2}$/.test(v);

/** A Store screen's `?from=&to=`: absent is today, so a plain address stays plain. */
export function rangeSearch(search: { from?: unknown; to?: unknown } & SearchSchemaInput): {
    from?: string;
    to?: string;
} {
    return isDay(search.from) && isDay(search.to) && search.from <= search.to
        ? { from: search.from, to: search.to }
        : {};
}

function presets(today: string) {
    const month = today.slice(0, 7);
    return [
        { key: "today", from: today, to: today },
        { key: "yesterday", from: addDays(today, -1), to: addDays(today, -1) },
        { key: "last7", from: addDays(today, -6), to: today },
        { key: "last30", from: addDays(today, -29), to: today },
        { key: "thisMonth", from: `${month}-01`, to: today },
    ] as const;
}

/** The one range every Store screen shows, from the address: its days, its words, and what it covers. */
export function useRange() {
    const t = useT();
    const locale = useLocale();
    const today = localDate();
    const search = useSearch({ strict: false }) as { from?: string; to?: string };
    const from = search.from ?? today;
    const to = search.to ?? today;
    const preset = presets(today).find((p) => p.from === from && p.to === to);
    // A whole month picked: its name ("October 2026"), as people say it.
    const range = monthRange(from.slice(0, 7), today);
    const month =
        !preset && range.from === from && range.to === to
            ? new Intl.DateTimeFormat(locale, {
                  month: "long",
                  year: "numeric",
                  timeZone: "UTC",
              }).format(new Date(`${from}T00:00:00Z`))
            : "";
    const dates = (r: DateRange) =>
        r.from === r.to
            ? formatCalendarDay(r.from, locale, "short")
            : `${formatCalendarDay(r.from, locale, "short")} – ${formatCalendarDay(r.to, locale, "short")}`;
    // Short enough for one line: the weekday only for one day, the month once if it is the same.
    const short =
        from === to
            ? formatCalendarDay(from, locale, "short")
            : `${formatCalendarDay(from, locale, from.slice(0, 7) === to.slice(0, 7) ? "day" : "dayMonth")} – ${formatCalendarDay(to, locale)}`;
    // Past two weeks the number says nothing, and would not fit.
    const days = (Date.parse(to) - Date.parse(from)) / 86_400_000;
    const week =
        days < 14
            ? `${t("store.week")} ${isoWeek(from)}${isoWeek(from) === isoWeek(to) ? "" : `-${isoWeek(to)}`}`
            : "";
    return {
        from,
        to,
        today,
        /** One day, so charts go by hour and times need no date. */
        single: from === to,
        isToday: from === today && to === today,
        label: preset ? t(`store.${preset.key}`) : month || short,
        /** Beside the label: the days, unless the label is them, and the week. */
        detail: [preset || month ? short : "", week].filter(Boolean).join(" · "),
        dates,
    };
}

/**
 * The heading of a Store screen and its selector at once: what is picked; a tap opens the sheet.
 * `bare`: no card of its own, as the top of the sales card.
 */
export function RangeBar({ bare = false }: { bare?: boolean }) {
    const firstMonth = useFirstMonth();
    const t = useT();
    const locale = useLocale();
    const { from, to, today, label, detail, dates } = useRange();
    const set = useSetSearch();
    const [open, setOpen] = useState(false);
    const picker = {
        heading: useStoreName(),
        label,
        detail,
        onClick: () => setOpen(true),
    };
    return (
        <>
            {bare ? (
                <div className="-mx-3 -mt-3 overflow-hidden rounded-t-2xl border-b-2 border-slate-100 px-1 has-[:active]:bg-gray-50">
                    <PickerRow {...picker} />
                </div>
            ) : (
                <PickerButton {...picker} />
            )}
            <DateRangeSheet
                open={open}
                onClose={() => setOpen(false)}
                value={{ from, to }}
                onChange={(r) =>
                    set(r.from === today && r.to === today ? { from: "", to: "" } : { ...r })
                }
                today={today}
                firstMonth={firstMonth}
                locale={locale}
                presets={presets(today).map((p) => ({ ...p, label: t(`store.${p.key}`) }))}
                labels={{
                    title: t("store.dateRange"),
                    custom: t("store.custom"),
                    month: t("store.pickMonth"),
                    apply: t("store.apply"),
                    days: (n) =>
                        n === 1
                            ? t("store.oneDay")
                            : t("store.daysCount").replace("{n}", String(n)),
                }}
                formatRange={dates}
            />
        </>
    );
}

/** The store a Store screen shows, named on its card: picked from Home's list, not in the sheet. */
function useStoreName(): string | undefined {
    const t = useT();
    const storeId = useStoreId();
    const stores = useTenant()?.stores ?? [];
    if (storeId === ALL) return t("shell.allStores");
    return stores.find((x) => x.id === storeId)?.name;
}
