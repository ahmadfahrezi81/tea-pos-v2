import { ChevronLeft, ChevronRight } from "lucide-react";
import { useState } from "react";

import { iso, utc, type DateRange } from "./dateRange";
import { STEP_ARROW, stepIcon } from "./MonthGrid";

const MAX_DAYS = 400;
const span = (from: string, to: string) =>
    (utc(to).getTime() - utc(from).getTime()) / 86_400_000 + 1;

/**
 * A month of days, Monday first: tap the first day, then the last, then Apply; with `single`, the day
 * tapped is picked. Days are `2026-10-22`.
 */
export function Calendar({
    value,
    firstMonth,
    max,
    locale,
    labels,
    formatRange,
    single,
    onApply,
    compact = false,
}: {
    single: boolean;
    /** Under the stores in the menu: shorter rows, so both fit on a small phone. */
    compact?: boolean;
    value: DateRange;
    /** The earliest month it reaches; none: any. */
    firstMonth?: string;
    /** The last day it offers; none: any (a task's day can be ahead). */
    max?: string;
    locale: string;
    labels?: { apply: string; days: (n: number) => string };
    formatRange?: (range: DateRange) => string;
    onApply: (range: DateRange) => void;
}) {
    const [from, setFrom] = useState(value.from);
    const [to, setTo] = useState<string | null>(value.to);
    const [month, setMonth] = useState(value.to.slice(0, 7));

    const first = utc(`${month}-01`);
    const count = new Date(
        Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + 1, 0),
    ).getUTCDate();
    // Monday first, as the pay weeks.
    const blanks = (first.getUTCDay() + 6) % 7;
    const step = (n: number) =>
        setMonth(
            iso(new Date(Date.UTC(first.getUTCFullYear(), first.getUTCMonth() + n, 1))).slice(0, 7),
        );
    const tap = (day: string) => {
        if (single) return onApply({ from: day, to: day });
        if (to !== null || day < from) {
            setFrom(day);
            setTo(null);
        } else setTo(day);
    };
    const end = to ?? from;
    const days = span(from, end);
    const fmt = (o: Intl.DateTimeFormatOptions) =>
        new Intl.DateTimeFormat(locale, { ...o, timeZone: "UTC" });
    // 2 Nov 2026 is a Monday.
    const weekdays = Array.from({ length: 7 }, (_, i) =>
        fmt({ weekday: "narrow" }).format(new Date(Date.UTC(2026, 10, 2 + i))),
    );

    const cell = compact ? "h-9" : "h-11";
    return (
        <div className={compact ? "space-y-2" : "space-y-3"}>
            <div className="flex items-center justify-between">
                <button
                    onClick={() => step(-1)}
                    disabled={!!firstMonth && month <= firstMonth}
                    className={`${STEP_ARROW} disabled:opacity-30`}
                    aria-label="‹"
                >
                    <ChevronLeft {...stepIcon} />
                </button>
                <p className="font-bold text-gray-900">
                    {fmt({ month: "long", year: "numeric" }).format(first)}
                </p>
                <button
                    onClick={() => step(1)}
                    disabled={!!max && month >= max.slice(0, 7)}
                    className={`${STEP_ARROW} disabled:opacity-30`}
                    aria-label="›"
                >
                    <ChevronRight {...stepIcon} />
                </button>
            </div>
            <div className="grid grid-cols-7 text-center">
                {weekdays.map((d, i) => (
                    <span
                        key={i}
                        className={`${compact ? "pb-1" : "py-1"} text-sm font-semibold text-gray-900`}
                    >
                        {d}
                    </span>
                ))}
                {Array.from({ length: blanks }, (_, i) => (
                    <span key={`blank-${i}`} />
                ))}
                {Array.from({ length: count }, (_, i) => {
                    const day = `${month}-${String(i + 1).padStart(2, "0")}`;
                    const edge = day === from || day === end;
                    const inside = day > from && day < end;
                    return (
                        <button
                            key={day}
                            disabled={
                                (!!max && day > max) || (!!firstMonth && day < `${firstMonth}-01`)
                            }
                            onClick={() => tap(day)}
                            className={`${cell} text-base font-medium disabled:opacity-30 ${
                                edge
                                    ? "rounded-lg bg-brand text-white"
                                    : inside
                                      ? "bg-brand/10 text-gray-900"
                                      : "text-gray-900"
                            }`}
                        >
                            {i + 1}
                        </button>
                    );
                })}
                {/* Always six weeks, so the sheet keeps its height from month to month. */}
                {Array.from({ length: 42 - blanks - count }, (_, i) => (
                    <span key={`after-${i}`} className={cell} />
                ))}
            </div>
            {!single && labels && formatRange && (
                <>
                    <p className="text-center text-sm font-medium text-gray-900">
                        {formatRange({ from, to: end })} · {labels.days(days)}
                    </p>
                    <button
                        disabled={days > MAX_DAYS}
                        onClick={() => onApply({ from, to: end })}
                        className="w-full rounded-xl bg-brand py-3.5 font-semibold text-white disabled:opacity-40"
                    >
                        {labels.apply}
                    </button>
                </>
            )}
        </div>
    );
}
