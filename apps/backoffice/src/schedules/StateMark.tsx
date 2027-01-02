import { Check, LoaderCircle, Minus, X } from "lucide-react";

import type { ScheduleRun } from "./data";

/** How it went, as GitHub's marks: a filled circle, its sign never by colour alone. None: off, or never run. */
export function StateMark({ state, label }: { state?: ScheduleRun["state"]; label: string }) {
    const [Icon, tone] = {
        ok: [Check, "bg-green-600 text-white"] as const,
        failed: [X, "bg-red-600 text-white"] as const,
        running: [LoaderCircle, "bg-amber-500 text-white"] as const,
        none: [Minus, "bg-gray-300 text-gray-700"] as const,
    }[state ?? "none"];
    return (
        <span
            role="img"
            aria-label={label}
            className={`inline-flex size-5 shrink-0 items-center justify-center rounded-full ${tone}`}
        >
            <Icon
                size={13}
                strokeWidth={3.5}
                className={state === "running" ? "animate-spin" : undefined}
            />
        </span>
    );
}
