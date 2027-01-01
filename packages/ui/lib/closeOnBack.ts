import { useEffect, useEffectEvent } from "react";

// Chrome's close signal (Android's Back), not yet in TypeScript's DOM types.
declare const CloseWatcher:
    (new () => { onclose: (() => void) | null; destroy(): void }) | undefined;

/** Android's Back closes what is open on top, not the screen under it (task 120). */
export function useCloseOnBack(open: boolean, onClose: () => void) {
    const close = useEffectEvent(onClose);
    useEffect(() => {
        if (!open || typeof CloseWatcher === "undefined") return;
        const watcher = new CloseWatcher();
        watcher.onclose = () => close();
        return () => watcher.destroy();
    }, [open]);
}
