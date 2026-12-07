import { ChevronLeft, ChevronRight } from "lucide-react";
import { useState } from "react";

import { FIRST_MONTH } from "./months";

/** A ‹ › button for stepping through periods: a grey square with a bold chevron. */
export const STEP_ARROW =
    "size-11 shrink-0 flex items-center justify-center rounded-xl bg-slate-100 text-gray-900 active:scale-95 active:bg-slate-200 disabled:opacity-30";
export const stepIcon = { size: 26, strokeWidth: 2.75 } as const;

/** A year's months in a grid, ‹ › for other years; none after `today`'s month or before `first`. */
export function MonthGrid({
    value,
    today,
    locale,
    onPick,
    first = FIRST_MONTH,
}: {
    value: string | null;
    today: string;
    locale: string;
    onPick: (month: string) => void;
    first?: string;
}) {
    const [year, setYear] = useState(Number((value ?? today).slice(0, 4)));
    const thisMonth = today.slice(0, 7);
    const name = new Intl.DateTimeFormat(locale, { month: "short", timeZone: "UTC" });
    return (
        <div className="space-y-3">
            <div className="flex items-center justify-between">
                <button
                    onClick={() => setYear(year - 1)}
                    disabled={year <= Number(first.slice(0, 4))}
                    className={`${STEP_ARROW} disabled:opacity-30`}
                    aria-label="‹"
                >
                    <ChevronLeft {...stepIcon} />
                </button>
                <p className="font-bold text-gray-900">{year}</p>
                <button
                    onClick={() => setYear(year + 1)}
                    disabled={year >= Number(today.slice(0, 4))}
                    className={`${STEP_ARROW} disabled:opacity-30`}
                    aria-label="›"
                >
                    <ChevronRight {...stepIcon} />
                </button>
            </div>
            <div className="grid grid-cols-3 gap-2 pb-2">
                {Array.from({ length: 12 }, (_, i) => {
                    const month = `${year}-${String(i + 1).padStart(2, "0")}`;
                    return (
                        <button
                            key={month}
                            disabled={month > thisMonth || month < first}
                            onClick={() => onPick(month)}
                            className={`h-12 rounded-xl text-base font-semibold disabled:opacity-30 active:opacity-70 ${
                                month === value
                                    ? "bg-brand text-white"
                                    : "bg-gray-100 text-gray-900"
                            }`}
                        >
                            {name.format(new Date(Date.UTC(year, i, 1)))}
                        </button>
                    );
                })}
            </div>
        </div>
    );
}
