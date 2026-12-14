import type { LucideIcon } from "lucide-react";

/** A few choices as tiles, three to a row, so a filter fits on one screen. */
export default function TileChoices({
    value,
    onChange,
    choices,
}: {
    value: string;
    onChange: (v: string) => void;
    choices: { value: string; label: string; icon: LucideIcon }[];
}) {
    return (
        <div className="grid grid-cols-3 gap-2">
            {choices.map((c) => {
                const on = c.value === value;
                return (
                    <button
                        key={c.value}
                        type="button"
                        onClick={() => onChange(c.value)}
                        className={`flex min-w-0 flex-col items-center gap-1.5 rounded-xl border-2 px-1 py-3 text-[15px] font-semibold active:opacity-70 ${on ? "border-brand bg-brand/10 text-gray-900" : "border-slate-100 bg-white text-gray-900"}`}
                    >
                        <c.icon size={22} className={on ? "text-brand" : "text-gray-700"} />
                        <span className="w-full truncate text-center">{c.label}</span>
                    </button>
                );
            })}
        </div>
    );
}
