import type { LucideIcon } from "lucide-react";
import { useState } from "react";

import { Calendar } from "../controls/Calendar";
import { Sheet } from "../layout/Sheet";
import { PickRow } from "./PickRow";

/**
 * A day, picked in our own sheet (the phone's date input breaks on iOS): quick days as pills on top,
 * then a month of days; a tap picks and closes. `text` is the day as the row shows it.
 */
export function DateInput({
    value,
    onChange,
    text,
    title,
    rowIcon,
    quick = [],
    max,
    firstMonth,
    locale,
}: {
    value: string;
    onChange: (day: string) => void;
    text: string;
    title: string;
    rowIcon?: LucideIcon;
    /** Today, Yesterday… */
    quick?: { label: string; value: string }[];
    /** The last day offered; none: any. */
    max?: string;
    firstMonth?: string;
    locale: string;
}) {
    const [open, setOpen] = useState(false);
    const pick = (day: string) => {
        onChange(day);
        setOpen(false);
    };
    return (
        <>
            <PickRow icon={rowIcon} onClick={() => setOpen(true)}>
                <span className="truncate">{text}</span>
            </PickRow>
            <Sheet open={open} onClose={() => setOpen(false)} title={title}>
                <div className="space-y-4 pb-2">
                    {quick.length > 0 && (
                        <div className="flex gap-2">
                            {quick.map((q) => (
                                <button
                                    key={q.value}
                                    type="button"
                                    onClick={() => pick(q.value)}
                                    className={`rounded-full px-4 py-2.5 text-[16px] font-semibold ${q.value === value ? "bg-brand text-white" : "bg-slate-100 text-gray-900"}`}
                                >
                                    {q.label}
                                </button>
                            ))}
                        </div>
                    )}
                    <Calendar
                        key={value}
                        single
                        value={{ from: value, to: value }}
                        max={max}
                        firstMonth={firstMonth}
                        locale={locale}
                        onApply={(r) => pick(r.from)}
                    />
                </div>
            </Sheet>
        </>
    );
}
