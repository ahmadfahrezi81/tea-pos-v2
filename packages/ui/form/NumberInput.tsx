import { Pencil } from "lucide-react";
import { useState } from "react";
import { ICON } from "../lib/icon";
import { NUMBER_MAX } from "../lib/limits";

const show = (v: number | null, raw: boolean) =>
    v === null ? "" : raw ? String(v) : v.toLocaleString("id-ID");

/**
 * The old apps' number field: digits only, grouped as rupiah (`15.000`), with a prefix (`Rp`) or a
 * unit after the value. `null` is empty; 0 is a real value.
 */
export function NumberInput({
    value,
    onChange,
    placeholder = "0",
    currency = false,
    unit,
    prefix,
    raw = false,
    bare = false,
    small = false,
    wide = false,
    overwrite = false,
    label,
}: {
    value: number | null;
    onChange: (value: number | null) => void;
    placeholder?: string;
    currency?: boolean;
    unit?: string;
    prefix?: string;
    /** No grouping: for counts that are not amounts. */
    raw?: boolean;
    /** A small box in a list's row, the number in its middle, between a − and a +. */
    small?: boolean;
    /** Small, with room for thousands. */
    wide?: boolean;
    /** No box: the first line of a form card, as a task's title. */
    bare?: boolean;
    /** A tap selects the number, so typing replaces it. */
    overwrite?: boolean;
    /** What a reader hears, when no visible label names it. */
    label?: string;
}) {
    const [text, setText] = useState(show(value, raw));
    const [last, setLast] = useState(value);
    // A new value from outside (the form reset, data arriving) replaces what is shown.
    if (value !== last) {
        setLast(value);
        setText(show(value, raw));
    }
    const change = (input: string) => {
        const typed = input.replace(/\D/g, "");
        // A digit too many is not taken, as with a text's maxLength.
        const digits = Number(typed) > NUMBER_MAX ? text.replace(/\D/g, "") : typed;
        const num = digits === "" ? null : Number(digits);
        setText(num === null || raw ? digits : num.toLocaleString("id-ID"));
        setLast(num);
        onChange(num);
    };
    return (
        <label
            className={
                small
                    ? `flex h-11 ${wide ? "w-20" : "w-14"} shrink-0 items-center rounded-xl border-2 border-gray-100 bg-gray-50 px-1 focus-within:border-brand`
                    : bare
                      ? "group flex items-center gap-2 py-1"
                      : "group flex items-center gap-2 p-4 px-3 border-2 border-gray-100 rounded-2xl bg-gray-50 transition-colors focus-within:border-brand focus-within:ring-2 focus-within:ring-brand/20"
            }
        >
            <div className="flex items-center gap-2 min-w-0 flex-1">
                {(currency || prefix) && (
                    <span className="text-2xl font-bold text-gray-600 shrink-0">
                        {prefix ?? "Rp"}
                    </span>
                )}
                {/* Sized to its value, so a unit follows the digits instead of the field's far edge. */}
                <input
                    type="text"
                    inputMode="numeric"
                    aria-label={label}
                    value={text}
                    onChange={(e) => change(e.target.value)}
                    // A frame later, or the tap undoes it.
                    onFocus={(e) => {
                        const input = e.currentTarget;
                        if (overwrite) requestAnimationFrame(() => input.select());
                    }}
                    placeholder={placeholder}
                    size={Math.max((text || placeholder).length, 1)}
                    className={`font-bold text-gray-900 border-none outline-none bg-transparent max-w-full min-w-0 placeholder:text-gray-400 ${small ? "w-full text-center text-[18px]" : "text-2xl field-sizing-content"}`}
                />
                {unit && <span className="text-2xl font-bold text-gray-600 shrink-0">{unit}</span>}
            </div>
            {text !== "" && !bare && !small && (
                <Pencil
                    size={ICON}
                    strokeWidth={2.5}
                    className="text-gray-600 shrink-0 group-focus-within:hidden"
                />
            )}
        </label>
    );
}
