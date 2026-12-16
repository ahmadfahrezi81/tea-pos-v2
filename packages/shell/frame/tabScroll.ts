/** Where each screen was left by the tab bar: a tab opened from it finds its place again, as native tab bars do. */
const left = new Map<string, number>();

export function leaveTab(path: string, scroller: HTMLElement | null) {
    if (scroller) left.set(path, scroller.scrollTop);
}

/**
 * Its list may fill in a moment after the screen renders, so the place is set again each frame
 * until it fits, the finger takes over, or a second and a half passes.
 */
export function returnToTab(path: string, scroller: HTMLElement | null) {
    const top = left.get(path);
    if (!scroller || !top) return;
    const until = performance.now() + 1500;
    let touched = false;
    const touch = () => {
        touched = true;
    };
    scroller.addEventListener("touchstart", touch, { passive: true, once: true });
    const place = () => {
        if (touched) return;
        scroller.scrollTop = top;
        if (scroller.scrollTop < top - 1 && performance.now() < until) requestAnimationFrame(place);
        else scroller.removeEventListener("touchstart", touch);
    };
    place();
}
