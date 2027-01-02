import { useT } from "@tea-pos/i18n/react";
import { showFailure } from "@tea-pos/shell/failed";
import { useSlug } from "@tea-pos/shell/tenant";
import { showPermissionHelp } from "@tea-pos/ui/permissions";
import { toast } from "@tea-pos/ui/toast";
import { Mic, Square, X } from "lucide-react";
import { useEffect, useEffectEvent, useRef, useState } from "react";

import { TOOL } from "./box";
import { startDictation, type Dictation, type Outcome } from "./dictation";

/** off; asking the phone; talking; its last words on their way; the whole recording being written down. */
type State = "off" | "starting" | "talking" | "finishing" | "writing";

const joined = (typed: string, said: string) =>
    typed + (said && typed && !/\s$/.test(typed) ? " " : "") + said;

export const canRecord = () => typeof MediaRecorder !== "undefined" && !!navigator.mediaDevices;

/**
 * Talking into a box (task 170): what is said goes after what is typed, as it is heard, so the box's
 * own draft keeps it whatever happens.
 */
export function useDictation({
    text,
    setText,
    onSend,
}: {
    text: string;
    setText: (text: string) => void;
    /** The box's Send, with the text as it ended. */
    onSend: (text: string) => void;
}) {
    const t = useT();
    const tenant = useSlug();
    const [state, setState] = useState<State>("off");
    const running = useRef<Dictation>(null);
    const sending = useRef(false);
    const gone = useRef(false);
    /** What was in the box before. */
    const [typed, setTyped] = useState("");
    const end = ({ text: said, error }: Outcome) => {
        running.current = null;
        setState("off");
        const all = joined(typed, said);
        setText(all);
        if (error) {
            if ((error as { status?: number }).status === 429) showFailure(t, error);
            else toast(t("errors.dictation_unavailable"), { kind: "error" });
        } else if (!said) toast(t("chat.heardNothing"));
        else if (sending.current) onSend(all);
    };
    // It ends long after it started: with the box as it is by then.
    const latest = useRef(end);
    useEffect(() => {
        latest.current = end;
    });
    useEffect(() => {
        gone.current = false;
        return () => {
            gone.current = true;
            running.current?.cancel();
        };
    }, []);
    const start = async () => {
        if (state !== "off") return;
        setState("starting");
        setTyped(text);
        sending.current = false;
        try {
            const dictation = await startDictation(tenant, {
                words: (said) => setText(joined(text, said)),
                writing: () => setState("writing"),
                end: (outcome) => latest.current(outcome),
            });
            if (gone.current) return dictation.cancel();
            running.current = dictation;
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
        send: () => {
            sending.current = true;
            stop();
        },
        drop: () => {
            running.current?.cancel();
            running.current = null;
            setState("off");
            setText(typed);
        },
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

/** In place of the box's tools while talking: throw it away, how loud, how long, and Stop. */
export function Talking({ dictation }: { dictation: ReturnType<typeof useDictation> }) {
    const t = useT();
    const { state, drop, stop, level } = dictation;
    return (
        <>
            <button
                data-hold-update
                onPointerDown={(e) => e.preventDefault()}
                onClick={drop}
                aria-label={t("chat.dropTalking")}
                className={TOOL}
            >
                <X size={19} />
            </button>
            {state === "writing" ? (
                <p className="flex-1 px-1 text-[15px] text-gray-700">{t("chat.writingDown")}</p>
            ) : (
                <>
                    <Bars level={level} />
                    <Time running={state === "talking"} />
                    <button
                        onPointerDown={(e) => e.preventDefault()}
                        onClick={stop}
                        disabled={state !== "talking"}
                        className="flex h-9 shrink-0 items-center gap-1.5 rounded-full bg-slate-100 px-3 text-[15px] font-semibold text-gray-900 active:opacity-60 disabled:opacity-40"
                    >
                        <Square size={13} fill="currentColor" />
                        {t("chat.stopTalking")}
                    </button>
                </>
            )}
        </>
    );
}

const BARS = 22;
const BAR_MS = 100;

/** How loud it was, newest on the right. Drawn by transform alone, past React, for older phones. */
function Bars({ level }: { level: () => number }) {
    const row = useRef<HTMLDivElement>(null);
    const read = useEffectEvent(level);
    useEffect(() => {
        const heard = Array<number>(BARS).fill(0);
        const timer = setInterval(() => {
            heard.shift();
            heard.push(read());
            heard.forEach((v, i) => {
                const bar = row.current?.children[i] as HTMLElement | undefined;
                if (bar) bar.style.transform = `scaleY(${Math.max(0.12, v)})`;
            });
        }, BAR_MS);
        return () => clearInterval(timer);
    }, []);
    return (
        <div ref={row} aria-hidden className="flex h-7 min-w-0 flex-1 items-center justify-between">
            {Array.from({ length: BARS }, (_, i) => (
                <span
                    key={i}
                    className="h-full w-[3px] rounded-full bg-violet-600"
                    style={{ transform: "scaleY(0.12)" }}
                />
            ))}
        </div>
    );
}

function Time({ running }: { running: boolean }) {
    const [seconds, setSeconds] = useState(0);
    useEffect(() => {
        if (!running) return;
        const timer = setInterval(() => setSeconds((s) => s + 1), 1000);
        return () => clearInterval(timer);
    }, [running]);
    return (
        <span className="px-1 text-[15px] tabular-nums text-gray-700">
            {Math.floor(seconds / 60)}:{String(seconds % 60).padStart(2, "0")}
        </span>
    );
}
