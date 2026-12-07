import type { Failure } from "@tea-pos/api-client/failures";
import { lazySheet } from "@tea-pos/ui/lazySheet";
import { useSyncExternalStore } from "react";

export interface Problem {
    title: string;
    /** Our words for it. */
    text: string;
    failure?: Failure;
}

let open: Problem | null = null;
const listeners = new Set<() => void>();
const set = (p: Problem | null) => {
    open = p;
    listeners.forEach((fn) => fn());
};

/** Shows a failed request in full, to read or to send: opened by a toast's Details, or by a bug. */
export function openErrorSheet(problem: Problem) {
    set(problem);
}

const ErrorSheetView = lazySheet(() => import("./ErrorSheetView").then((m) => m.ErrorSheetView));

/** Mounted once, by the shell. */
export function ErrorSheetHost() {
    const p = useSyncExternalStore(
        (fn) => {
            listeners.add(fn);
            return () => listeners.delete(fn);
        },
        () => open,
    );
    return <ErrorSheetView open={!!p} p={p} onClose={() => set(null)} />;
}
