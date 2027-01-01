import type { QueryClient } from "@tanstack/react-query";
import { useEffect, useLayoutEffect, useRef, useState } from "react";

import { loadEarlier, threadKey, type Thread } from "./queries";

const scroller = () => document.getElementById("shell-scroll");
/** Further from the newest than this, the down arrow shows. */
const AWAY_PX = 300;
/** This near the newest counts as being there. */
const NEAR_PX = 40;
/** Older history starts loading this far before the top is reached. */
const EARLIER_MARGIN = "600px";
/** Room kept above a message jumped to: the sticky day and the New messages line. */
const ABOVE = 72;
/** Room kept above a question whose long answer is read from its start. */
const ABOVE_QUESTION = 8;

/**
 * Where the reader is in a channel (task 068c): it opens at the first unread (else the newest),
 * follows new messages only while at the bottom, counts the ones that came while scrolled up
 * (the down arrow), and loads older history near the top without moving what is on screen.
 */
export function useChannelScroll({
    ids,
    firstNew,
    jumpTo,
    sent,
    place,
    answered,
}: {
    /** Every message shown, oldest first, held and waiting. */
    ids: string[];
    /** The first unread message's id, where the channel opens. */
    firstNew?: string;
    /** A message to open at instead (Activity, a link). */
    jumpTo?: string;
    /** Messages this phone has sent while here: each one goes to the bottom. */
    sent: number;
    /** Where the reader was before opening a thread: back from it, the chat opens there. */
    place?: Place;
    /** The last question, once it has its answer: one too long for the screen is read from its start. */
    answered?: string;
}) {
    const end = useRef<HTMLDivElement>(null);
    const opened = useRef(false);
    // The New messages line the reader was put at; one that appears later (the saved copy
    // showed first, the unread arrived after) is gone to once, instead of the bottom.
    const placed = useRef<string | undefined>(undefined);
    const lastNewest = useRef<string | undefined>(undefined);
    const newest = ids.at(-1);
    const count = ids.length;
    const lastSent = useRef(sent);
    const lastAnswered = useRef(answered);
    const [away, setAway] = useState(false);
    const [fresh, setFresh] = useState(0);
    const awayRef = useRef(false);
    /** The reader is at the newest: what grows or comes in keeps them there. */
    const following = useRef(true);
    /** On its way to a question's top: the down arrow waits for where it ends. */
    const moving = useRef(false);

    useLayoutEffect(() => {
        const s = scroller();
        if (!s || !end.current || count === 0) return;
        // Only what came after the newest one held is new; older history loading is not.
        const was = lastNewest.current;
        lastNewest.current = newest;
        const added = was && newest !== was ? count - 1 - ids.lastIndexOf(was) : 0;
        // A question that could not be sent brings the one before back: not a new answer.
        const question = answered !== lastAnswered.current ? answered : undefined;
        if (answered) lastAnswered.current = answered;
        if (!opened.current) {
            opened.current = true;
            placed.current = firstNew;
            const back = place && !jumpTo ? messageEl(place.id) : null;
            if (back) {
                s.scrollTop +=
                    back.getBoundingClientRect().top - s.getBoundingClientRect().top - place!.top;
                following.current = below(s) < NEAR_PX;
                repaint(s);
                return;
            }
            const at = jumpTo ?? firstNew;
            const el = at ? messageEl(at) : null;
            if (el) {
                s.scrollTop +=
                    el.getBoundingClientRect().top - s.getBoundingClientRect().top - ABOVE;
                if (jumpTo) flash(el);
            } else toEnd(s);
            following.current = below(s) < NEAR_PX;
            repaint(s);
            return;
        }
        if (firstNew && !placed.current && !jumpTo && !awayRef.current) {
            const el = messageEl(firstNew);
            placed.current = firstNew;
            if (el) {
                s.scrollTop +=
                    el.getBoundingClientRect().top - s.getBoundingClientRect().top - ABOVE;
                following.current = below(s) < NEAR_PX;
                return;
            }
        }
        if (sent > lastSent.current) {
            lastSent.current = sent;
            toEnd(s, true);
            return;
        }
        if (question && !awayRef.current) {
            const el = messageEl(question);
            const from = (x: Element) =>
                x.getBoundingClientRect().top - s.getBoundingClientRect().top - ABOVE_QUESTION;
            // The answer is the row after its question: whole on the screen, its end is the place to be.
            if (el && below(s) > from(el.nextElementSibling ?? el)) {
                // What grows from here on (a photo, the thumbs) no longer pulls to the end.
                following.current = false;
                moving.current = true;
                s.scrollTo({ top: s.scrollTop + from(el), behavior: "smooth" });
                setTimeout(() => {
                    moving.current = false;
                    s.dispatchEvent(new Event("scroll"));
                }, 500);
            } else toEnd(s);
            return;
        }
        if (added <= 0 || added >= count) return;
        if (!awayRef.current) toEnd(s);
        else setFresh((n) => n + added);
        // eslint-disable-next-line react-hooks/exhaustive-deps -- ids change with newest
    }, [newest, count, firstNew, jumpTo, sent, answered]);

    useEffect(() => {
        const s = scroller();
        if (!s) return;
        let height = s.clientHeight;
        let content = s.scrollHeight;
        const onScroll = () => {
            // Mid-resize (the keyboard sliding) says nothing about where the reader is.
            if (s.clientHeight !== height || moving.current) return;
            // An answer growing in just before this event is not the reader leaving the bottom.
            if (following.current && content - s.scrollTop - s.clientHeight < NEAR_PX) return;
            const gap = below(s);
            following.current = gap < NEAR_PX;
            const far = gap > AWAY_PX;
            if (far !== awayRef.current) {
                awayRef.current = far;
                setAway(far);
            }
            if (following.current) setFresh(0);
        };
        // Where the reader is now: a channel opened at its first unread is not at the bottom.
        onScroll();
        // The page shrinking for the keyboard or a growing box, or a message growing (a reaction),
        // keeps the newest message in view, as chat apps do.
        let observed = false;
        const resized = new ResizeObserver(() => {
            // The first call only reports the size it started at: nothing moved.
            if (!observed) {
                observed = true;
                height = s.clientHeight;
                content = s.scrollHeight;
                return;
            }
            const own = s.clientHeight !== height;
            height = s.clientHeight;
            content = s.scrollHeight;
            // Content growing before the chat is placed is its first load, not a reaction.
            if (following.current && (own || opened.current)) s.scrollTop = s.scrollHeight;
        });
        s.addEventListener("scroll", onScroll, { passive: true });
        resized.observe(s);
        for (const c of s.children) resized.observe(c);
        return () => {
            s.removeEventListener("scroll", onScroll);
            resized.disconnect();
        };
    }, []);

    const toBottom = () => {
        setFresh(0);
        const s = scroller();
        if (s) toEnd(s, true);
    };
    return { end, away, fresh, toBottom };
}

/** Older history as the top comes near; what is on screen stays exactly where it was. */
export function useEarlier(
    load: () => Promise<void>,
    firstId: string | undefined,
    hasMore: boolean,
) {
    const top = useRef<HTMLDivElement>(null);
    const before = useRef<{ height: number; top: number } | null>(null);
    const [busy, setBusy] = useState(false);
    const latest = useRef(load);
    useEffect(() => {
        latest.current = load;
    });

    useLayoutEffect(() => {
        const s = scroller();
        const b = before.current;
        if (!s || !b) return;
        before.current = null;
        s.scrollTop = b.top + (s.scrollHeight - b.height);
    }, [firstId]);

    useEffect(() => {
        const el = top.current;
        const s = scroller();
        if (!el || !s || !hasMore || busy || typeof IntersectionObserver === "undefined") return;
        const io = new IntersectionObserver(
            (entries) => {
                if (!entries.some((e) => e.isIntersecting)) return;
                io.disconnect();
                before.current = { height: s.scrollHeight, top: s.scrollTop };
                setBusy(true);
                void latest
                    .current()
                    .catch(() => (before.current = null))
                    .finally(() => setBusy(false));
            },
            { root: s, rootMargin: `${EARLIER_MARGIN} 0px 0px 0px` },
        );
        io.observe(el);
        return () => io.disconnect();
    }, [hasMore, busy]);

    return { top, busy };
}

/**
 * To the very end of the content, padding included (task 068d: the arrow stopped short): the
 * scroll area itself, not the last message into view; once a smooth scroll settles, anything
 * that grew meanwhile (a photo loading) is made up at once.
 */
function toEnd(s: HTMLElement, smooth = false) {
    if (!smooth) {
        s.scrollTop = s.scrollHeight;
        return;
    }
    s.scrollTo({ top: s.scrollHeight, behavior: "smooth" });
    setTimeout(() => {
        if (below(s) > 1) s.scrollTop = s.scrollHeight;
    }, 450);
}

/** How much is under what the reader sees. */
const below = (s: HTMLElement) => s.scrollHeight - s.scrollTop - s.clientHeight;

const messageEl = (id: string) =>
    document.querySelector<HTMLElement>(`[data-message-id="${CSS.escape(id)}"]`);

function flash(el: HTMLElement) {
    el.classList.remove("animate-flash");
    void el.offsetWidth;
    el.classList.add("animate-flash");
}

/**
 * Scrolls to a message and lights it up: a reply's quote, an Activity row. Older history loads
 * first when it is not held yet (a few pages at most).
 */
export async function goToMessage(
    queryClient: QueryClient,
    tenant: string,
    channel: string,
    id: string,
) {
    for (let i = 0; i < 6; i++) {
        const el = messageEl(id);
        if (el) {
            el.scrollIntoView({ block: "center", behavior: "smooth" });
            flash(el);
            return;
        }
        const held = queryClient.getQueryData<Thread>(threadKey(tenant, channel));
        if (!held?.next) return;
        await loadEarlier(queryClient, tenant, channel);
        await new Promise((r) => requestAnimationFrame(r));
    }
}

/** A spot in a chat: a message on screen and how far from the top it sat. */
export interface Place {
    id: string;
    top: number;
}

/**
 * Remembers where the reader is in a chat as a thread opens (task 083), so back from it the
 * chat opens there, as Slack's, not at its newest. Kept in the chat's own history entry: back
 * brings it, and a chat opened anew (a new entry) starts at its newest as before.
 */
export function rememberPlace(channel: string) {
    const s = scroller();
    if (!s) return;
    const top = s.getBoundingClientRect().top;
    const first = [...s.querySelectorAll<HTMLElement>("[data-message-id]")].find(
        (el) => el.getBoundingClientRect().bottom > top + 8,
    );
    if (!first?.dataset.messageId) return;
    const chatPlace = {
        channel,
        id: first.dataset.messageId,
        top: first.getBoundingClientRect().top - top,
    };
    window.history.replaceState({ ...window.history.state, chatPlace }, "");
}

/** The place this history entry keeps for a chat, if it is one of its threads' way back. */
export function takePlace(channel: string): Place | undefined {
    const p = (window.history.state as { chatPlace?: Place & { channel: string } } | null)
        ?.chatPlace;
    return p?.channel === channel ? { id: p.id, top: p.top } : undefined;
}

let asked: { channel: string; id: string } | undefined;

/**
 * A search result tapped: back to the chat under it, which opens at this message. With nothing
 * under the search (the app opened on it), `open` shows the chat instead.
 */
export function backToMessage(channel: string, id: string, open: () => void) {
    const below = (window.history.state as { __TSR_index?: number } | null)?.__TSR_index;
    if (!below) return open();
    asked = { channel, id };
    window.history.back();
}

/** The message a search asked this chat to open at, once. */
export function takeAsked(channel: string): string | undefined {
    const a = asked;
    asked = undefined;
    return a?.channel === channel ? a.id : undefined;
}

/**
 * Safari on an iPhone may not paint a scroll area after a jump far in it (a blank page until the
 * finger moves it, task 083): a one-pixel move on the next frame makes it.
 */
function repaint(s: HTMLElement) {
    requestAnimationFrame(() => {
        s.scrollTop += 1;
        s.scrollTop -= 1;
    });
}

/** A chat's or a thread's address: those screens scroll themselves to where they open. */
const PLACES_ITSELF = /\/chats\/[^/]+(\/thread\/[^/]+)?$/;

/** On a chat's screen: what comes after it opens at its own top. */
export function useLeaveAtTop() {
    // A chat leaves the page scrolled to its newest; the screen back keeps that unless reset
    // (the iPhone painted it black until a scroll). Not for a chat or a thread next: those place
    // themselves, and may already have (the new screen can mount before this one goes).
    useLayoutEffect(
        () => () => {
            const s = document.getElementById("shell-scroll");
            if (s && !PLACES_ITSELF.test(window.location.pathname)) {
                s.scrollTop = 0;
                repaint(s);
            }
        },
        [],
    );
}
