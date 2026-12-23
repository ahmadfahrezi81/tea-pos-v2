import { useMe } from "@tea-pos/api-client/me";
import { formatTime, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FooterSlot } from "@tea-pos/shell/FooterSlotContext";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { useSlug } from "@tea-pos/shell/tenant";
import { Avatar } from "@tea-pos/ui/Avatar";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useQueryClient } from "@tanstack/react-query";
import { Asterisk, Clock, Lock, ThumbsDown, ThumbsUp } from "lucide-react";
import {
    Fragment,
    useEffect,
    useImperativeHandle,
    useRef,
    useState,
    type ReactNode,
    type Ref,
} from "react";

import {
    isWorking,
    loadEarlierAnswers,
    useAsk,
    useAssistantChat,
    useReadAnswers,
    useRate,
    type AssistantMessage,
    type Rating,
} from "./assistant";
import { AiBadge, AssistantFace } from "./AssistantFace";
import { DecisionCard } from "./cards";
import { draftKey, readDraft, saveDraft } from "./draft";
import { AssistantMenu, useHold } from "./menu";
import {
    ChatTitle,
    DayLine,
    DownArrow,
    FloatingDay,
    MessageList,
    MessageText,
    Row,
    SendButton,
    keepMoney,
    TEXT,
    useGrowingBox,
} from "./messages";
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
    const box = useRef<AskBoxHandle>(null);
    const [sent, setSent] = useState(0);
    const [held, setHeld] = useState<AssistantMessage | null>(null);
    const rate = useRate();
    const ask = useAsk(
        (asked) => {
            if (readDraft(draft) === asked) saveDraft(draft, "");
        },
        // Not saved: its words go back in the box, before anything typed since.
        (failed) => box.current?.putBack(failed),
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
            {chat.data && turns.length === 0 && !asking && (
                <EmptyState
                    title={t("chat.noMessages")}
                    body={t("chat.noAnswersSub")}
                    icon={Asterisk}
                    className="py-16"
                />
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
                            onRate={(m, rating) => rate.mutate({ m, rating })}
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
                ref={box}
                draft={draft}
                saving={ask.isPending ? ask.variables.text : ""}
                closed={closed}
                working={working}
                onSend={put}
                down={away ? { fresh, go: toBottom } : undefined}
            />
            {held && (
                <AssistantMenu
                    text={held.text ?? ""}
                    rating={held.rating}
                    onRate={
                        held.role === "user"
                            ? undefined
                            : (rating) => rate.mutate({ m: held, rating })
                    }
                    onClose={() => setHeld(null)}
                />
            )}
        </MessageList>
    );
}

const THUMBS = [
    ["good", ThumbsUp, "chat.goodAnswer"],
    ["bad", ThumbsDown, "chat.badAnswer"],
] as const;

/** Good or bad, under the newest answer: one tap, and the same tap takes it back. */
function Thumbs({ rating, onRate }: { rating?: Rating; onRate: (rating: Rating) => void }) {
    const t = useT();
    return (
        <div className="-ml-2.5 flex">
            {THUMBS.map(([value, Icon, label]) => (
                <button
                    key={value}
                    type="button"
                    aria-label={t(label)}
                    aria-pressed={rating === value}
                    onClick={() => onRate(value)}
                    className={`flex size-10 items-center justify-center active:opacity-60 ${rating === value ? "text-violet-600" : "text-gray-600"}`}
                >
                    <Icon size={20} fill={rating === value ? "currentColor" : "none"} />
                </button>
            ))}
        </div>
    );
}

const startOf = (turn: Turn) => (turn.question ?? turn.answer ?? turn.cards[0])!.at;

function Header() {
    const t = useT();
    return (
        <HeaderTitle>
            <ChatTitle
                face={<AssistantFace size={36} />}
                name={t("chat.assistant")}
                badge={<AiBadge />}
                line={t("chat.onlyYou")}
            />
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
            <MessageText text={text} />
        </Row>
    );
}

function Answer({
    turn,
    newest,
    closed,
    active,
    onHold,
    onAsk,
    onRate,
}: {
    turn: Turn;
    /** The last question: only it shows Try again and the thumbs; a held older answer has them too. */
    newest: boolean;
    closed: boolean;
    active: boolean;
    onHold: (m: AssistantMessage) => void;
    /** Asks something again; absent while it can't. */
    onAsk?: (text: string) => void;
    onRate: (m: AssistantMessage, rating: Rating) => void;
}) {
    const t = useT();
    const locale = useLocale();
    const { question: q, answer: a, cards } = turn;
    const { handlers, pressing } = useHold(() => a && onHold(a));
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
                {a?.text && <MessageText text={keepMoney(a.text)} />}
                {cards.map(
                    (m) =>
                        m.card && (
                            <div key={m.id} className="mt-2">
                                <DecisionCard id={m.id} card={m.card} onAskAgain={askAgain} />
                            </div>
                        ),
                )}
                {a?.link && (
                    <div className="mt-2">
                        <ScreenCard link={a.link} />
                    </div>
                )}
                {a && newest && <Thumbs rating={a.rating} onRate={(r) => onRate(a, r)} />}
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

interface AskBoxHandle {
    /** A question that was not saved: its words, before anything typed since. */
    putBack: (text: string) => void;
}

/**
 * Text and Send, nothing else; it stays open for typing while an answer is on its way. The text
 * lives here, so a key press never draws the whole chat again.
 */
function AskBox({
    ref,
    draft,
    saving,
    closed,
    working,
    onSend,
    down,
}: {
    ref: Ref<AskBoxHandle>;
    draft: string;
    /** A question on its way to being saved. */
    saving: string;
    closed: boolean;
    working: boolean;
    onSend: (text: string) => void;
    down?: { fresh: number; go: () => void };
}) {
    const t = useT();
    const [text, setText] = useState(() => readDraft(draft));
    const box = useGrowingBox(text);
    useImperativeHandle(
        ref,
        () => ({
            putBack: (failed) => setText((now) => [failed, now].filter(Boolean).join("\n")),
        }),
        [],
    );
    // What waits to be saved is kept too, so closing the app right after Send loses nothing.
    const unsaved = text || saving;
    useEffect(() => saveDraft(draft, unsaved), [draft, unsaved]);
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
                                onChange={(e) => setText(e.target.value)}
                                placeholder={t("chat.askAssistant")}
                                className="block h-10 max-h-32 min-w-0 flex-1 resize-none bg-transparent px-1 py-2.5 text-[16px] leading-5 text-gray-900 outline-none placeholder:text-gray-600"
                            />
                            <SendButton
                                box={box}
                                disabled={working || !text.trim()}
                                onSend={() => {
                                    onSend(text.trim());
                                    setText("");
                                }}
                                className="mb-0.5 bg-violet-600"
                            />
                        </>
                    )}
                </div>
            </div>
        </FooterSlot>
    );
}
