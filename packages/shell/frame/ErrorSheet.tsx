import type { Failure } from "@tea-pos/api-client/failures";
import { lazy, Suspense, useSyncExternalStore } from "react";

export interface Problem {
    title: string;
    /** Our words for it. */
    text: string;
    failure?: Failure;
}

let open: Problem | null = null;
const listeners = new Set<() => void>();
// Once opened, the sheet stays mounted, so it can slide away.
let opened = false;
const set = (p: Problem | null) => {
    open = p;
    opened ||= !!p;
    listeners.forEach((fn) => fn());
};

/** Shows a failed request in full, to read or to send: opened by a toast's Details, or by a bug. */
export function openErrorSheet(problem: Problem) {
    set(problem);
}

const ErrorSheetView = lazy(() =>
    import("./ErrorSheetView").then((m) => ({ default: m.ErrorSheetView })),
);

/** Mounted once, by the shell. */
export function ErrorSheetHost() {
    const p = useSyncExternalStore(
        (fn) => {
            listeners.add(fn);
            return () => listeners.delete(fn);
        },
        () => open,
    );
    if (!opened) return null;
    return (
        <Suspense fallback={null}>
            <ErrorSheetView p={p} onClose={() => set(null)} />
        </Suspense>
    );
}
