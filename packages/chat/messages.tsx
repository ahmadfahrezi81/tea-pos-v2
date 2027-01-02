import { addDays, formatDate, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { toast } from "@tea-pos/ui/toast";
import { ArrowDown, Copy } from "lucide-react";
import {
    Fragment,
    useEffect,
    useLayoutEffect,
    useRef,
    useState,
    type ReactNode,
    type RefObject,
} from "react";

import { withEmoji } from "./emoji/Twemoji";
import { amountsIn, sentencesIn, splitLists, type Block } from "./lists";
import { marksIn } from "./marks";

// What every message list is made of: a chat's, a thread's, the Assistant's.

/**
 * The Slack row (task 079): no bubbles. The photo, then the name and the time on one line, the
 * text under it across the row; what a message carries (photos, a screen, reactions, a thread)
 * sits under the text, full width. Text the size Slack and WhatsApp use on a phone.
 */
export const TEXT = "text-[17px] leading-6 text-gray-900 whitespace-pre-wrap break-words";

/** Rp stays on the same line as its number. */
export const keepMoney = (text: string) => text.replace(/\bRp (?=\d)/g, "Rp\u00a0");

/** Copies, and says so. */
export const copyText = (text: string, done: string) =>
    void navigator.clipboard
        ?.writeText(text)
        .then(() => toast(done, { kind: "success" }))
        .catch(() => {});

type Draw = (line: string) => ReactNode;

/** A line with its marks drawn; `draw` lights the mentions and emoji in the words between them. */
function Line({ text, draw, links }: { text: string; draw: Draw; links: boolean }) {
    const t = useT();
    return marksIn(text).map((m, i) => {
        if (m.kind === "bold")
            return (
                <strong key={i} className="font-semibold">
                    {draw(m.text)}
                </strong>
            );
        if (m.kind === "code")
            return (
                <button
                    key={i}
                    type="button"
                    aria-label={`${t("chat.copy")}: ${m.text}`}
                    onClick={() => copyText(m.text, t("chat.copied"))}
                    className="inline rounded-md bg-slate-200 px-1.5 text-left font-mono text-[0.92em] break-all active:opacity-60"
                >
                    {m.text}
                </button>
            );
        if (m.kind === "link" && links)
            return (
                <a
                    key={i}
                    href={m.text}
                    target="_blank"
                    rel="noopener noreferrer"
                    className="break-all text-brand underline underline-offset-2"
                >
                    {m.text}
                </a>
            );
        return <Fragment key={i}>{draw(m.text)}</Fragment>;
    });
}

/** A message the Assistant wrote for them to use: copied as it is, marks and all, as WhatsApp reads them. */
function Draft({ text, children }: { text: string; children: ReactNode }) {
    const t = useT();
    return (
        <div className="rounded-xl border border-slate-200 bg-white px-3.5 pt-3 pb-1.5">
            <p>{children}</p>
            <button
                type="button"
                onClick={() => copyText(text, t("chat.copied"))}
                className="-mr-2 ml-auto flex min-h-11 items-center gap-1.5 px-2 text-[15px] font-semibold text-brand active:opacity-60"
            >
                <Copy size={17} strokeWidth={2.5} />
                {t("chat.copy")}
            </button>
        </div>
    );
}

const RISE = "animate-rise-in [animation-duration:450ms]";

/** A new answer's pieces come in one after another; from the 10th on together, so a long one keeps nobody waiting. */
export const riseAfter = (piece: number) => ({
    className: RISE,
    style: { animationDelay: `${Math.min(piece, 9) * 120}ms` },
});

/** The Assistant's words in blocks, and where each one starts among the pieces that come in. */
function answerBlocks(text: string) {
    let from = 0;
    return splitLists(text)
        .flatMap((b): Block[] =>
            // Paragraphs apart: a smaller gap than an empty line.
            b.kind === "text"
                ? b.text.split("\n\n").map((s, i) => ({ ...b, text: s, gap: b.gap || i > 0 }))
                : [b],
        )
        .map((b) => {
            const at = from;
            from +=
                b.kind === "list"
                    ? b.items.length
                    : b.kind === "text"
                      ? sentencesIn(b.text).length
                      : 1;
            return { ...b, from: at, to: from };
        });
}

/** How many pieces an answer's words come in as: what follows them starts after. */
export const piecesIn = (text: string) => answerBlocks(text).at(-1)?.to ?? 0;

/**
 * What someone wrote, its lists, quotes and marks drawn. `draw` lights a line's mentions and emoji.
 * `answer`: the Assistant's own words, where a quote is a draft to copy, amounts line up and no link
 * opens (what it read may have put it there).
 */
export function MessageText({
    text,
    draw = withEmoji,
    className = TEXT,
    answer = false,
    rising = false,
    children,
}: {
    text: string;
    draw?: Draw;
    className?: string;
    answer?: boolean;
    /** An answer that just arrived: its sentences and lines come in, one after another. */
    rising?: boolean;
    /** After the last word: "(edited)". */
    children?: ReactNode;
}) {
    const blocks = answer
        ? answerBlocks(text)
        : splitLists(text).map((b) => ({ ...b, from: 0, to: 0 }));
    const line = (s: string) => <Line text={s} draw={draw} links={!answer} />;
    if (!answer && blocks.every((b) => b.kind === "text"))
        return (
            <p className={className}>
                {line(text)}
                {children}
            </p>
        );
    return (
        <div className={className}>
            {blocks.map((b, i) => {
                const tail = i === blocks.length - 1 && children;
                const space = b.gap ? "mt-2.5" : i > 0 && b.kind !== "text" ? "mt-1" : "";
                const rise = (j = 0) => (rising ? riseAfter(b.from + j) : undefined);
                if (b.kind === "text")
                    return (
                        <p
                            key={i}
                            className={`${space} ${rise()?.className ?? ""}`}
                            style={rise()?.style}
                        >
                            {rising
                                ? sentencesIn(b.text).map((s, j) => (
                                      <span
                                          key={j}
                                          className={j ? "animate-fade-in" : ""}
                                          style={rise(j)?.style}
                                      >
                                          {line(s)}
                                      </span>
                                  ))
                                : line(b.text)}
                            {tail}
                        </p>
                    );
                if (b.kind === "quote")
                    return (
                        <div
                            key={i}
                            className={`${space} ${rise()?.className ?? ""}`}
                            style={rise()?.style}
                        >
                            {answer ? (
                                <Draft text={b.text}>{line(b.text)}</Draft>
                            ) : (
                                <p className="border-l-4 border-slate-300 pl-3">{line(b.text)}</p>
                            )}
                            {tail}
                        </div>
                    );
                const amounts = answer && amountsIn(b.items);
                if (amounts)
                    return (
                        <ul key={i} className={space}>
                            {amounts.map((r, j) => (
                                <li
                                    key={j}
                                    className={`border-b border-slate-200 py-1.5 last:border-0 ${rise(j)?.className ?? ""}`}
                                    style={{
                                        paddingLeft: `${r.depth * 0.875}rem`,
                                        ...rise(j)?.style,
                                    }}
                                >
                                    <span className="flex items-baseline justify-between gap-3">
                                        <span className="min-w-0">{draw(r.name)}</span>
                                        <span className="shrink-0 font-medium tabular-nums">
                                            {r.amount}
                                        </span>
                                    </span>
                                    {r.note && (
                                        <span className="block text-[15px] leading-5 text-gray-700">
                                            {draw(r.note)}
                                        </span>
                                    )}
                                </li>
                            ))}
                            {tail}
                        </ul>
                    );
                // Each level as wide as its longest marker, so the words line up at 9 and at 10,
                // and a list inside starts under its parent's words.
                const wide = [0, 0, 0];
                for (const x of b.items)
                    wide[x.depth] = Math.max(wide[x.depth]!, x.marker.length + 0.1, 1.75);
                return (
                    <ul key={i} className={`space-y-1 pl-2.5 ${space} ${i === 0 ? "mt-1" : ""}`}>
                        {b.items.map((x, j) => (
                            <li
                                key={j}
                                className={`flex ${x.gap ? "pt-1" : ""} ${rise(j)?.className ?? ""}`}
                                style={{
                                    paddingLeft: `${wide.slice(0, x.depth).reduce((a, n) => a + n, 0)}ch`,
                                    ...rise(j)?.style,
                                }}
                            >
                                <span
                                    className="shrink-0 tabular-nums"
                                    style={{ width: `${wide[x.depth]}ch` }}
                                >
                                    {x.marker}
                                </span>
                                <span className="min-w-0 flex-1">
                                    {line(x.text)}
                                    {j === b.items.length - 1 && tail}
                                </span>
                            </li>
                        ))}
                    </ul>
                );
            })}
        </div>
    );
}

/** One row: the photo (or room for it), the name line unless joined, then the message's parts. */
export function Row({
    id,
    at,
    grouped,
    face,
    name,
    time,
    tint,
    rising,
    hold,
    onTap,
    big,
    children,
}: {
    id: string;
    at?: string;
    grouped: boolean;
    face: ReactNode;
    name: ReactNode;
    time: ReactNode;
    /** The row's colour: held, its menu open, or mentioning me. */
    tint?: string;
    rising?: boolean;
    hold?: object;
    /** A tap on the row, not on something in it (a photo, a card, a reaction): its thread. */
    onTap?: () => void;
    /** A thread's first message, as Slack's: the photo, name and date on top, then its parts across. */
    big?: boolean;
    children: ReactNode;
}) {
    return (
        <div
            data-message-id={id}
            data-at={at}
            {...hold}
            onClick={(e) => {
                // With the keyboard up, a tap only puts it away (the screen's own handler); a tap in
                // a portal (a photo's full preview, a sheet) is not on the row.
                if (!onTap || typingAtTap || !e.currentTarget.contains(e.target as Node)) return;
                const inner = (e.target as Element).closest("button, a, img, input");
                if (inner && e.currentTarget.contains(inner)) return;
                onTap();
            }}
            className={`-mx-4 flex gap-2.5 px-4 select-none transition-colors duration-200 [-webkit-touch-callout:none] ${grouped ? "py-1" : "py-2"} ${tint ?? ""} ${rising ? "animate-rise-in" : ""}`}
        >
            {big ? (
                <div className="min-w-0 flex-1">
                    <div className="flex items-center gap-3">
                        {face}
                        <div className="min-w-0">
                            <p className="flex min-w-0 items-center gap-1.5 truncate text-[17px] font-bold leading-6 text-gray-900">
                                {name}
                            </p>
                            <p className="text-[13px] text-gray-600">{time}</p>
                        </div>
                    </div>
                    <div className="mt-2.5">{children}</div>
                </div>
            ) : (
                <>
                    <span className="w-9 shrink-0">{!grouped && face}</span>
                    <div className="min-w-0 flex-1">
                        {!grouped && (
                            <p className="flex min-w-0 items-baseline gap-1.5">
                                <span className="flex min-w-0 items-center gap-1.5 truncate text-[16px] font-bold leading-6 text-gray-900">
                                    {name}
                                </span>
                                <span className="shrink-0 text-[12px] text-gray-600">{time}</span>
                            </p>
                        )}
                        {children}
                    </div>
                </>
            )}
        </div>
    );
}

/** The messages of a chat: what a tap or a drag on them does to the keyboard. */
export function MessageList({ children }: { children: ReactNode }) {
    return (
        // As WhatsApp: a tap on the messages puts the keyboard away.
        <div
            className="pb-2"
            onPointerDownCapture={(e) => {
                if (!e.currentTarget.contains(e.target as Node)) return;
                typingAtTap = document.activeElement instanceof HTMLTextAreaElement;
            }}
            // A finger dragging the messages down (reading back) puts the keyboard away too.
            onTouchStart={(e) => {
                dragFrom = e.touches[0]?.clientY ?? 0;
            }}
            onTouchMove={(e) => {
                const a = document.activeElement;
                // Not a drag in the box or a sheet (React passes their touches up from portals).
                if (!e.currentTarget.contains(e.target as Node)) return;
                if (
                    a instanceof HTMLTextAreaElement &&
                    (e.touches[0]?.clientY ?? 0) - dragFrom > 12
                )
                    a.blur();
            }}
            onClick={(e) => {
                // React passes clicks up from portals (the box, sheets): only the messages' own count.
                if (!e.currentTarget.contains(e.target as Node)) return;
                const a = document.activeElement;
                if (a instanceof HTMLTextAreaElement) a.blur();
            }}
        >
            {children}
        </div>
    );
}

export function dayLabel(
    at: string,
    t: ReturnType<typeof useT>,
    locale: ReturnType<typeof useLocale>,
) {
    const day = localDate(at);
    const today = localDate();
    if (day === today) return t("chat.today");
    if (day === addDays(today, -1)) return t("chat.yesterday");
    return formatDate(at, locale);
}

export function DayLine({ at }: { at: string }) {
    const t = useT();
    const locale = useLocale();
    return (
        <div data-day className="flex justify-center py-2">
            <span className="rounded-full border border-slate-200 bg-white px-3 py-1 text-xs font-medium text-gray-600">
                {dayLabel(at, t, locale)}
            </span>
        </div>
    );
}

/** Whether the box had the keyboard when this tap began: iOS takes the focus away before the click. */
let typingAtTap = false;
/** Where the finger on the messages started. */
let dragFrom = 0;

/**
 * As WhatsApp: while scrolling, the day of the messages at the top floats over them, and fades
 * a moment after the scrolling stops; hidden where that day's own line is already in sight. Only
 * for the person's own scroll: the app's (opening, sending, the keyboard) would leave it over names.
 */
export function FloatingDay() {
    const t = useT();
    const locale = useLocale();
    const [at, setAt] = useState("");
    const [shown, setShown] = useState(false);
    useEffect(() => {
        const s = document.getElementById("shell-scroll");
        if (!s) return;
        let timer = 0;
        let byHand = false;
        const hand = () => {
            byHand = true;
            // A tap that scrolls nothing: the app's next scroll is not the person's.
            clearTimeout(timer);
            timer = window.setTimeout(() => {
                setShown(false);
                byHand = false;
            }, 1000);
        };
        const onScroll = () => {
            if (!byHand) return;
            const top = s.getBoundingClientRect().top;
            const lineAtTop = [...s.querySelectorAll("[data-day]")].some((d) => {
                const r = d.getBoundingClientRect();
                return r.bottom > top && r.top < top + 48;
            });
            const first = [...s.querySelectorAll<HTMLElement>("[data-at]")].find(
                (r) => r.getBoundingClientRect().bottom > top + 8,
            );
            setAt(first?.dataset.at ?? "");
            setShown(!!first && !lineAtTop);
            clearTimeout(timer);
            timer = window.setTimeout(() => {
                setShown(false);
                byHand = false;
            }, 1000);
        };
        s.addEventListener("touchstart", hand, { passive: true });
        s.addEventListener("wheel", hand, { passive: true });
        s.addEventListener("scroll", onScroll, { passive: true });
        return () => {
            s.removeEventListener("touchstart", hand);
            s.removeEventListener("wheel", hand);
            s.removeEventListener("scroll", onScroll);
            clearTimeout(timer);
        };
    }, []);
    return (
        <div className="pointer-events-none sticky top-0 z-10 h-0">
            <div
                className={`flex justify-center pt-1 transition-opacity duration-300 ${shown && at ? "opacity-100" : "opacity-0"}`}
            >
                <span className="rounded-full border border-slate-200 bg-white px-3 py-1 text-xs font-medium text-gray-600 shadow-sm">
                    {at && dayLabel(at, t, locale)}
                </span>
            </div>
        </div>
    );
}

/** Scrolled up: the arrow back to the newest, with how many came meanwhile. */
export function DownArrow({ fresh, go }: { fresh: number; go: () => void }) {
    const t = useT();
    return (
        <button
            data-down
            onClick={go}
            aria-label={t("chat.latest")}
            className="absolute right-3 bottom-full mb-3 flex size-11 animate-pop-in items-center justify-center rounded-full bg-white text-gray-800 shadow-md active:opacity-70"
        >
            <ArrowDown size={22} />
            {fresh > 0 && (
                <span className="absolute -top-1.5 -right-1 min-w-5 rounded-full bg-brand px-1.5 text-center text-[11px] font-bold leading-5 text-white">
                    {fresh > 99 ? "99+" : fresh}
                </span>
            )}
        </button>
    );
}

/** Newer phones grow the box by themselves (`field-sizing`); measuring it on every letter is for the others. */
const GROWS = typeof CSS !== "undefined" && CSS.supports("field-sizing", "content");

/** The box grows with its text, up to about five lines: as typed, a kept draft, a link taken out or put back. */
export function useGrowingBox(text: string) {
    const box = useRef<HTMLTextAreaElement>(null);
    useLayoutEffect(() => {
        const el = box.current;
        if (!el) return;
        if (!GROWS) el.style.height = "";
        if (!GROWS && el.value) el.style.height = `${Math.min(el.scrollHeight, 128)}px`;
        // Words that come by themselves (dictation): the newest in sight.
        if (el.readOnly) el.scrollTop = el.scrollHeight;
    }, [text]);
    return box;
}

/** Send. As Slack: the keyboard stays up after it, in the tap itself, so iOS allows it. */
export function SendButton({
    box,
    disabled,
    onSend,
    className,
}: {
    box: RefObject<HTMLTextAreaElement | null>;
    disabled: boolean;
    onSend: () => void;
    /** Its colour too: the chat's, or the Assistant's. */
    className: string;
}) {
    const t = useT();
    const typing = useRef(false);
    return (
        <button
            onPointerDown={(e) => {
                e.preventDefault();
                typing.current = document.activeElement === box.current;
            }}
            onClick={() => {
                onSend();
                if (typing.current) box.current?.focus();
                typing.current = false;
            }}
            disabled={disabled}
            aria-label={t("chat.send")}
            className={`${className} flex size-9 shrink-0 items-center justify-center rounded-full text-white transition-opacity active:opacity-70 disabled:opacity-35`}
        >
            {/* A filled paper plane with its fold cut out, as WhatsApp's: lucide's has no filled one. */}
            <svg
                viewBox="0 0 24 24"
                fill="currentColor"
                stroke="currentColor"
                strokeWidth={1.25}
                strokeLinejoin="round"
                className="size-[22px] translate-x-px"
                aria-hidden
            >
                <path d="M2 4 22.5 12 2 20 4 14.6 18.5 12 4 9.4Z" />
            </svg>
        </button>
    );
}

/** A chat's face, name and one line under it, in the header. */
export function ChatTitle({
    face,
    name,
    badge,
    line,
}: {
    face: ReactNode;
    name: string;
    badge?: ReactNode;
    line: string;
}) {
    return (
        <span className="flex min-w-0 items-center gap-2.5">
            {face}
            <span className="min-w-0 flex-1">
                <span className="flex items-center gap-1.5 text-lg font-bold leading-tight">
                    <span className="truncate">{name}</span>
                    {badge}
                </span>
                <span className="block truncate text-sm font-normal tracking-normal text-gray-900">
                    {line}
                </span>
            </span>
        </span>
    );
}
