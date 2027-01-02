import type { LucideIcon } from "lucide-react";
import { useState } from "react";

import { Sheet } from "../layout/Sheet";
import { PickRow } from "./PickRow";
import { Wheel, Wheels } from "./Wheel";

/**
 * A time of day (`07:30`), picked in our own sheet (the phone's time input breaks on iOS): hours and
 * half hours on two wheels, opening at the one picked (else 06:00). Minutes saved before stay a choice.
 */
export function TimeInput({
    value,
    onChange,
    text,
    title,
    done,
    rowIcon,
    onClear,
    clearLabel,
}: {
    value: string;
    onChange: (time: string) => void;
    text: string;
    title: string;
    /** The button's word. */
    done: string;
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
                done={done}
                value={value}
                onChange={onChange}
            />
        </>
    );
}

type Times = {
    value: string;
    onChange: (time: string) => void;
    /** The button's word. */
    done: string;
    /** The first and last time that can be picked. */
    from?: string;
    to?: string;
};

/** TimeInput's sheet by itself. Nothing changes until its button. */
export function TimeSheet({
    open,
    onClose,
    title,
    onChange,
    ...times
}: Times & { open: boolean; onClose: () => void; title: string }) {
    return (
        <Sheet open={open} onClose={onClose} title={title}>
            <TimePicker
                {...times}
                title={title}
                onChange={(time) => {
                    onChange(time);
                    onClose();
                }}
            />
        </Sheet>
    );
}

const HOURS = Array.from({ length: 24 }, (_, h) => String(h).padStart(2, "0"));

function TimePicker({
    value,
    onChange,
    done,
    from = "00:00",
    to = "23:59",
    title,
}: Times & { title: string }) {
    const [time, setTime] = useState(value || "06:00");
    const halves = ["00", "30"];
    const saved = value.slice(3);
    const steps = saved && !halves.includes(saved) ? [...halves, saved].sort() : halves;
    const minutesOf = (hour: string) =>
        steps.filter((m) => `${hour}:${m}` >= from && `${hour}:${m}` <= to);
    const [hour, minute] = [time.slice(0, 2), time.slice(3)];
    return (
        <div className="space-y-4 pb-2">
            <Wheels label={title}>
                <Wheel
                    label="HH"
                    items={HOURS.filter((h) => minutesOf(h).length > 0)}
                    value={hour}
                    onChange={(h) => {
                        const minutes = minutesOf(h);
                        setTime(`${h}:${minutes.includes(minute) ? minute : minutes[0]}`);
                    }}
                />
                <span aria-hidden className="self-center pb-1 text-[26px] font-bold text-gray-900">
                    :
                </span>
                <Wheel
                    label="MM"
                    items={minutesOf(hour)}
                    value={minute}
                    onChange={(m) => setTime(`${hour}:${m}`)}
                />
            </Wheels>
            <button
                type="button"
                onClick={() => onChange(time)}
                className="w-full rounded-xl bg-brand py-4 text-base font-semibold text-white active:opacity-80"
            >
                {done}
            </button>
        </div>
    );
}
