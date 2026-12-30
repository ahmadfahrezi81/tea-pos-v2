import { useMe } from "@tea-pos/api-client/me";
import { formatTime, localDate } from "@tea-pos/format";
import type { MessageKey } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FooterSlot } from "@tea-pos/shell/FooterSlotContext";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { useSlug, useTenant } from "@tea-pos/shell/tenant";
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

import { askedName, storesIn, taggedIn } from "./asking";
import {
    askedBefore,
    isWorking,
    loadEarlierAnswers,
    useAsk,
    useAskableStores,
    useAssistantChat,
    useEveryone,
    useReadAnswers,
    useRate,
    type Asked,
    type AssistantMessage,
    type Rating,
    type Tagged,
} from "./assistant";
import { AiBadge, AssistantFace } from "./AssistantFace";
import {
    AddPhotos,
    BoxText,
    MentionButton,
    PickedPhotos,
    StoreButton,
    Suggestions,
    useTyped,
} from "./box";
import { DecisionCard } from "./cards";
import { draftKey, readDraft, saveDraft } from "./draft";
import { withMentions } from "./mentions";
import { AssistantMenu, useHold } from "./menu";
import {
    ChatTitle,
    DayLine,
    DownArrow,
    FloatingDay,
    MessageList,
    MessageText,
    riseAfter,
    Row,
    SendButton,
    keepMoney,
    TEXT,
} from "./messages";
import type { OutPhoto } from "./outbox";
import { PhotoGrid, Photos } from "./photos";
import { ScreenCard } from "./screens";
import { takePlace, useChannelScroll, useEarlier, useLeaveAtTop } from "./scroll";
import { Working } from "./steps";
import { groupTurns, type Turn } from "./turns";

const MAX_LENGTH = 2000;
/** At most this many photos in one question, and people tagged (Go's own limits). */
const MAX_PHOTOS = 3;
const MAX_TAGGED = 10;

/** The Assistant (task 137): one long chat only its person sees, each answer right under its question. */
export default function AssistantScreen() {
    useLeaveAtTop();
    return (
        <div className="chat">
            <AssistantChat />
        </div>
    );
}

/** Why there is no answer, and the button for it: none where asking again would only fail again. */
const FAILURES: Record<string, { why: MessageKey; again?: MessageKey }> = {
    assistant_budget: { why: "chat.failedBudget" },
    assistant_unavailable: { why: "chat.failedService", again: "chat.tryAgain" },
    assistant_too_much: { why: "chat.failedTooMuch" },
    assistant_cut_off: { why: "chat.failedTooMuch" },
    assistant_signed_out: { why: "chat.failedSignedOut", again: "chat.askAgain" },
};
const OURS: (typeof FAILURES)[string] = { why: "chat.failedOurs", again: "chat.tryAgain" };

/** Only someone with Office access asks about a person or a store: the rest have no list to pick from. */
const useInOffice = () => !!useTenant()?.tenant.access.backoffice;

function AssistantChat() {
    const t = useT();
    const slug = useSlug();
    const queryClient = useQueryClient();
    const me = useMe().data?.user;
    const office = useInOffice();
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
        // Not saved: it goes back in the box, before anything typed since.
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
    const put = (question: Omit<Asked, "at">) => {
        ask.mutate({ ...question, at: new Date().toISOString() });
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
                    body={t(office ? "chat.noAnswersSub" : "chat.noAnswersSubHelp")}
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
                                tagged={turn.question.tagged}
                                photos={
                                    !!turn.question.photos?.length && (
                                        <Photos photos={turn.question.photos} />
                                    )
                                }
                                me={mine}
                                active={held?.id === turn.question.id}
                                onHold={
                                    turn.question.text ? () => setHeld(turn.question!) : undefined
                                }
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
                    <Question
                        id={asking.at}
                        at={asking.at}
                        text={asking.text}
                        tagged={asking.tagged}
                        photos={
                            asking.photos.length > 0 && (
                                <PhotoGrid
                                    photos={asking.photos.map((p) => ({
                                        src: p.local,
                                        width: p.uploaded?.width ?? 0,
                                        height: p.uploaded?.height ?? 0,
                                    }))}
                                />
                            )
                        }
                        me={mine}
                        waiting
                    />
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

const namesOf = (tagged: Tagged[], stores: boolean) =>
    tagged.filter((p) => (p.kind === "store") === stores).map((p) => p.name);

function Question({
    id,
    at,
    text,
    tagged,
    photos,
    me,
    active,
    waiting,
    onHold,
}: {
    id: string;
    at: string;
    text: string;
    tagged?: Tagged[] | null;
    photos?: ReactNode;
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
            {text && (
                <MessageText
                    text={text}
                    draw={(line) =>
                        withMentions(
                            line,
                            namesOf(tagged ?? [], false),
                            false,
                            "",
                            namesOf(tagged ?? [], true),
                        )
                    }
                />
            )}
            {photos && <div className="mt-1.5">{photos}</div>}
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
    onAsk?: (question: Omit<Asked, "at">) => void;
    onRate: (m: AssistantMessage, rating: Rating) => void;
}) {
    const t = useT();
    const locale = useLocale();
    const { question: q, answer: a, cards } = turn;
    // Watched while it worked: its answer comes in. One already there when the chat opened never moves.
    const [rising] = useState(isWorking(q?.status));
    const part = (i: number) =>
        rising ? { className: "mt-2 animate-rise-in", style: riseAfter(i) } : { className: "mt-2" };
    const { handlers, pressing } = useHold(() => a && onHold(a));
    const failed = q?.status === "failed" ? (FAILURES[q.error ?? ""] ?? OURS) : undefined;
    const askAgain = q && onAsk ? () => onAsk(askedBefore(q)) : undefined;
    const shownAt = a?.at ?? cards[0]?.at;
    let body: ReactNode;
    if (isWorking(q?.status)) body = <Working since={q!.at} steps={q!.steps ?? []} />;
    else if (failed)
        body = (
            <>
                <p className={TEXT}>{t(failed.why)}</p>
                {failed.again && newest && !closed && (
                    <button
                        type="button"
                        disabled={!askAgain}
                        onClick={askAgain}
                        className="mt-1.5 rounded-xl bg-brand/10 px-4 py-2.5 text-[15px] font-semibold text-brand active:opacity-70 disabled:opacity-50"
                    >
                        {t(failed.again)}
                    </button>
                )}
            </>
        );
    else
        body = (
            <>
                {a?.text && <MessageText answer rising={rising} text={keepMoney(a.text)} />}
                {cards.map(
                    (m, i) =>
                        m.card && (
                            <div key={m.id} {...part(i + 1)}>
                                <DecisionCard
                                    id={m.id}
                                    card={m.card}
                                    onAskAgain={askAgain}
                                    short={cards.length > 1}
                                />
                            </div>
                        ),
                )}
                {a?.link && (
                    <div {...part(1)}>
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

interface AskBoxHandle {
    /** A question that was not saved: its words, before anything typed since, and its photos. */
    putBack: (asked: Asked) => void;
}

/**
 * Text, photos and people (task 143); it stays open for typing while an answer is on its way. The text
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
    onSend: (question: Omit<Asked, "at">) => void;
    down?: { fresh: number; go: () => void };
}) {
    const t = useT();
    const typed = useTyped(() => readDraft(draft));
    const { text, setText, caret, box } = typed;
    const [photos, setPhotos] = useState<OutPhoto[]>([]);
    // Whom the list's taps meant: two people can have one name.
    const [picked, setPicked] = useState<Tagged[]>([]);
    const [stores, setStores] = useState<Tagged[]>([]);
    const office = useInOffice();
    const askable = useAskableStores(office);
    const everyone = useEveryone(office && text.includes("@"));
    const names = [...everyone, ...picked].map((p) => p.name);
    const asked = askedName(text.slice(0, caret), names);
    const found =
        asked === undefined
            ? []
            : everyone
                  .filter((p) => p.name.toLowerCase().includes(asked.toLowerCase()))
                  .slice(0, 5);
    useImperativeHandle(
        ref,
        () => ({
            putBack: (failed) => {
                setText((now) => [failed.text, now].filter(Boolean).join("\n"));
                setPhotos((now) => [...failed.photos, ...now].slice(0, MAX_PHOTOS));
                setPicked((now) => [...failed.tagged.filter((p) => !p.kind), ...now]);
                setStores((now) => [...failed.tagged.filter((p) => p.kind), ...now]);
            },
        }),
        [setText],
    );
    // What waits to be saved is kept too, so closing the app right after Send loses nothing.
    const unsaved = text || saving;
    useEffect(() => saveDraft(draft, unsaved), [draft, unsaved]);
    return (
        <FooterSlot>
            <div className="chat relative bg-white">
                <Suggestions
                    rows={found.map((p) => ({
                        key: p.id,
                        icon: <Avatar url={p.avatarUrl} size={32} />,
                        label: p.name,
                        more: everyone.some((x) => x.name === p.name && x.id !== p.id)
                            ? p.email
                            : undefined,
                    }))}
                    onPick={(id) => {
                        const { name } = everyone.find((p) => p.id === id)!;
                        setPicked((now) => [...now, { id, name }]);
                        typed.mention(name);
                    }}
                />
                {down && <DownArrow {...down} />}
                <div className="overflow-hidden rounded-t-2xl border border-b-0 border-slate-300 bg-white px-3 py-2">
                    {closed ? (
                        <p className="py-2 text-center text-[15px] text-gray-700">
                            {t("chat.assistantLimit")}
                        </p>
                    ) : (
                        <>
                            <PickedPhotos
                                photos={photos}
                                onDrop={(p) => {
                                    URL.revokeObjectURL(p.local);
                                    setPhotos((now) => now.filter((x) => x !== p));
                                }}
                            />
                            <BoxText
                                typed={typed}
                                lit={withMentions(
                                    text,
                                    names,
                                    true,
                                    "",
                                    stores.map((s) => s.name),
                                )}
                                maxLength={MAX_LENGTH}
                                placeholder={t("chat.askAssistant")}
                            />
                            <div className="flex items-center gap-1.5">
                                <AddPhotos
                                    room={MAX_PHOTOS - photos.length}
                                    onAdd={(more) => setPhotos((now) => [...now, ...more])}
                                />
                                {office && (
                                    <>
                                        <MentionButton onClick={typed.atSign} />
                                        <StoreButton
                                            stores={askable}
                                            onPick={(s) => {
                                                setStores((now) => [...now, s]);
                                                typed.word(s.name);
                                            }}
                                        />
                                    </>
                                )}
                                <SendButton
                                    box={box}
                                    disabled={working || !(text.trim() || photos.length)}
                                    onSend={() => {
                                        onSend({
                                            text: text.trim(),
                                            photos,
                                            tagged: [
                                                ...storesIn(text, stores),
                                                ...taggedIn<Tagged>(text, everyone, picked).map(
                                                    ({ id, name }) => ({ id, name }),
                                                ),
                                            ].slice(0, MAX_TAGGED),
                                        });
                                        setText("");
                                        setPhotos([]);
                                        setPicked([]);
                                        setStores([]);
                                    }}
                                    className="ml-auto bg-violet-600"
                                />
                            </div>
                        </>
                    )}
                </div>
            </div>
        </FooterSlot>
    );
}
