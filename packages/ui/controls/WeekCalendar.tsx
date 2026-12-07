import { ArrowDown, ArrowUp, ChevronLeft, ChevronRight } from "lucide-react";

import { STEP_ARROW, stepIcon } from "./MonthGrid";

/** What the calendar shows: the week (or, opened, the month) around `anchor`, a `YYYY-MM-DD`. */
export type CalendarView = { anchor: string; month: boolean };

/** A day's mark under its number: something still to do, or all of it done. */
export type DayMark = "open" | "done";

const DAY = 86_400_000;
const utc = (d: string) => new Date(`${d}T00:00:00Z`);
const iso = (d: Date) => d.toISOString().slice(0, 10);
const addDays = (d: string, n: number) => iso(new Date(utc(d).getTime() + n * DAY));
// Monday first, as the pay weeks.
const monday = (d: string) => addDays(d, -((utc(d).getUTCDay() + 6) % 7));

/** The first and last day the view shows: a week, or the whole weeks around a month. */
export function viewRange({ anchor, month }: CalendarView): { from: string; to: string } {
    if (!month) return { from: monday(anchor), to: addDays(monday(anchor), 6) };
    const first = `${anchor.slice(0, 7)}-01`;
    const last = iso(
        new Date(Date.UTC(utc(first).getUTCFullYear(), utc(first).getUTCMonth() + 1, 0)),
    );
    return { from: monday(first), to: addDays(monday(last), 6) };
}

/**
 * A week of days, as Apple Calendar on a phone: ‹ › a week at a time; the month's name opens the
 * whole month, and picking a day folds it back to that day's week. Today is ringed, the picked day
 * filled, a dot under a day with something on it.
 */
export function WeekCalendar({
    value,
    today,
    locale,
    view,
    onView,
    onPick,
    marks,
}: {
    value: string;
    today: string;
    locale: string;
    view: CalendarView;
    onView: (view: CalendarView) => void;
    onPick: (day: string) => void;
    marks: Record<string, DayMark>;
}) {
    const { from, to } = viewRange(view);
    const days: string[] = [];
    for (let d = from; d <= to; d = addDays(d, 1)) days.push(d);
    const fmt = (o: Intl.DateTimeFormatOptions) =>
        new Intl.DateTimeFormat(locale, { ...o, timeZone: "UTC" });
    const weekdays = days.slice(0, 7).map((d) => fmt({ weekday: "narrow" }).format(utc(d)));
    const step = (n: number) => {
        const a = utc(view.anchor);
        const anchor = view.month
            ? iso(new Date(Date.UTC(a.getUTCFullYear(), a.getUTCMonth() + n, 1)))
            : addDays(view.anchor, 7 * n);
        onView({ ...view, anchor });
    };
    // An arrow, not a chevron: a chevron opens a sheet elsewhere (the month picker).
    const Toggle = view.month ? ArrowUp : ArrowDown;
    return (
        <div className="space-y-2 rounded-2xl bg-white p-3">
            <div className="flex items-center justify-between">
                <button
                    type="button"
                    onClick={() => step(-1)}
                    className={STEP_ARROW}
                    aria-label="‹"
                >
                    <ChevronLeft {...stepIcon} />
                </button>
                <button
                    type="button"
                    onClick={() => onView({ anchor: value, month: !view.month })}
                    className="flex items-center gap-1 rounded-xl px-3 py-2 text-[17px] font-bold text-gray-900 active:bg-slate-100"
                >
                    {fmt({
                        month: "long",
                        year: view.anchor.slice(0, 4) === today.slice(0, 4) ? undefined : "numeric",
                    }).format(utc(view.month ? view.anchor : addDays(from, 3)))}
                    <Toggle size={20} strokeWidth={2.5} className="text-brand" />
                </button>
                <button type="button" onClick={() => step(1)} className={STEP_ARROW} aria-label="›">
                    <ChevronRight {...stepIcon} />
                </button>
            </div>
            <div className="grid grid-cols-7 text-center">
                {weekdays.map((d, i) => (
                    <span key={i} className="py-1 text-sm font-semibold text-gray-700">
                        {d}
                    </span>
                ))}
                {days.map((d) => {
                    const picked = d === value;
                    const outside = view.month && d.slice(0, 7) !== view.anchor.slice(0, 7);
                    const mark = marks[d];
                    return (
                        <button
                            key={d}
                            type="button"
                            aria-pressed={picked}
                            aria-label={fmt({
                                weekday: "long",
                                day: "numeric",
                                month: "long",
                            }).format(utc(d))}
                            onClick={() => {
                                onPick(d);
                                onView({ anchor: d, month: false });
                            }}
                            className="flex flex-col items-center gap-0.5 py-1"
                        >
                            <span
                                className={`flex size-10 items-center justify-center rounded-full text-[16px] font-semibold ${
                                    picked
                                        ? "bg-brand text-white"
                                        : d === today
                                          ? "text-brand ring-2 ring-brand ring-inset"
                                          : outside
                                            ? "text-gray-500"
                                            : "text-gray-900"
                                }`}
                            >
                                {Number(d.slice(8))}
                            </span>
                            <span
                                className={`size-1.5 rounded-full ${
                                    mark === "open"
                                        ? "bg-brand"
                                        : mark === "done"
                                          ? "bg-gray-400"
                                          : "bg-transparent"
                                }`}
                            />
                        </button>
                    );
                })}
            </div>
        </div>
    );
}
