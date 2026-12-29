import type { QueryClient } from "@tanstack/react-query";

/** Hands off the screen this long before it restarts: never under a finger. */
const STILL_MS = 1_200;
/** Back from the camera or another app: the photo or the text they came back with arrives first. */
const BACK_MS = 3_000;

const TEXT =
    "textarea, select, input:not([type=button], [type=checkbox], [type=radio], [type=file])";

let stillAt = 0;
/** The inner screen something was changed on: a form's ticks and steps live only there. */
let touched = "";
/** Fields with something typed; a chat's text is kept on the phone (chat/draft.ts), so not that one. */
const typed = new Set<HTMLInputElement>();

const quietFor = (ms: number) => {
    stillAt = Math.max(stillAt, performance.now() + ms);
};

/** Follows the hands, for `busy`. */
export function watchHands(): () => void {
    const onHand = () => quietFor(STILL_MS);
    const onClick = (e: Event) => {
        if ((e.target as Element | null)?.closest?.("#shell-scroll")) touched = location.pathname;
    };
    const onInput = (e: Event) => {
        touched = location.pathname;
        const field = e.target as HTMLInputElement;
        if (field.matches?.(TEXT) && !field.matches("[data-chat-box]")) typed.add(field);
    };
    const onVisible = () => document.visibilityState === "visible" && quietFor(BACK_MS);
    const hands = ["pointerdown", "pointerup", "keydown", "touchmove", "wheel"] as const;
    for (const name of hands)
        document.addEventListener(name, onHand, { passive: true, capture: true });
    document.addEventListener("click", onClick, true);
    document.addEventListener("input", onInput, true);
    document.addEventListener("visibilitychange", onVisible);
    return () => {
        for (const name of hands) document.removeEventListener(name, onHand, true);
        document.removeEventListener("click", onClick, true);
        document.removeEventListener("input", onInput, true);
        document.removeEventListener("visibilitychange", onVisible);
    };
}

/**
 * Whether a restart now would take something from the person: text being typed, an open sheet, a save
 * on its way, a form that was touched, or what a screen marks with `data-hold-update` (the cart,
 * photos not sent yet). Reading a screen or a chat is not: it comes back where it was.
 */
export function busy(queryClient: QueryClient): boolean {
    if (document.visibilityState !== "visible" || performance.now() < stillAt) return true;
    if (queryClient.isMutating() > 0) return true;
    if (document.querySelector("[role=dialog], [data-hold-update]")) return true;
    if (document.activeElement?.matches(TEXT)) return true;
    for (const field of typed) {
        if (!field.isConnected) typed.delete(field);
        else if (field.value) return true;
    }
    const inner = !!document.querySelector("header[data-inner]");
    const chat = /\/chats\/[^/]+(\/thread\/[^/]+)?$/.test(location.pathname);
    return inner && !chat && touched === location.pathname;
}
