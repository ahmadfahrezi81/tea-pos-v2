import { Check } from "lucide-react";

/** The square of a row that is ticked with others; to pick only one, `RadioMark`. */
export function TickMark({ on }: { on: boolean }) {
    return (
        <span
            className={`flex size-6 shrink-0 items-center justify-center rounded-md border-2 ${
                on ? "border-brand bg-brand text-white" : "border-gray-300 bg-white"
            }`}
        >
            {on && <Check size={16} strokeWidth={4} />}
        </span>
    );
}
