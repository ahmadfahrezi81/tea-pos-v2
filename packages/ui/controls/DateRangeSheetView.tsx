import { ChevronLeft, ChevronRight } from "lucide-react";
import { useState, type ReactNode } from "react";

import { Badge } from "./Badge";
import { RadioMark } from "./ChoiceList";
import { MonthGrid } from "./MonthGrid";
import { FIRST_MONTH } from "./months";
import { STEP_ARROW, stepIcon } from "./MonthGrid";
import {
    iso,
    monthRange,
    utc,
    type DateRange,
    type RangePreset,
    type StoreChoice,
} from "./dateRange";
import { ICON } from "../lib/icon";
import { SectionLabel } from "../layout/SectionLabel";
import { Sheet } from "../layout/Sheet";

const MAX_DAYS = 400;
const span = (from: string, to: string) =>
    (utc(to).getTime() - utc(from).getTime()) / 86_400_000 + 1;

/**
 * Picks a range of whole days: a tap on a preset applies it and closes; Pick a month opens the
 * months (a tap applies); Custom opens a calendar (tap the first day, then the last, then Apply;
 * with `single`, the day tapped applies). With `store` (two stores or more), it opens on a menu: the
 * first three stores and the first three presets (a store's tap picks and stays, a preset's applies),
 * each with See all opening its whole list, and back returns to the menu. With `only`, the menu is
 * Store and Date rows instead.
 * Days are `2026-10-22`; none after `today`.
 */
export function DateRangeSheetView({
    open,
    onClose,
    value,
    onChange,
    today,
    presets,
    locale,
    labels,
    formatRange,
    firstMonth = FIRST_MONTH,
    single = false,
    only,
    store,
}: {
    open: boolean;
    onClose: () => void;
    value: DateRange;
    onChange: (range: DateRange) => void;
    today: string;
    presets: RangePreset[];
    locale: string;
    labels: {
        title: string;
        custom: string;
        month: string;
        apply: string;
        days: (n: number) => string;
    };
    formatRange: (range: DateRange) => string;
    /** The earliest month it reaches: the tenant's start. */
    firstMonth?: string;
    /** One day only: Custom's calendar applies the day tapped. */
    single?: boolean;
    /** Straight to the months or the calendar, no list and no back. */
    only?: "month" | "custom";
    store?: StoreChoice;
}) {
    // null: opens where the range came from, so changing a picked month stays in the months.
    const [chosen, setView] = useState<"menu" | "store" | "list" | "month" | "custom" | null>(null);
    const close = () => {
        setView(null);
        onClose();
    };
    const picked = presets.find((p) => p.from === value.from && p.to === value.to)?.key;
    const month = value.from.slice(0, 7);
    const whole = monthRange(month, today);
    const wholeMonth = whole.from === value.from && whole.to === value.to;
    // A preset that is a whole month (This month, a seller's months) still marks it in the months.
    const isMonth = !picked && wholeMonth;
    const withStore = !!store && store.options.length > 1;
    const dateView = only ?? (picked ? "list" : isMonth ? "month" : "custom");
    const view = chosen ?? (withStore ? "menu" : dateView);
    const toMenu = withStore ? () => setView("menu") : undefined;
    const back =
        view === "menu"
            ? undefined
            : view === "store" || view === "list" || only
              ? toMenu
              : () => setView("list");
    const row =
        "w-full flex items-center justify-between py-4 text-left text-[17px] font-medium text-gray-900 active:opacity-70";
    const more = (on: boolean) =>
        on ? <RadioMark on /> : <ChevronRight size={ICON} className="text-brand/90" />;
    // The menu's short lists: the first three, the picked one in the last place if further down.
    const SHORT = 3;
    const firstFew = <T,>(all: T[], on: (x: T) => boolean) => {
        const few = all.slice(0, SHORT);
        const p = all.find(on);
        return p && !few.includes(p) ? [...few.slice(0, SHORT - 1), p] : few;
    };
    const section = (title: string, go: () => void, rows: ReactNode) => (
        <div className="space-y-2">
            <div className="flex items-center justify-between">
                {/* Over a card, as on a screen: inset like Home's, not flush as a sheet's plain rows. */}
                <div className="pl-3">
                    <SectionLabel inset={false}>{title}</SectionLabel>
                </div>
                <button
                    onClick={go}
                    className="px-1 text-sm font-semibold text-brand active:opacity-70"
                >
                    {store?.seeAll} ›
                </button>
            </div>
            {/* A thin frame, as Home's Stores and Latest orders. */}
            <div className="rounded-2xl bg-slate-200/70 p-1">
                <div className="divide-y divide-gray-100 rounded-xl bg-white px-3">{rows}</div>
            </div>
        </div>
    );
    return (
        <Sheet
            open={open}
            onClose={close}
            title={
                view === "menu"
                    ? store!.menuTitle
                    : view === "store"
                      ? store!.label
                      : view === "custom"
                        ? labels.custom
                        : view === "month"
                          ? labels.month
                          : labels.title
            }
            onBack={back}
            grey={view === "menu" && !!store && !only}
        >
            {view === "menu" && store && !only ? (
                <div className="space-y-4">
                    {section(
                        store.label,
                        () => setView("store"),
                        firstFew(store.options, (o) => o.id === store.picked).map((o) => (
                            <button
                                key={o.id ?? "all"}
                                onClick={() => store.onPick(o.id)}
                                className={row}
                            >
                                <span className="flex min-w-0 items-center gap-2">
                                    <span className="truncate">{o.name}</span>
                                    {o.badge && <Badge>{o.badge}</Badge>}
                                </span>
                                <RadioMark on={o.id === store.picked} />
                            </button>
                        )),
                    )}
                    {section(
                        store.dateLabel,
                        () => setView("list"),
                        <>
                            {(picked
                                ? firstFew(presets, (p) => p.key === picked)
                                : presets.slice(0, SHORT - 1)
                            ).map((p) => (
                                <button
                                    key={p.key}
                                    onClick={() => {
                                        onChange({ from: p.from, to: p.to });
                                        close();
                                    }}
                                    className={row}
                                >
                                    {p.label}
                                    <RadioMark on={picked === p.key} />
                                </button>
                            ))}
                            {/* A month or custom range picked: it, last, opening its own view. */}
                            {!picked && (
                                <button onClick={() => setView(dateView)} className={row}>
                                    <span className="truncate">{formatRange(value)}</span>
                                    <RadioMark on />
                                </button>
                            )}
                        </>,
                    )}
                </div>
            ) : view === "menu" && store ? (
                <div className="divide-y divide-gray-100">
                    {[
                        {
                            label: store.label,
                            value: store.options.find((o) => o.id === store.picked)?.name ?? "",
                            go: () => setView("store"),
                        },
                        {
                            label: store.dateLabel,
                            value: formatRange(value),
                            go: () => setView(dateView),
                        },
                    ].map((r) => (
                        <button key={r.label} onClick={r.go} className={row}>
                            <span className="shrink-0">{r.label}</span>
                            <span className="flex min-w-0 items-center gap-1 text-gray-600">
                                <span className="truncate">{r.value}</span>
                                <ChevronRight size={ICON} className="shrink-0 text-brand/90" />
                            </span>
                        </button>
                    ))}
                </div>
            ) : view === "store" && store ? (
                <div className="divide-y divide-gray-100">
                    {store.options.map((o) => (
                        <button
                            key={o.id ?? "all"}
                            onClick={() => {
                                store.onPick(o.id);
                                setView("menu");
                            }}
                            className={row}
                        >
                            <span className="flex min-w-0 items-center gap-2">
                                <span className="truncate">{o.name}</span>
                                {o.badge && <Badge>{o.badge}</Badge>}
                            </span>
                            <RadioMark on={o.id === store.picked} />
                        </button>
                    ))}
                </div>
            ) : view === "month" ? (
                <MonthGrid
                    value={wholeMonth ? month : null}
                    first={firstMonth}
                    today={today}
                    locale={locale}
                    onPick={(m) => {
                        onChange(monthRange(m, today));
                        close();
                    }}
                />
            ) : view === "custom" ? (
                <Calendar
                    value={value}
                    firstMonth={firstMonth}
                    today={today}
                    locale={locale}
                    labels={labels}
                    formatRange={formatRange}
                    single={single}
                    onApply={(r) => {
                        onChange(r);
                        close();
                    }}
                />
            ) : (
                <div className="divide-y divide-gray-100">
                    {presets.map((p) => (
                        <button
                            key={p.key}
                            onClick={() => {
                                onChange({ from: p.from, to: p.to });
                                close();
                            }}
                            className={row}
                        >
                            {p.label}
                            <RadioMark on={picked === p.key} />
                        </button>
                    ))}
                    <button onClick={() => setView("month")} className={row}>
                        {labels.month}
                        {more(isMonth)}
                    </button>
                    <button onClick={() => setView("custom")} className={row}>
                        {labels.custom}
                        {more(!picked && !isMonth)}
                    </button>
                </div>
            )}
        </Sheet>
    );
}

function Calendar({
    value,
    firstMonth,
    today,
    locale,
    labels,
    formatRange,
    single,
    onApply,
}: {
    single: boolean;
    value: DateRange;
    firstMonth: string;
    today: string;
    locale: string;
    labels: { apply: string; days: (n: number) => string };
    formatRange: (range: DateRange) => string;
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

    return (
        <div className="space-y-3">
            <div className="flex items-center justify-between">
                <button
                    onClick={() => step(-1)}
                    disabled={month <= firstMonth}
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
                    disabled={month >= today.slice(0, 7)}
                    className={`${STEP_ARROW} disabled:opacity-30`}
                    aria-label="›"
                >
                    <ChevronRight {...stepIcon} />
                </button>
            </div>
            <div className="grid grid-cols-7 text-center">
                {weekdays.map((d, i) => (
                    <span key={i} className="py-1 text-sm font-semibold text-gray-900">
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
                            disabled={day > today || day < `${firstMonth}-01`}
                            onClick={() => tap(day)}
                            className={`h-11 text-base font-medium disabled:opacity-30 ${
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
                    <span key={`after-${i}`} className="h-11" />
                ))}
            </div>
            {!single && (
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
