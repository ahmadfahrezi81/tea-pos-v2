import { ChevronRight, Store } from "lucide-react";
import { useState, type ReactNode } from "react";

import { Badge } from "./Badge";
import { Calendar } from "./Calendar";
import { RadioMark } from "./ChoiceList";
import { MonthGrid } from "./MonthGrid";
import { FIRST_MONTH } from "./months";
import { monthRange, type DateRange, type RangePreset, type StoreChoice } from "./dateRange";
import { ICON } from "../lib/icon";
import { SectionLabel } from "../layout/SectionLabel";
import { Sheet } from "../layout/Sheet";

/**
 * Picks a range of whole days: a tap on a preset applies it and closes; Pick a month opens the
 * months (a tap applies); Custom opens a calendar (tap the first day, then the last, then Apply;
 * with `single`, the day tapped applies). With `store`, it opens on a menu: the picked store in one
 * row (Change opens the others; a pick returns to the menu), and under it the calendar or the months
 * (`only`).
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
    const withStore = !!store;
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
    const storeRow = (o: StoreChoice["options"][number], onTap: () => void) => (
        <button key={o.id ?? "all"} onClick={onTap} className={row}>
            <span className="flex min-w-0 items-center gap-2">
                <span className="truncate">{o.name}</span>
                {o.badge && <Badge>{o.badge}</Badge>}
            </span>
            <RadioMark on={o.id === store?.picked} />
        </button>
    );
    const more = (on: boolean) =>
        on ? <RadioMark on /> : <ChevronRight size={ICON} className="text-brand/90" />;
    const months = (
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
    );
    const calendarProps = {
        value,
        firstMonth,
        max: today,
        locale,
        labels,
        formatRange,
        single,
        onApply: (r: DateRange) => {
            onChange(r);
            close();
        },
    };
    const section = (title: string, rows: ReactNode) => (
        <div className="space-y-2">
            {/* Over a card, as on a screen: inset like Home's, not flush as a sheet's plain rows. */}
            <div className="pl-3">
                <SectionLabel inset={false}>{title}</SectionLabel>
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
            grey={view === "menu"}
        >
            {view === "menu" && store ? (
                <div className="space-y-4">
                    <StorePicked store={store} onChange={() => setView("store")} />
                    {/* The calendar or the months right here, under the store. */}
                    {section(
                        store.dateLabel,
                        <div className="py-3">
                            {only === "month" ? (
                                months
                            ) : (
                                <Calendar key={value.from} {...calendarProps} compact />
                            )}
                        </div>,
                    )}
                </div>
            ) : view === "store" && store ? (
                <div className="divide-y divide-gray-100">
                    {store.options.map((o) =>
                        storeRow(o, () => {
                            store.onPick(o.id);
                            setView("menu");
                        }),
                    )}
                </div>
            ) : view === "month" ? (
                months
            ) : view === "custom" ? (
                <Calendar {...calendarProps} />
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

/** The menu's store, one row: the picked one, and Change to see the rest; with one store, only it. */
function StorePicked({ store, onChange }: { store: StoreChoice; onChange: () => void }) {
    const o = store.options.find((x) => x.id === store.picked) ?? store.options[0];
    const many = store.options.length > 1;
    const body = (
        <>
            <Store size={ICON} className="shrink-0 text-gray-900" />
            <span className="min-w-0 flex-1 truncate">{o?.name}</span>
            {o?.badge && <Badge>{o.badge}</Badge>}
            {many && (
                <span className="flex shrink-0 items-center text-sm font-semibold text-brand">
                    {store.change}
                    <ChevronRight size={18} />
                </span>
            )}
        </>
    );
    const box =
        "flex w-full items-center gap-3 rounded-xl bg-white px-3 py-4 text-left text-[17px] font-medium text-gray-900";
    return (
        <div className="rounded-2xl bg-slate-200/70 p-1">
            {many ? (
                <button onClick={onChange} className={`${box} active:opacity-70`}>
                    {body}
                </button>
            ) : (
                <div className={box}>{body}</div>
            )}
        </div>
    );
}
