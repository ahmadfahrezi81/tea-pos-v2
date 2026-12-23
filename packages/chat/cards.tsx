import { formatMoney } from "@tea-pos/format";
import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { FooterSlot } from "@tea-pos/shell/FooterSlotContext";
import { useSlug } from "@tea-pos/shell/tenant";
import { ActionButton } from "@tea-pos/ui/ActionButton";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useNavigate, useRouter } from "@tanstack/react-router";
import { Check, ClipboardCheck, X } from "lucide-react";

import { useCard, useCardMessage, type AssistantCard, type CardEnd } from "./assistant";
import { peopleCount } from "./events";
import { keepMoney, MessageText } from "./messages";
import { rememberPlace } from "./scroll";

// The Assistant's card (task 137): what will change, and the only button that saves it. It only
// grows down: names, messages and amounts go onto the next line, nothing is cut off.

/** More people than this are looked through on their own page before they can be approved. */
const FEW = 5;

type Translate = (key: MessageKey) => string;
type Person = NonNullable<AssistantCard["people"]>[number];

const TITLE = {
    approve: "chat.approveTitle",
    reject: "chat.rejectTitle",
    post: "chat.postTitle",
} as const;
const BUTTON = { approve: "chat.approve", reject: "chat.reject", post: "chat.post" } as const;
const DONE = {
    approve: "chat.approvedLine",
    reject: "chat.rejectedLine",
    post: "chat.postedLine",
} as const;

/** The card's own words for a key: how many, how much, which chat. */
const words = (t: Translate, key: MessageKey, c: AssistantCard) =>
    t(key)
        .replace("{n}", String(c.count ?? 0))
        .replace("{amount}", formatMoney(c.amount ?? 0))
        .replace("{name}", () => c.channel ?? "");

/** Who and how much a cancelled card was about, or which chat. */
function cancelled(t: Translate, c: AssistantCard) {
    const people = c.people ?? [];
    if (c.action === "post" || !people.length) return words(t, TITLE[c.action], c);
    const who = people.length === 1 ? people[0]!.name : peopleCount(people.length, t);
    return `${who}, ${keepMoney(formatMoney(c.amount ?? 0))}`;
}

/** "2 commissions, 1 claim". */
function waitingLine(t: Translate, p: Person) {
    const part = (n: number | undefined, one: MessageKey, many: MessageKey) =>
        n ? [n === 1 ? t(one) : t(many).replace("{n}", String(n))] : [];
    return [
        ...part(p.commissions, "chat.oneCommission", "chat.commissions"),
        ...part(p.claims, "chat.oneClaim", "chat.claims"),
    ].join(", ");
}

function PeopleToDecide({ people }: { people: Person[] }) {
    const t = useT();
    return (
        <ul>
            {people.map((p, i) => (
                <li
                    key={i}
                    className="flex flex-wrap items-center gap-x-3 border-b border-slate-100 py-2.5 last:border-b-0"
                >
                    <div className="min-w-0 flex-1 basis-32">
                        <p className="text-[16px] font-semibold wrap-anywhere text-gray-900">
                            {p.name}
                        </p>
                        <p className="text-[14px] wrap-anywhere text-gray-700">
                            {waitingLine(t, p)}
                        </p>
                    </div>
                    <p className="ml-auto text-right text-[16px] font-semibold wrap-anywhere text-gray-900">
                        {formatMoney(p.amount)}
                    </p>
                </li>
            ))}
        </ul>
    );
}

function Total({ amount }: { amount: number }) {
    const t = useT();
    return (
        <p className="flex flex-wrap items-baseline gap-x-3 text-[17px] font-bold text-gray-900">
            {t("chat.cardTotal")}
            <span className="ml-auto text-right wrap-anywhere">{formatMoney(amount)}</span>
        </p>
    );
}

const BIG = "w-full rounded-xl px-3 py-3 text-[16px] font-semibold active:opacity-80";

/** The button that saves: it says what it does. */
function SaveButton({ card: c, onSave }: { card: AssistantCard; onSave: () => Promise<unknown> }) {
    const t = useT();
    return (
        <ActionButton
            action={onSave}
            // Shown by the save itself.
            onError={() => {}}
            className={`${BIG} text-white ${c.action === "reject" ? "bg-red-600" : "bg-brand"}`}
        >
            {t(BUTTON[c.action])}
        </ActionButton>
    );
}

/** A card that ended: one line. Too late or changed says so, and asks the question again. */
function Ended({
    card: c,
    end,
    onAskAgain,
}: {
    card: AssistantCard;
    end: CardEnd;
    onAskAgain?: () => void;
}) {
    const t = useT();
    if (end === "confirmed" || end === "cancelled") {
        const Icon = end === "confirmed" ? Check : X;
        return (
            <p
                className={`flex items-start gap-2 rounded-xl px-3 py-2.5 text-[15px] font-semibold ${end === "confirmed" ? "bg-green-50 text-green-900" : "bg-slate-100 text-gray-700"}`}
            >
                <Icon size={18} strokeWidth={3} className="mt-0.5 shrink-0" />
                <span className="min-w-0 wrap-anywhere">
                    {end === "confirmed"
                        ? words(t, DONE[c.action], c)
                        : t("chat.cancelledLine").replace("{what}", () => cancelled(t, c))}
                </span>
            </p>
        );
    }
    return (
        <div className="space-y-2.5 rounded-xl border border-slate-200 bg-white p-3">
            <p className="text-[16px] font-bold wrap-anywhere text-gray-900">
                {words(t, TITLE[c.action], c)}
            </p>
            <p className="text-[15px] wrap-anywhere text-gray-700">
                {t(end === "changed" ? "chat.cardChanged" : "chat.cardExpired")}
            </p>
            {onAskAgain && (
                <button
                    type="button"
                    onClick={onAskAgain}
                    className={`${BIG} bg-brand/10 text-brand`}
                >
                    {t("chat.askAgain")}
                </button>
            )}
        </div>
    );
}

export function DecisionCard({
    id,
    card: c,
    onAskAgain,
}: {
    id: string;
    card: AssistantCard;
    /** Absent while it can't be asked. */
    onAskAgain?: () => void;
}) {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const { end, decide } = useCard(id, c);
    if (end) return <Ended card={c} end={end} onAskAgain={onAskAgain} />;
    const people = c.people ?? [];
    const many = people.length > FEW;
    return (
        <div className="space-y-3 rounded-xl border border-slate-200 bg-white p-3">
            <p className="text-[17px] font-bold wrap-anywhere text-gray-900">
                {words(t, TITLE[c.action], c)}
            </p>
            {c.action === "post" ? (
                <>
                    <MessageText
                        text={c.text ?? ""}
                        className="border-l-4 border-slate-200 pl-3 text-[16px] leading-6 wrap-anywhere whitespace-pre-wrap text-gray-900"
                    />
                    {!!c.tagged?.length && (
                        <p className="text-[14px] wrap-anywhere text-gray-700">
                            {t("chat.cardTagged").replace("{names}", () => c.tagged!.join(", "))}
                        </p>
                    )}
                    {c.screen && (
                        <p className="text-[14px] wrap-anywhere text-gray-700">
                            {t("chat.cardScreen").replace("{name}", () => c.screen!)}
                        </p>
                    )}
                </>
            ) : (
                <>
                    {many ? (
                        <p className="text-[16px] text-gray-900">
                            {t("chat.people").replace("{n}", String(people.length))}
                        </p>
                    ) : (
                        <PeopleToDecide people={people} />
                    )}
                    <Total amount={c.amount ?? 0} />
                </>
            )}
            <div className="space-y-2">
                {many ? (
                    <button
                        type="button"
                        onClick={() => {
                            rememberPlace("assistant");
                            void navigate({ to: `/${slug}/chats/assistant/card/${id}` });
                        }}
                        className={`${BIG} bg-brand text-white`}
                    >
                        {t(c.action === "reject" ? "chat.seeAndReject" : "chat.seeAndApprove")}
                    </button>
                ) : (
                    <SaveButton card={c} onSave={() => decide.mutateAsync({ save: true })} />
                )}
                <button
                    type="button"
                    disabled={decide.isPending}
                    onClick={() => decide.mutate({ save: false })}
                    className={`${BIG} bg-slate-100 text-gray-900 disabled:opacity-50`}
                >
                    {t("common.cancel")}
                </button>
            </div>
        </div>
    );
}

/** Everyone on a long card: the total and the button stay at the bottom. */
export default function AssistantCardScreen({ id }: { id: string }) {
    const { loading, card } = useCardMessage(id);
    const t = useT();
    if (loading)
        return (
            <div className="space-y-3">
                <Skeleton className="h-16 rounded-2xl" />
                <Skeleton className="h-64 rounded-2xl" />
            </div>
        );
    if (!card)
        return (
            <EmptyState
                title={t("errors.assistant_not_found")}
                icon={ClipboardCheck}
                className="py-16"
            />
        );
    return <CardPage id={id} card={card} />;
}

function CardPage({ id, card: c }: { id: string; card: AssistantCard }) {
    const t = useT();
    const router = useRouter();
    const { end, decide } = useCard(id, c, () => router.history.back());
    return (
        <div className="chat space-y-3">
            {end ? (
                <Ended card={c} end={end} />
            ) : (
                <p className="px-1 text-xl font-bold wrap-anywhere text-gray-900">
                    {words(t, TITLE[c.action], c)}
                </p>
            )}
            <div className="rounded-2xl bg-white px-4 py-1">
                <PeopleToDecide people={c.people ?? []} />
            </div>
            {!end && (
                <FooterSlot>
                    <div className="chat space-y-2.5 px-4 py-3">
                        <Total amount={c.amount ?? 0} />
                        <SaveButton card={c} onSave={() => decide.mutateAsync({ save: true })} />
                    </div>
                </FooterSlot>
            )}
        </div>
    );
}
