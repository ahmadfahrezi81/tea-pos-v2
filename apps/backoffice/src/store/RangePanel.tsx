import type { components } from "@tea-pos/api-client";
import type { ReactNode } from "react";
import {
    addDays,
    formatCalendarDay,
    formatCount,
    formatMoney,
    localDate,
    localHour,
} from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useTenant } from "@tea-pos/shell/tenant";
import { Change, pctChange } from "@tea-pos/ui/Change";
import { Panel } from "@tea-pos/ui/Panel";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Sparkline } from "@tea-pos/ui/Sparkline";

import { useRange } from "./range";
import { useSalesDays, useSalesHours, useScopeStores } from "./sales";

type Store = components["schemas"]["StoreLive"];

type Fact = { label: string; value: string };

// Three a row while every value is short; two when one is long ("15 Aug · 395 cups", a month's money).
const columns = (facts: Fact[]) =>
    facts.some((f) => f.value.length > 12) ? "grid-cols-2" : "grid-cols-3";

/**
 * The store cards below added up, slim as a ticker's row: sales and its main figures beside a small
 * cups chart (by hour or by day), the rest in a strip under them.
 */
export function RangePanel({
    bar,
    stores,
    facts = [],
    children,
}: {
    /** At the top of the card: the range's picker. */
    bar?: ReactNode;
    stores: Store[] | undefined;
    /** More figures in the strip: one store's status and seller. */
    facts?: Fact[];
    /** Under the chart, in the same card: one store's sellers over a range. */
    children?: ReactNode;
}) {
    const t = useT();
    const locale = useLocale();
    const { from, to, single } = useRange();
    const hours = useSalesHours(single ? from : "");
    const days = useSalesDays(single ? "" : from, to);
    const points = single
        ? hours.data?.hours.map((h) => ({
              key: String(h.hour),
              label: `${String(h.hour).padStart(2, "0")}:00`,
              value: h.cups,
          }))
        : days.data?.days.map((d) => ({
              key: d.date,
              label: formatCalendarDay(d.date, locale, "dayMonth"),
              value: d.cups,
          }));
    // An empty chart's ends: the stores' hours for a day, the range's first and last day.
    const tenantStores = useTenant()?.tenant.stores ?? [];
    const ends = single
        ? [
              tenantStores.map((x) => x.openTime).sort()[0] ?? "",
              tenantStores
                  .map((x) => x.closeTime)
                  .sort()
                  .at(-1) ?? "",
          ]
        : [formatCalendarDay(from, locale, "dayMonth"), formatCalendarDay(to, locale, "dayMonth")];
    const sum = (of: (s: Store) => number) => (stores ?? []).reduce((n, s) => n + of(s), 0);
    const cups = sum((s) => s.cups);
    // One day's busiest hour, from the chart's own data.
    const peak = hours.data?.hours.reduce<(typeof hours.data.hours)[number] | undefined>(
        (top, h) => (h.cups > (top?.cups ?? 0) ? h : top),
        undefined,
    );
    // The stores that opened that day, for cups per store.
    const opened = sum((s) => (s.days > 0 ? 1 : 0));
    const daysSold = days.data?.days.filter((d) => d.cups > 0).length ?? 0;
    // The day with the most cups, from the chart's own data: no request of its own.
    const best = days.data?.days.reduce<(typeof days.data.days)[number] | undefined>(
        (top, d) => (d.cups > (top?.cups ?? 0) ? d : top),
        undefined,
    );
    // The quietest day that sold at all.
    const worst = days.data?.days
        .filter((d) => d.cups > 0)
        .reduce<(typeof days.data.days)[number] | undefined>(
            (low, d) => (low === undefined || d.cups < low.cups ? d : low),
            undefined,
        );
    // A store's day on average: cups over every day a store opened.
    const storeDays = sum((s) => s.days);
    // Cups with the unit and thousands mark: "6.203 cups".
    const cupsOf = (n: number) => `${formatCount(n)} ${t("store.cupsUnit").toLowerCase()}`;
    const day = (d: { date: string; cups: number } | undefined) =>
        d ? `${formatCalendarDay(d.date, locale, "dayMonth")} · ${cupsOf(d.cups)}` : "–";
    const sales = sum((s) => s.sales);
    const change = useChange(sales, from, to, single);
    const busiest = peak && peak.cups > 0 ? `${String(peak.hour).padStart(2, "0")}:00` : "–";
    const expenses = formatMoney(sum((s) => s.expenses));
    const f = (label: string, value: string): Fact => ({ label, value });
    const strip: Fact[] = !stores
        ? []
        : [
              f(t("store.cupsTotal"), cupsOf(cups)),
              ...(single
                  ? [
                        f(t("store.busiestHour"), busiest),
                        ...(stores.length > 1
                            ? [f(t("store.cupsPerStore"), opened ? cupsOf(cups / opened) : "–")]
                            : []),
                    ]
                  : [
                        f(t("store.expenses"), expenses),
                        f(t("store.cupsPerDay"), daysSold ? cupsOf(cups / daysSold) : "–"),
                        f(t("store.bestDay"), day(best)),
                        f(t("store.slowestDay"), day(worst)),
                        f(t("store.cupsPerStoreDay"), storeDays ? cupsOf(cups / storeDays) : "–"),
                    ]),
              ...facts,
          ];
    return (
        <Panel>
            {bar}
            <div className="grid grid-cols-2 items-start gap-3 px-1">
                <div className="min-w-0 space-y-1">
                    <p className="text-xs font-semibold text-gray-900">{t("store.salesShort")}</p>
                    {stores ? (
                        <p className="text-[22px] leading-tight font-bold tracking-tight text-green-600">
                            {formatMoney(sales)}
                        </p>
                    ) : (
                        <Skeleton className="h-7 w-36 rounded" />
                    )}
                    {stores && change && <Change pct={change.pct} against={change.against} />}
                </div>
                {!points ? (
                    <Skeleton className="h-16 rounded-xl" />
                ) : points.length > 0 ? (
                    <Sparkline points={points} height={44} />
                ) : (
                    // No sales: the chart's line flat on the baseline (the same 2 px), its ends under it.
                    <div>
                        <div className="relative" style={{ height: 44 + 16 }}>
                            <p className="absolute top-0 right-0 text-xs font-semibold text-gray-700">
                                {t("store.noSales")}
                            </p>
                            <span className="absolute inset-x-0 bottom-0 h-0.5 bg-slate-300" />
                        </div>
                        <div className="flex justify-between pt-1 text-xs text-gray-700">
                            <span>{ends[0]}</span>
                            <span>{ends[1]}</span>
                        </div>
                    </div>
                )}
            </div>
            {strip.length > 0 && (
                // Most important first: read left to right, then down.
                <div
                    className={`grid ${columns(strip)} gap-x-3 gap-y-2.5 border-t-2 border-slate-100 px-1 pt-3`}
                >
                    {strip.map((x) => (
                        <div key={x.label} className="min-w-0">
                            <p className="text-xs text-gray-700">{x.label}</p>
                            <p className="text-sm font-semibold break-words text-gray-900">
                                {x.value}
                            </p>
                        </div>
                    ))}
                </div>
            )}
            {children}
        </Panel>
    );
}

/** The days a range is weighed against: the same days of the month before, or as many days before. */
function before(from: string, to: string) {
    const n = Math.round((Date.parse(to) - Date.parse(from)) / 86_400_000) + 1;
    if (from.endsWith("-01") && from.slice(0, 7) === to.slice(0, 7)) {
        const start = addDays(from, -1).slice(0, 7) + "-01";
        const last = addDays(from, -1);
        const end = `${start.slice(0, 8)}${to.slice(8)}`;
        return { from: start, to: end < last ? end : last, month: true, n };
    }
    return { from: addDays(from, -n), to: addDays(from, -1), month: false, n };
}

/**
 * Sales against before, as a ticker's change, in a few words: one day against the same weekday a
 * week back (today only up to this hour, so a morning is not a drop); a month, or its first days,
 * against the month before; any other range against as many days before it.
 */
function useChange(
    sales: number,
    from: string,
    to: string,
    single: boolean,
): { pct: number | null; against: string } | null {
    const t = useT();
    const locale = useLocale();
    const lastWeek = addDays(from, -7);
    const prev = before(from, to);
    const hours = useSalesHours(single ? lastWeek : "");
    // From orders, as the sales it is weighed with (day totals count only closed days).
    const range = useScopeStores(single ? "" : prev.from, single ? "" : prev.to);
    const now = new Date();
    const hour = localHour(now);
    // This hour only as far as it has gone, so 11:05 is not weighed against all of 11:00.
    const share = (h: number) => (h < hour ? 1 : h === hour ? now.getMinutes() / 60 : 0);
    const was = single
        ? from === localDate()
            ? hours.data?.hours.reduce((sum, h) => sum + h.sales * share(h.hour), 0)
            : hours.data?.sales
        : range.totals?.sales;
    // Only the query in use: the other is off, and keeps the last data it had as placeholder.
    if (was === undefined || (single ? hours.isPlaceholderData : range.stale)) return null;
    const name = (o: Intl.DateTimeFormatOptions, d: string) =>
        new Intl.DateTimeFormat(locale, { ...o, timeZone: "UTC" }).format(
            new Date(`${d}T00:00:00Z`),
        );
    return {
        // Nothing to weigh against: a dash, so the line is always there.
        pct: pctChange(sales, was),
        against: single
            ? t("store.vsLastDay").replace("{day}", name({ weekday: "short" }, from))
            : prev.month
              ? t("store.vsMonth").replace("{month}", name({ month: "short" }, prev.from))
              : t("store.vsDaysBefore").replace("{n}", String(prev.n)),
    };
}
