import { useLayoutEffect, useRef, type ReactNode } from "react";

const ROW = 52;

/**
 * A column that scrolls and stops on a row, as the phone's own picker: the one in the middle is picked.
 * A row can be tapped too. The phone's own scrolling and snapping, so nothing is animated here.
 */
export function Wheel({
    items,
    value,
    onChange,
    label,
}: {
    items: string[];
    value: string;
    onChange: (value: string) => void;
    /** For a screen reader. */
    label: string;
}) {
    const ref = useRef<HTMLDivElement>(null);
    const at = Math.max(0, items.indexOf(value));
    // Opens on the value, and follows when it or the rows change; never while a finger has it there already.
    useLayoutEffect(() => {
        const el = ref.current;
        if (el && Math.round(el.scrollTop / ROW) !== at) el.scrollTop = at * ROW;
    }, [at, items.length]);
    return (
        <div
            ref={ref}
            role="listbox"
            aria-label={label}
            onScroll={(e) => {
                const item = items[Math.round(e.currentTarget.scrollTop / ROW)];
                if (item !== undefined && item !== value) onChange(item);
            }}
            style={{ height: ROW * 5, paddingBlock: ROW * 2 }}
            className="relative w-24 snap-y snap-mandatory overflow-y-auto overscroll-contain no-scrollbar"
        >
            {items.map((item, i) => (
                <button
                    key={item}
                    type="button"
                    role="option"
                    aria-selected={item === value}
                    onClick={() => ref.current?.scrollTo({ top: i * ROW, behavior: "smooth" })}
                    style={{ height: ROW }}
                    className={`flex w-full snap-center items-center justify-center text-[26px] tabular-nums ${item === value ? "font-bold text-gray-900" : "font-medium text-gray-600"}`}
                >
                    {item}
                </button>
            ))}
        </div>
    );
}

/** The wheels side by side, over the band that marks the picked row; the rows fade towards both ends. */
export function Wheels({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div role="group" aria-label={label} className="relative isolate flex justify-center gap-2">
            <div
                aria-hidden
                style={{ height: ROW }}
                className="absolute inset-x-0 top-1/2 -z-10 -translate-y-1/2 rounded-2xl bg-slate-100"
            />
            {children}
            {["top-0 bg-linear-to-b", "bottom-0 bg-linear-to-t"].map((edge) => (
                <div
                    key={edge}
                    aria-hidden
                    style={{ height: ROW * 1.5 }}
                    className={`pointer-events-none absolute inset-x-0 from-white to-white/0 ${edge}`}
                />
            ))}
        </div>
    );
}
