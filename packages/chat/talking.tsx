import { useT } from "@tea-pos/i18n/react";
import { showFailure } from "@tea-pos/shell/failed";
import { useSlug } from "@tea-pos/shell/tenant";
import { showPermissionHelp } from "@tea-pos/ui/permissions";
import { toast } from "@tea-pos/ui/toast";
import { Mic, Square } from "lucide-react";
import { useEffect, useEffectEvent, useRef, useState } from "react";

import { TOOL } from "./box";
import { recap, startDictation, type Dictation, type Outcome } from "./dictation";

/** off; asking the phone; talking; its last words on their way; the whole recording being written down; the words being tidied. */
type State = "off" | "starting" | "talking" | "finishing" | "writing" | "tidying";

/** Fewer words than this have nothing to tidy. */
const FEW = 3;

const joined = (typed: string, said: string) =>
    typed + (said && typed && !/\s$/.test(typed) ? " " : "") + said;

export const canRecord = () => typeof MediaRecorder !== "undefined" && !!navigator.mediaDevices;

/**
 * Talking into a box (task 170): what is said goes after what is typed, as it is heard, so the box's
 * own draft keeps it whatever happens.
 */
export function useDictation({ text, setText }: { text: string; setText: (text: string) => void }) {
    const t = useT();
    const tenant = useSlug();
    const [state, setState] = useState<State>("off");
    const running = useRef<Dictation>(null);
    const endedAt = useRef(-Infinity);
    const gone = useRef<AbortController>(null);
    /** What was in the box before. */
    const [typed, setTyped] = useState("");
    const box = useRef(text);
    const over = () => {
        endedAt.current = performance.now();
        setState("off");
    };
    const tidy = async (said: string) => {
        const leaving = gone.current;
        if (!leaving || leaving.signal.aborted) return;
        setState("tidying");
        const clean = await recap(tenant, said, leaving.signal);
        if (leaving.signal.aborted) return;
        over();
        if (clean) setText(joined(typed, clean));
    };
    const end = ({ text: said, error }: Outcome) => {
        running.current = null;
        setText(joined(typed, said));
        if (said.split(/\s+/).length < FEW) over();
        else void tidy(said);
        if (error) {
            if ((error as { status?: number }).status === 429) showFailure(t, error);
            else toast(t("errors.dictation_unavailable"), { kind: "error" });
        } else if (!said) toast(t("chat.heardNothing"));
    };
    // It ends long after it started: with the box as it is by then.
    const latest = useRef(end);
    useEffect(() => {
        latest.current = end;
        box.current = text;
    });
    useEffect(() => {
        const leaving = new AbortController();
        gone.current = leaving;
        return () => {
            leaving.abort();
            running.current?.cancel();
        };
    }, []);
    const start = async () => {
        if (state !== "off") return;
        setState("starting");
        let before = text;
        try {
            const dictation = await startDictation(tenant, {
                words: (said) => setText(joined(before, said)),
                full: () => toast(t("chat.talkedAMinute")),
                writing: () => setState("writing"),
                end: (outcome) => latest.current(outcome),
            });
            if (gone.current?.signal.aborted) return dictation.cancel();
            running.current = dictation;
            // Typed or sent while the phone opened its microphone.
            before = box.current;
            setTyped(before);
            setState("talking");
        } catch (error) {
            setState("off");
            const refused = (error as Error).name === "NotAllowedError";
            showPermissionHelp("microphone", refused ? "blocked" : "failed");
        }
    };
    const stop = () => {
        setState("finishing");
        running.current?.stop();
    };
    return {
        state,
        /** The box belongs to what is being said. */
        on: state !== "off" && state !== "starting",
        /** How much of the text was typed: the rest is being said. */
        typed: typed.length,
        start,
        stop,
        /** Send comes back where Stop was: a second tap on Stop is not a Send. */
        justEnded: () => performance.now() - endedAt.current < 500,
        level: () => running.current?.level() ?? 0,
    };
}

export function MicButton({ onClick, disabled }: { onClick: () => void; disabled: boolean }) {
    const t = useT();
    return (
        <button
            onPointerDown={(e) => e.preventDefault()}
            onClick={onClick}
            disabled={disabled}
            aria-label={t("chat.dictate")}
            className={`${TOOL} ml-auto`}
        >
            <Mic size={19} />
        </button>
    );
}

/** In place of the box's buttons while talking: how loud, and Stop. */
export function Talking({ dictation }: { dictation: ReturnType<typeof useDictation> }) {
    const t = useT();
    const { state, stop, level } = dictation;
    if (state === "writing" || state === "tidying")
        return (
            <p data-hold-update className="h-9 px-1 text-[15px] leading-9 text-gray-700">
                {t(state === "writing" ? "chat.writingDown" : "chat.tidyingUp")}
            </p>
        );
    return (
        <div data-hold-update className="flex min-w-0 flex-1 items-center gap-3 pl-1">
            <Bars level={level} moving={state === "talking"} />
            <button
                onPointerDown={(e) => e.preventDefault()}
                onClick={stop}
                disabled={state !== "talking"}
                className="flex h-9 shrink-0 items-center gap-1.5 rounded-full bg-slate-100 px-4 text-[15px] font-semibold text-gray-900 active:opacity-60 disabled:opacity-40"
            >
                <Square size={13} fill="currentColor" />
                {t("chat.stopTalking")}
            </button>
        </div>
    );
}

/** One round of the row: wider than any phone shows. */
const BARS = 64;
const BAR_MS = 100;
const BAR_STEP = 6;
const ROUND = BARS * BAR_STEP;
const QUIET = "scaleY(0.12)";

/**
 * How loud it was, gliding left, newest on the right. The phone's GPU moves the row by itself, so it
 * never waits for the words. The bars stand still in the row, twice over, so a round ends where it
 * began; a bar gets its new height just outside the right edge.
 */
function Bars({ level, moving }: { level: () => number; moving: boolean }) {
    const row = useRef<HTMLDivElement>(null);
    const read = useEffectEvent(level);
    useEffect(() => {
        const el = row.current;
        if (!el || !moving) return;
        const glide = el.animate(
            [{ transform: "translateX(0)" }, { transform: `translateX(${-ROUND}px)` }],
            { duration: BARS * BAR_MS, iterations: Infinity },
        );
        let drawn = 0;
        const timer = setInterval(() => {
            const next = Math.floor(Number(glide.currentTime ?? 0) / BAR_MS) + 1;
            if (drawn >= next) return;
            const height = `scaleY(${Math.max(0.12, read())})`;
            // A late tick fills in what it missed.
            for (drawn = Math.max(drawn, next - BARS); drawn < next;) {
                drawn++;
                for (const at of [drawn % BARS, (drawn % BARS) + BARS])
                    (el.children[at] as HTMLElement).style.transform = height;
            }
        }, BAR_MS / 2);
        return () => {
            clearInterval(timer);
            glide.pause();
        };
    }, [moving]);
    return (
        <div aria-hidden className="relative h-7 min-w-0 flex-1 overflow-hidden">
            <div
                ref={row}
                className="absolute inset-y-0 will-change-transform"
                style={{ left: `calc(100% - ${ROUND}px)`, width: ROUND * 2 }}
            >
                {Array.from({ length: BARS * 2 }, (_, i) => (
                    <span
                        key={i}
                        className="absolute inset-y-0 w-[3px] rounded-full bg-violet-600"
                        style={{ left: i * BAR_STEP, transform: QUIET }}
                    />
                ))}
            </div>
        </div>
    );
}

/** What is being said: each new word fades in, so words that come in bursts still read calmly.
 * They breathe while they are tidied. */
export function Said({ text, tidying }: { text: string; tidying: boolean }) {
    return (
        <span className={`text-gray-600 ${tidying ? "animate-breathe" : ""}`}>
            {text.match(/\s*\S+/g)?.map((word, i) => (
                <span key={i} className="animate-fade-in [animation-duration:300ms]">
                    {word}
                </span>
            ))}
        </span>
    );
}
