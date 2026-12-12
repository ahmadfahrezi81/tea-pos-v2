import { useEffect, useState, type ComponentType, type CSSProperties } from "react";

/** A tap on a switch whose screen remounts (`group`): the choice it was on, read by the new screen. */
const tapped = new Map<string, number>();

/**
 * The choice a switch was on before the current one, so its pill and its content slide from that
 * side. With `group`, it survives the screen remounting (seller's POS / Manage are two routes).
 */
export function useSwitchFrom(index: number, group?: string): number {
    const [s, setS] = useState(() => ({
        index,
        from: group !== undefined ? (tapped.get(group) ?? index) : index,
    }));
    useEffect(() => {
        if (group !== undefined) tapped.delete(group);
    }, [group]);
    if (s.index !== index) setS({ index, from: s.index });
    return s.from;
}

/** The class for what a switch shows: in from the right when the pick moved right. */
export const slideFrom = (from: number, to: number) =>
    to > from ? "animate-slide-from-right" : to < from ? "animate-slide-from-left" : "";

/**
 * Pick one of a few short words, side by side; the compact ChoiceList. The white pill slides to
 * the picked one. `lg`: seller's POS / Manage look, each word with its icon.
 */
export function Segmented<T extends string>({
    choices,
    value,
    onChange,
    disabled = false,
    size = "md",
    group,
}: {
    choices: {
        value: T;
        label: string;
        icon?: ComponentType<{ size?: number; strokeWidth?: number }>;
    }[];
    value: T;
    onChange: (value: T) => void;
    disabled?: boolean;
    size?: "md" | "lg";
    /** For a switch that changes route: see `useSwitchFrom`. */
    group?: string;
}) {
    const lg = size === "lg";
    const index = Math.max(
        0,
        choices.findIndex((c) => c.value === value),
    );
    const from = useSwitchFrom(index, group);
    const at = (i: number) => `translateX(calc(${i} * (100% + 3px)))`;
    return (
        <div
            className={`relative flex gap-[3px] rounded-xl p-[3px] ${lg ? "bg-slate-200" : "bg-slate-100"}`}
        >
            <span
                key={`${from}-${index}`}
                aria-hidden
                className="absolute top-[3px] bottom-[3px] left-[3px] animate-switch-pill rounded-lg bg-white shadow-sm"
                style={
                    {
                        width: `calc((100% - ${3 * (choices.length + 1)}px) / ${choices.length})`,
                        transform: at(index),
                        "--switch-from": at(from),
                    } as CSSProperties
                }
            />
            {choices.map((c, i) => {
                const on = i === index;
                return (
                    <button
                        key={c.value}
                        type="button"
                        disabled={disabled}
                        onClick={() => {
                            if (on) return;
                            if (group !== undefined) tapped.set(group, index);
                            onChange(c.value);
                        }}
                        className={
                            lg
                                ? `relative flex flex-1 items-center justify-center gap-2 rounded-lg px-3.5 py-1.5 text-lg font-semibold transition-colors duration-200 disabled:opacity-40 ${on ? "text-slate-950" : "text-slate-600"}`
                                : "relative flex flex-1 items-center justify-center gap-1.5 rounded-lg py-2 text-sm font-semibold text-gray-900 disabled:opacity-40"
                        }
                    >
                        {c.icon && <c.icon size={lg ? 20 : 16} strokeWidth={2.25} />}
                        {c.label}
                    </button>
                );
            })}
        </div>
    );
}
