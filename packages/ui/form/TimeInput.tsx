import type { LucideIcon } from "lucide-react";
import { useState } from "react";

import { Sheet } from "../layout/Sheet";
import { PickRow } from "./PickRow";

const pad = (n: number) => String(n).padStart(2, "0");
/** Every half hour of a day. */
const TIMES = Array.from(
    { length: 48 },
    (_, i) => `${pad(Math.floor(i / 2))}:${i % 2 ? "30" : "00"}`,
);

/**
 * A time of day (`07:30`), picked in our own sheet (the phone's time input breaks on iOS): every half
 * hour in a grid, opening at the one picked (else 06:00). A time off the grid, saved before, is kept.
 */
export function TimeInput({
    value,
    onChange,
    text,
    title,
    rowIcon,
    onClear,
    clearLabel,
}: {
    value: string;
    onChange: (time: string) => void;
    text: string;
    title: string;
    rowIcon?: LucideIcon;
    onClear?: () => void;
    clearLabel?: string;
}) {
    const [open, setOpen] = useState(false);
    return (
        <>
            <PickRow
                icon={rowIcon}
                muted={!value}
                onClick={() => setOpen(true)}
                onClear={onClear}
                clearLabel={clearLabel}
            >
                <span className="truncate">{text}</span>
            </PickRow>
            <TimeSheet
                open={open}
                onClose={() => setOpen(false)}
                title={title}
                value={value}
                onChange={onChange}
            />
        </>
    );
}

/** TimeInput's sheet by itself; `from` and `to` leave out the times before and after. */
export function TimeSheet({
    open,
    onClose,
    title,
    value,
    onChange,
    from = "00:00",
    to = "23:59",
}: {
    open: boolean;
    onClose: () => void;
    title: string;
    value: string;
    onChange: (time: string) => void;
    from?: string;
    to?: string;
}) {
    const all = value && !TIMES.includes(value) ? [...TIMES, value].sort() : TIMES;
    const times = all.filter((x) => x >= from && x <= to);
    const start = value || "06:00";
    return (
        <Sheet open={open} onClose={onClose} title={title}>
            <div
                // Opens at the time picked, else the morning, not at midnight.
                ref={(el) => {
                    const b = el?.querySelector<HTMLElement>("[data-start]");
                    // After the sheet's first layout, or its height is not known yet.
                    if (el && b)
                        requestAnimationFrame(() => {
                            el.scrollTop = b.offsetTop - el.clientHeight / 2;
                        });
                }}
                className="relative grid max-h-[50vh] grid-cols-4 gap-2 overflow-y-auto pb-2"
            >
                {times.map((x) => (
                    <button
                        key={x}
                        type="button"
                        data-start={x === start || undefined}
                        onClick={() => {
                            onChange(x);
                            onClose();
                        }}
                        className={`h-12 rounded-xl text-[16px] font-semibold ${x === value ? "bg-brand text-white" : "bg-slate-100 text-gray-900"}`}
                    >
                        {x}
                    </button>
                ))}
            </div>
        </Sheet>
    );
}
