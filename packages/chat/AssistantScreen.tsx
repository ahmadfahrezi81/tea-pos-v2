import { useMe } from "@tea-pos/api-client/me";
import { formatTime, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FooterSlot } from "@tea-pos/shell/FooterSlotContext";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { useSlug } from "@tea-pos/shell/tenant";
import { Avatar } from "@tea-pos/ui/Avatar";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Sheet, SheetMenu } from "@tea-pos/ui/Sheet";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useQueryClient } from "@tanstack/react-query";
import { Clock, Copy, Lock, SendHorizontal } from "lucide-react";
import { Fragment, useEffect, useRef, useState, type ReactNode } from "react";

import {
    isWorking,
    loadEarlierAnswers,
    useAsk,
    useAssistantChat,
    useReadAnswers,
    useWrong,
    type AssistantCard,
    type AssistantMessage,
} from "./assistant";
import { AiBadge, AssistantFace } from "./AssistantFace";
import { DecisionCard } from "./cards";
import { draftKey, readDraft, saveDraft } from "./draft";
import { withEmoji } from "./emoji/Twemoji";
import { copy, useHold } from "./menu";
import { DayLine, DownArrow, FloatingDay, MessageList, Row, TEXT, useGrowingBox } from "./messages";
import { ScreenCard } from "./screens";
import { takePlace, useChannelScroll, useEarlier, useLeaveAtTop } from "./scroll";
import { groupTurns, type Turn } from "./turns";

const MAX_LENGTH = 2000;
/** After this long, Thinking says it is still at it. */
const SLOW_MS = 10_000;

/** The Assistant (task 137): one long chat only its person sees, each answer right under its question. */
export default function AssistantScreen() {
    useLeaveAtTop();
    return (
        <div className="chat">
            <AssistantChat />
        </div>
    );
}

function AssistantChat() {
    const t = useT();
    const slug = useSlug();
    const queryClient = useQueryClient();
    const me = useMe().data?.user;
    const chat = useAssistantChat();
    const draft = draftKey(me?.id ?? "", `assistant-${slug}`);
    const [text, setText] = useState(() => readDraft(draft));
    const [sent, setSent] = useState(0);
    const [held, setHeld] = useState<AssistantMessage | null>(null);
    const ask = useAsk(
        (asked) => {
            if (readDraft(draft) === asked) saveDraft(draft, "");
        },
        // Not saved: its words go back in the box, before anything typed since.
        (failed) => setText((now) => [failed, now].filter(Boolean).join("\n")),
    );
    const items = chat.data?.items ?? [];
    const turns = groupTurns(items);
    const last = turns.at(-1);
    // My question until the server's list has it.
    const asking =
        ask.variables && !ask.isError && !items.some((m) => m.turn === ask.data?.turn)
            ? ask.variables
            : null;
    const working = !!asking || isWorking(last?.question?.status);
    const closed = !!chat.data?.closed;
    const put = (question: string) => {
        ask.mutate({ text: question, at: new Date().toISOString() });
        setSent((n) => n + 1);
    };
    const again = working || closed ? undefined : put;

    // What waits to be saved is kept too, so closing the app right after Send loses nothing.
    const unsaved = text || (ask.isPending ? ask.variables.text : "");
    useEffect(() => saveDraft(draft, unsaved), [draft, unsaved]);

    useReadAnswers(items.findLast((m) => m.role !== "user")?.at);
    // Back from a long card's own page: where the reader was.
    const [place] = useState(() => takePlace("assistant"));
    const { end, away, fresh, toBottom } = useChannelScroll({
        ids: chat.data ? [...items.map((m) => m.id), ...(asking ? [asking.at] : [])] : [],
        sent,
        place,
    });
    const { top: earlierTop, busy: earlierBusy } = useEarlier(
        () => loadEarlierAnswers(queryClient, slug),
        items[0]?.id,
        !!chat.data?.next,
    );

    const code = (chat.error as { code?: string } | null)?.code;
    if (code === "assistant_off" || code === "not_allowed")
        return (
            <>
                <Header />
                <EmptyState title={t("errors.assistant_off")} icon={Lock} className="py-16" />
            </>
        );
    const mine = { name: me?.fullName ?? "", avatar: me?.avatarUrl };
    return (
        <MessageList>
            <Header />
            <FloatingDay />
            {!chat.data && (
                <div className="space-y-3">
                    <Skeleton className="h-14 w-2/3 rounded-2xl" />
                    <Skeleton className="h-20 w-3/4 rounded-2xl" />
                </div>
            )}
            {chat.data?.next && (
                <div
                    ref={earlierTop}
                    className="flex h-10 items-center justify-center text-xs font-medium text-gray-600"
                >
                    {earlierBusy && t("chat.earlier")}
                </div>
            )}
            {turns.map((turn, i) => {
                const at = startOf(turn);
                const before = turns[i - 1];
                return (
                    <Fragment key={turn.id}>
                        {(!before || localDate(startOf(before)) !== localDate(at)) && (
                            <DayLine at={at} />
                        )}
                        {turn.question && (
                            <Question
                                id={turn.question.id}
                                at={at}
                                text={turn.question.text ?? ""}
                                me={mine}
                                active={held?.id === turn.question.id}
                                onHold={() => setHeld(turn.question!)}
                            />
                        )}
                        <Answer
                            turn={turn}
                            newest={turn === last && !asking}
                            closed={closed}
                            active={!!turn.answer && held?.id === turn.answer.id}
                            onHold={setHeld}
                            onAsk={again}
                        />
                    </Fragment>
                );
            })}
            {asking && (
                <>
                    {(!last || localDate(startOf(last)) !== localDate(asking.at)) && (
                        <DayLine at={asking.at} />
                    )}
                    <Question id={asking.at} at={asking.at} text={asking.text} me={mine} waiting />
                </>
            )}
            <div ref={end} />
            <AskBox
                text={text}
                onText={setText}
                closed={closed}
                working={working}
                onSend={() => {
                    put(text.trim());
                    setText("");
                }}
                down={away ? { fresh, go: toBottom } : undefined}
            />
            <Sheet open={!!held} onClose={() => setHeld(null)} title={t("chat.message")}>
                <div className="chat pb-2">
                    <SheetMenu
                        rows={[
                            {
                                icon: Copy,
                                label: t("chat.copy"),
                                onClick: () => {
                                    copy(held?.text ?? "", t("chat.copied"));
                                    setHeld(null);
                                },
                            },
                        ]}
                    />
                </div>
            </Sheet>
        </MessageList>
    );
}

const startOf = (turn: Turn) => (turn.question ?? turn.answer ?? turn.cards[0])!.at;

function Header() {
    const t = useT();
    return (
        <HeaderTitle>
            <span className="flex min-w-0 items-center gap-2.5">
                <AssistantFace size={36} />
                <span className="min-w-0 flex-1">
                    <span className="flex items-center gap-1.5 text-lg font-bold leading-tight">
                        <span className="truncate">{t("chat.assistant")}</span>
                        <AiBadge />
                    </span>
                    <span className="block truncate text-sm font-normal tracking-normal text-gray-900">
                        {t("chat.onlyYou")}
                    </span>
                </span>
            </span>
        </HeaderTitle>
    );
}

function Question({
    id,
    at,
    text,
    me,
    active,
    waiting,
    onHold,
}: {
    id: string;
    at: string;
    text: string;
    me: { name: string; avatar?: string };
    active?: boolean;
    /** Not saved yet. */
    waiting?: boolean;
    onHold?: () => void;
}) {
    const locale = useLocale();
    const { handlers, pressing } = useHold(() => onHold?.());
    return (
        <Row
            id={id}
            at={at}
            grouped={false}
            rising={waiting}
            face={<Avatar url={me.avatar} size={36} />}
            name={<span className="truncate">{me.name}</span>}
            time={
                <span className="flex items-center gap-0.5">
                    {formatTime(at, locale)}
                    {waiting && <Clock size={12} strokeWidth={2.5} />}
                </span>
            }
            tint={pressing || active ? "bg-brand/10" : undefined}
            hold={onHold && handlers}
        >
            <p className={TEXT}>{withEmoji(text)}</p>
        </Row>
    );
}

const SMALL = "text-[14px] font-semibold active:opacity-60 disabled:opacity-60";

function Answer({
    turn,
    newest,
    closed,
    active,
    onHold,
    onAsk,
}: {
    turn: Turn;
    /** The last question: only its failure offers Try again. */
    newest: boolean;
    closed: boolean;
    active: boolean;
    onHold: (m: AssistantMessage) => void;
    /** Asks something again; absent while it can't. */
    onAsk?: (text: string) => void;
}) {
    const t = useT();
    const locale = useLocale();
    const { question: q, answer: a, cards } = turn;
    const { handlers, pressing } = useHold(() => a && onHold(a));
    const wrong = useWrong();
    const failed = q?.status === "failed";
    const askAgain = q?.text && onAsk ? () => onAsk(q.text!) : undefined;
    const shownAt = a?.at ?? cards[0]?.at;
    let body: ReactNode;
    if (isWorking(q?.status)) body = <Thinking since={q!.at} />;
    else if (failed)
        body = (
            <>
                <p className={TEXT}>
                    {t(
                        q.error === "assistant_budget"
                            ? "chat.assistantLimit"
                            : "chat.assistantFailed",
                    )}
                </p>
                {newest && !closed && (
                    <button
                        type="button"
                        disabled={!askAgain}
                        onClick={askAgain}
                        className="mt-1.5 rounded-xl bg-brand/10 px-4 py-2.5 text-[15px] font-semibold text-brand active:opacity-70 disabled:opacity-50"
                    >
                        {t("chat.tryAgain")}
                    </button>
                )}
            </>
        );
    else
        body = (
            <>
                {a?.text && <p className={TEXT}>{withEmoji(a.text)}</p>}
                {cards.map(
                    (m) =>
                        m.card && (
                            <div key={m.id} className="mt-2">
                                <DecisionCard
                                    m={m as AssistantMessage & { card: AssistantCard }}
                                    onAskAgain={askAgain}
                                />
                            </div>
                        ),
                )}
                {a?.link && (
                    <div className="mt-2">
                        <ScreenCard link={a.link} />
                    </div>
                )}
                {a &&
                    (a.wrong ? (
                        <p className="py-1.5 text-[14px] text-gray-700">{t("chat.wrongSent")}</p>
                    ) : (
                        <button
                            type="button"
                            onClick={() => wrong.mutate(a)}
                            className={`${SMALL} -ml-2 px-2 py-1.5 text-gray-600`}
                        >
                            {t("chat.wrong")}
                        </button>
                    ))}
            </>
        );
    return (
        <Row
            id={a?.id ?? `${turn.id}-answer`}
            at={shownAt}
            grouped={false}
            face={<AssistantFace size={36} />}
            name={
                <>
                    <span className="truncate">{t("chat.assistant")}</span>
                    <AiBadge />
                </>
            }
            time={shownAt && formatTime(shownAt, locale)}
            tint={pressing || active ? "bg-brand/10" : undefined}
            hold={a?.text ? handlers : undefined}
        >
            {body}
        </Row>
    );
}

/** Its icon turning, until the whole answer takes its place. */
function Thinking({ since }: { since: string }) {
    const t = useT();
    const [slow, setSlow] = useState(false);
    useEffect(() => {
        const left = SLOW_MS - (Date.now() - Date.parse(since));
        const timer = setTimeout(() => setSlow(true), Math.max(0, left));
        return () => clearTimeout(timer);
    }, [since]);
    return (
        <p role="status" className="flex items-center gap-2 py-0.5 text-[16px] text-gray-700">
            <span className="animate-spin [animation-duration:2.4s]">
                <AssistantFace size={18} bare />
            </span>
            {t(slow ? "chat.stillWorking" : "chat.thinking")}
        </p>
    );
}

/** Text and Send, nothing else; it stays open for typing while an answer is on its way. */
function AskBox({
    text,
    onText,
    closed,
    working,
    onSend,
    down,
}: {
    text: string;
    onText: (text: string) => void;
    closed: boolean;
    working: boolean;
    onSend: () => void;
    down?: { fresh: number; go: () => void };
}) {
    const t = useT();
    const box = useGrowingBox(text);
    const typingAtSend = useRef(false);
    return (
        <FooterSlot>
            <div className="chat relative bg-white">
                {down && <DownArrow {...down} />}
                <div className="flex items-end gap-2 overflow-hidden rounded-t-2xl border border-b-0 border-slate-300 bg-white px-3 py-2">
                    {closed ? (
                        <p className="flex-1 py-2 text-center text-[15px] text-gray-700">
                            {t("chat.assistantLimit")}
                        </p>
                    ) : (
                        <>
                            <textarea
                                ref={box}
                                data-chat-box
                                rows={1}
                                value={text}
                                maxLength={MAX_LENGTH}
                                onChange={(e) => onText(e.target.value)}
                                placeholder={t("chat.askAssistant")}
                                className="block h-10 max-h-32 min-w-0 flex-1 resize-none bg-transparent px-1 py-2.5 text-[16px] leading-5 text-gray-900 outline-none placeholder:text-gray-600"
                            />
                            <button
                                // As in the chats: the keyboard stays up after sending.
                                onPointerDown={(e) => {
                                    e.preventDefault();
                                    typingAtSend.current = document.activeElement === box.current;
                                }}
                                onClick={() => {
                                    onSend();
                                    if (typingAtSend.current) box.current?.focus();
                                }}
                                disabled={working || !text.trim()}
                                aria-label={t("chat.send")}
                                className="mb-0.5 flex size-9 shrink-0 items-center justify-center rounded-full bg-brand/15 text-brand transition-colors active:opacity-70 disabled:bg-slate-100 disabled:text-gray-400"
                            >
                                <SendHorizontal
                                    size={21}
                                    strokeWidth={2.5}
                                    className="translate-x-[1.5px]"
                                />
                            </button>
                        </>
                    )}
                </div>
            </div>
        </FooterSlot>
    );
}
