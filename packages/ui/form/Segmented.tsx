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
        /** A count shown as a pill after the word; none at 0. */
        badge?: number;
    }[];
    value: T;
    onChange: (value: T) => void;
    disabled?: boolean;
    size?: "md" | "lg";
    /** For a switch that changes route: see `useSwitchFrom`. */
    group?: string;
}) {
    const lg = size === "lg";
    const counts = choices.some((c) => c.badge !== undefined);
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
                                ? `@container relative flex min-w-0 flex-1 rounded-lg py-1.5 text-lg font-semibold whitespace-nowrap transition-colors duration-200 disabled:opacity-40 ${on ? "text-slate-950" : "text-slate-600"}`
                                : "@container relative flex min-w-0 flex-1 rounded-lg py-2 text-sm font-semibold whitespace-nowrap text-gray-900 disabled:opacity-40"
                        }
                    >
                        {/* A switch with counts gives a narrow half to the word and its count, not the icon. */}
                        <span
                            className={`flex w-full min-w-0 items-center justify-center ${lg ? "gap-2 px-3.5" : "gap-1.5"} ${counts ? "@max-[11rem]:gap-1.5 @max-[11rem]:px-2" : ""}`}
                        >
                            {c.icon && (
                                <span
                                    className={counts ? "shrink-0 @max-[11rem]:hidden" : "shrink-0"}
                                >
                                    <c.icon size={lg ? 20 : 16} strokeWidth={2.25} />
                                </span>
                            )}
                            <span className="truncate">{c.label}</span>
                            {!!c.badge && (
                                <span className="h-5 min-w-6 shrink-0 rounded-full bg-brand px-1.5 text-center text-xs leading-5 font-bold text-white">
                                    {c.badge > 99 ? "99+" : c.badge}
                                </span>
                            )}
                        </span>
                    </button>
                );
            })}
        </div>
    );
}
