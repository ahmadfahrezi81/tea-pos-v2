import {
    type PointerEvent as ReactPointerEvent,
    type ReactNode,
    useEffect,
    useEffectEvent,
    useLayoutEffect,
    useRef,
} from "react";
import { createPortal } from "react-dom";

import { usePresence } from "../lib/motion";

// Chrome's close signal (Android's Back), not yet in TypeScript's DOM types.
declare const CloseWatcher:
    (new () => { onclose: (() => void) | null; destroy(): void }) | undefined;

/**
 * A panel up from the bottom over a dimmed page; a tap outside closes it. It slides in and,
 * while `open` turns false, slides out before it goes. Into the page body: a header is its own
 * layer, which would trap a fixed panel. Every bottom sheet is built on it; it alone adds the phone's
 * home bar gap (half of it: the sheets end in a button or a list), so a sheet's own padding is only its design. Pulling its handle (or anything marked
 * `data-drag`) down closes it; the wrapper follows the finger, so the slide out starts from there.
 */
export function Drawer({
    open = true,
    onClose,
    dim = "bg-black/60",
    grey = false,
    keepKeyboard = false,
    className = "",
    label,
    children,
}: {
    open?: boolean;
    onClose: () => void;
    /** The backdrop's colour. */
    dim?: string;
    /** The app's grey instead of white, for white cards inside (as a screen's). */
    grey?: boolean;
    /** Leave the keyboard up: the sheet sits on it, above the message box it fills (the emoji picker, tasks 118, 121). */
    keepKeyboard?: boolean;
    /** The panel's padding and spacing. */
    className?: string;
    label?: string;
    children: ReactNode;
}) {
    const { shown, leaving } = usePresence(open);
    const wrapper = useRef<HTMLDivElement>(null);
    const frame = useRef<HTMLDivElement>(null);
    // The message box stays in sight under the sheet.
    useLayoutEffect(() => {
        const footer = document.querySelector<HTMLElement>(".shell-footer");
        if (keepKeyboard && shown && frame.current && footer)
            frame.current.style.bottom = `${footer.offsetHeight}px`;
    }, [keepKeyboard, shown]);
    // As WhatsApp's attach sheet: the sheet replaces the keyboard, which would cover it.
    useEffect(() => {
        if (!open || keepKeyboard) return;
        const el = document.activeElement;
        if (
            el instanceof HTMLElement &&
            el.matches("input, textarea, [contenteditable]") &&
            !wrapper.current?.contains(el)
        )
            el.blur();
    }, [open, keepKeyboard]);
    // Android's Back closes the sheet on top, not the screen under it (task 120).
    const close = useEffectEvent(onClose);
    useEffect(() => {
        if (!open || typeof CloseWatcher === "undefined") return;
        const watcher = new CloseWatcher();
        watcher.onclose = () => close();
        return () => watcher.destroy();
    }, [open]);
    if (!shown) return null;

    const startDrag = (e: ReactPointerEvent) => {
        const target = e.target as Element;
        const el = wrapper.current;
        if (!el || !target.closest("[data-drag]") || target.closest("button")) return;
        const { clientY: y0, timeStamp: t0 } = e;
        let dy = 0;
        const back = () => {
            el.style.transition = "transform 200ms ease-out";
            el.style.transform = "";
        };
        const move = (m: PointerEvent) => {
            dy = Math.max(0, m.clientY - y0);
            el.style.transition = "none";
            el.style.transform = `translateY(${dy}px)`;
        };
        const end = (u: PointerEvent) => {
            window.removeEventListener("pointermove", move);
            window.removeEventListener("pointerup", end);
            window.removeEventListener("pointercancel", end);
            if (u.type === "pointerup" && (dy > 80 || (dy > 20 && dy / (u.timeStamp - t0) > 0.5))) {
                onClose();
                // Still here after the slide out: the screen kept it open.
                setTimeout(back, 250);
            } else back();
        };
        window.addEventListener("pointermove", move);
        window.addEventListener("pointerup", end);
        window.addEventListener("pointercancel", end);
    };

    return createPortal(
        <div
            ref={frame}
            className="drawer-frame fixed inset-0 z-50 flex items-end"
            onClick={onClose}
        >
            <div
                aria-hidden
                className={`absolute inset-0 ${dim} ${leaving ? "animate-fade-out" : "animate-fade-in"}`}
            />
            <div
                ref={wrapper}
                className="relative mx-auto flex max-h-full w-full max-w-(--app-max-width) flex-col"
            >
                <div
                    role="dialog"
                    aria-label={label}
                    className={`overflow-x-hidden overflow-y-auto ${grey ? "bg-slate-100" : "bg-white"} rounded-t-2xl pb-[calc(env(safe-area-inset-bottom)*0.5)] ${leaving ? "animate-sheet-out" : "animate-sheet-in"}`}
                    onClick={(e) => e.stopPropagation()}
                    onPointerDown={startDrag}
                >
                    <div className={className}>{children}</div>
                </div>
            </div>
        </div>,
        document.body,
    );
}

/** The grab handle at a drawer's top. */
export function DrawerHandle() {
    return (
        <div
            data-drag
            className="absolute top-0 left-0 right-0 flex justify-center pt-2 pb-3 touch-none"
        >
            <div className="w-8 h-1 rounded-full bg-gray-300" />
        </div>
    );
}
