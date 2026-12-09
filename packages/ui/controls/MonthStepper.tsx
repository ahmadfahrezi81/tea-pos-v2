import { ChevronLeft, ChevronRight } from "lucide-react";
import { useState } from "react";

import { Sheet } from "../layout/Sheet";
import { MonthGrid, STEP_ARROW, stepIcon } from "./MonthGrid";

export { STEP_ARROW, stepIcon };
import { FIRST_MONTH } from "./months";

/**
 * The month bar: ‹ December 2026 ›, the year in the brand colour. Months are "YYYY-MM"; the label
 * is the caller's. With `pick`, a tap on the label opens the months in a sheet; nothing after
 * `pick.today`'s month.
 */
export function MonthStepper({
    month,
    label,
    onChange,
    pick,
    first = FIRST_MONTH,
}: {
    month: string;
    label: string;
    onChange: (month: string) => void;
    pick?: { title: string; today: string; locale: string };
    /** The earliest month it goes to. */
    first?: string;
}) {
    const [open, setOpen] = useState(false);
    const step = (by: number) => {
        const [y, m] = month.split("-").map(Number);
        const d = new Date(Date.UTC(y!, m! - 1 + by, 1));
        onChange(d.toISOString().slice(0, 7));
    };
    // "Dec 2026": the year apart, in the brand colour.
    const year = /^\d{4}$/.test(label.slice(-4)) ? label.slice(-4) : "";
    const name = year ? label.slice(0, -4).trimEnd() : label;
    const text = (
        <span className="truncate text-lg font-bold text-gray-900">
            {name} {year && <span className="text-brand">{year}</span>}
        </span>
    );
    return (
        <div className="flex items-center justify-between gap-2 bg-white rounded-xl px-2 py-1.5">
            <button
                onClick={() => step(-1)}
                disabled={month <= first}
                className={STEP_ARROW}
                aria-label="‹"
            >
                <ChevronLeft {...stepIcon} />
            </button>
            {pick ? (
                <button
                    onClick={() => setOpen(true)}
                    className="flex min-w-0 items-center rounded-lg px-2 py-1 active:bg-slate-100"
                >
                    {text}
                </button>
            ) : (
                <p className="min-w-0 px-2 py-1">{text}</p>
            )}
            <button
                onClick={() => step(1)}
                disabled={!!pick && month >= pick.today.slice(0, 7)}
                className={STEP_ARROW}
                aria-label="›"
            >
                <ChevronRight {...stepIcon} />
            </button>
            {pick && (
                <Sheet open={open} onClose={() => setOpen(false)} title={pick.title}>
                    <MonthGrid
                        // Opens on the shown month's year each time.
                        key={String(open)}
                        value={month}
                        first={first}
                        today={pick.today}
                        locale={pick.locale}
                        onPick={(m) => {
                            onChange(m);
                            setOpen(false);
                        }}
                    />
                </Sheet>
            )}
        </div>
    );
}
