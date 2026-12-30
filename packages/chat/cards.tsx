import { formatDay, formatMoney } from "@tea-pos/format";
import type { MessageKey } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useApp } from "@tea-pos/shell/AppContext";
import { FooterSlot } from "@tea-pos/shell/FooterSlotContext";
import { useSlug } from "@tea-pos/shell/tenant";
import { useAmount, useDays } from "@tea-pos/supply/words";
import { ActionButton } from "@tea-pos/ui/ActionButton";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useNavigate, useRouter } from "@tanstack/react-router";
import { Check, ChevronDown, ClipboardCheck, X } from "lucide-react";
import { useState } from "react";

import { useCard, useCardMessage, type AssistantCard, type CardEnd } from "./assistant";
import { peopleCount } from "./events";
import { MessageText } from "./messages";
import { rememberPlace } from "./scroll";

// The Assistant's card (task 137): what will change, and the only button that saves it. It only
// grows down: names, messages and amounts go onto the next line, nothing is cut off.

/** More people than this are looked through on their own page before they can be approved. */
const FEW = 5;
/** Lines of a Supply card in the chat; the rest is on its own page. */
const LINES = 10;

type Translate = (key: MessageKey) => string;
type Person = NonNullable<AssistantCard["people"]>[number];
type Line = NonNullable<AssistantCard["lines"]>[number];

const TITLE = {
    approve: "chat.approveTitle",
    reject: "chat.rejectTitle",
    post: "chat.postTitle",
    buy: "chat.buyTitle",
    check: "chat.checkTitle",
    cost: "chat.costTitle",
    // A change says its own title.
    change: "chat.save",
} as const;
const BUTTON = {
    approve: "chat.approve",
    reject: "chat.reject",
    post: "chat.post",
    buy: "chat.save",
    check: "chat.save",
    cost: "chat.save",
    change: "chat.save",
} as const;
const DONE = {
    approve: "chat.approvedLine",
    reject: "chat.rejectedLine",
    post: "chat.postedLine",
    buy: "chat.savedMany",
    check: "chat.savedMany",
    cost: "chat.savedCost",
    change: "chat.savedChange",
} as const;

const isSupply = (c: AssistantCard) =>
    c.action === "buy" || c.action === "check" || c.action === "cost";

/** The card's own words for a key: how many, how much, which chat. */
const words = (t: Translate, key: MessageKey, c: AssistantCard) =>
    t(key)
        .replace("{n}", String(c.count ?? c.lines?.length ?? 0))
        .replace("{amount}", formatMoney(c.amount ?? 0))
        .replace("{name}", () => c.channel ?? "")
        .replace("{what}", () => changeOf(c));

/** A change in a few words: "New task, Buy ice". */
const changeOf = (c: AssistantCard) => [c.title, c.rows?.[0]?.now].filter(Boolean).join(", ");

function useTitle(c: AssistantCard) {
    const t = useT();
    const locale = useLocale();
    if (c.action === "change") return c.title ?? "";
    return words(t, TITLE[c.action], c).replace("{date}", () =>
        c.date ? formatDay(c.date, locale) : "",
    );
}

/** What a saved card did. */
const done = (t: Translate, c: AssistantCard) =>
    words(
        t,
        c.delete
            ? "chat.deletedChange"
            : c.action !== "cost" && c.lines?.length === 1
              ? "chat.savedOne"
              : DONE[c.action],
        c,
    );

/** The same with who did it: "Saved by Ani · 2 items". */
function doneBy(t: Translate, c: AssistantCard, name: string) {
    // Without the amount, for someone who may not see it.
    const what =
        c.action === "change" || isSupply(c)
            ? cancelled(t, c)
            : c.action === "post" || c.amount
              ? done(t, c)
              : words(t, "chat.manyItems", c);
    return t("chat.savedBy")
        .replace("{name}", () => name)
        .replace("{what}", () => what);
}

/** Who and how much a cancelled card was about, or which chat. */
function cancelled(t: Translate, c: AssistantCard) {
    if (c.action === "change") return changeOf(c);
    if (isSupply(c))
        return c.lines?.length === 1 ? c.lines[0]!.name : words(t, "chat.manyItems", c);
    const people = c.people ?? [];
    if (c.action === "post" || !people.length) return words(t, TITLE[c.action], c);
    const who = people.length === 1 ? people[0]!.name : peopleCount(people.length, t);
    return `${who}, ${formatMoney(c.amount ?? 0)}`;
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

/** What stands under an item: what is new or odd about it, then what it changes. */
function useLineNotes(c: AssistantCard) {
    const t = useT();
    const locale = useLocale();
    const amount = useAmount();
    const days = useDays();
    return (l: Line) => {
        const say = (key: MessageKey, n: number) =>
            t(key).replace("{amount}", () => amount(Math.abs(n), l.unit));
        const notes: { text: string; warn?: boolean }[] = [];
        if (l.new) notes.push({ text: t("chat.lineNew") });
        if (l.date) notes.push({ text: formatDay(l.date, locale) });
        if (l.said)
            notes.push({
                text: say("chat.lineSaid", l.amount).replace("{said}", () => l.said!),
                warn: true,
            });
        if (l.same) notes.push({ text: t("chat.lineSame"), warn: true });
        if (l.countedOn)
            notes.push({
                text: t("chat.lineCounted").replace("{date}", () =>
                    formatDay(l.countedOn!, locale),
                ),
                warn: true,
            });
        if (l.expected !== undefined)
            notes.push({ text: say("chat.lineThought", Math.max(0, l.expected)) });
        if (c.action === "buy" && l.daysLeft !== undefined)
            notes.push({ text: t("chat.lineAfter").replace("{days}", () => days(l.daysLeft!)) });
        return notes;
    };
}

function SupplyLines({ card: c, lines }: { card: AssistantCard; lines: Line[] }) {
    const t = useT();
    const amount = useAmount();
    const notes = useLineNotes(c);
    const row =
        "flex flex-wrap items-start gap-x-3 border-b border-slate-100 py-2.5 last:border-b-0";
    return (
        <ul>
            {lines.map((l, i) => (
                <li key={i} className={row}>
                    <div className="min-w-0 flex-1 basis-24">
                        <p className="text-[16px] font-semibold wrap-anywhere text-gray-900">
                            {l.name}
                        </p>
                        {notes(l).map((n) => (
                            <p
                                key={n.text}
                                className={`text-[14px] wrap-anywhere ${n.warn ? "text-amber-800" : "text-gray-700"}`}
                            >
                                {n.text}
                            </p>
                        ))}
                    </div>
                    <div className="ml-auto text-right">
                        <p className="text-[16px] font-semibold wrap-anywhere text-gray-900">
                            {amount(l.amount, l.unit)}
                        </p>
                        {!!l.price && l.price !== c.amount && (
                            <p className="text-[14px] text-gray-700">{formatMoney(l.price)}</p>
                        )}
                    </div>
                </li>
            ))}
            {lines.length === c.lines?.length &&
                c.also?.map((x, i) => (
                    <li key={`also-${i}`} className={row}>
                        <div className="min-w-0 flex-1 basis-24">
                            <p className="text-[16px] font-semibold wrap-anywhere text-gray-900">
                                {x.name}
                            </p>
                            <p className="text-[14px] text-gray-700">{t("chat.notStock")}</p>
                        </div>
                        {!!x.price && (
                            <p className="ml-auto text-[14px] text-gray-700">
                                {formatMoney(x.price)}
                            </p>
                        )}
                    </li>
                ))}
        </ul>
    );
}

/** Under the lines: what was left out, and the money. */
function SupplyMoney({ card: c }: { card: AssistantCard }) {
    const t = useT();
    const small = "text-[14px] wrap-anywhere text-gray-700";
    return (
        <div className="space-y-1">
            {!!c.leftOut?.length && (
                <p className={small}>
                    {t("chat.leftOut").replace("{names}", () => c.leftOut!.join(", "))}
                </p>
            )}
            {c.noPriceHere && <p className={small}>{t("chat.noPriceHere")}</p>}
            {!!c.amount && <Total amount={c.amount} />}
            {!!c.prices && (
                <p className="text-[14px] wrap-anywhere text-amber-800">
                    {t("chat.pricesAdd").replace("{amount}", formatMoney(c.prices))}
                </p>
            )}
            {c.paidFrom && (
                <p className={small}>{t("chat.paidFrom").replace("{name}", () => c.paidFrom!)}</p>
            )}
            {c.receipt && <p className={small}>{t("chat.withReceipt")}</p>}
        </div>
    );
}

/** What a change sets, one thing under another: its name, what it will be, and what it was. */
function ChangeRows({ card: c }: { card: AssistantCard }) {
    const t = useT();
    return (
        <dl>
            {c.rows?.map((r, i) => (
                <div key={i} className="border-b border-slate-100 py-2.5 last:border-b-0">
                    <dt className="text-[14px] wrap-anywhere text-gray-700">{r.label}</dt>
                    <dd className="text-[16px] font-semibold wrap-anywhere whitespace-pre-wrap text-gray-900">
                        {r.now}
                    </dd>
                    {r.was && (
                        <dd className="text-[14px] wrap-anywhere whitespace-pre-wrap text-gray-700">
                            {t("chat.rowBefore").replace("{was}", () => r.was!)}
                        </dd>
                    )}
                </div>
            ))}
        </dl>
    );
}

/** What else happens with it, to read before the button. */
function Warnings({ card: c }: { card: AssistantCard }) {
    if (!c.warn?.length) return null;
    return (
        <ul className="space-y-1.5 rounded-xl bg-amber-50 px-3 py-2.5 text-[15px] text-amber-900">
            {c.warn.map((w) => (
                <li key={w} className="wrap-anywhere">
                    {w}
                </li>
            ))}
        </ul>
    );
}

/** On a saved purchase without a price, for someone who may give one. Only the Office has the form. */
function AskPrice({ ids }: { ids: string[] }) {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const inOffice = useApp().id === "backoffice";
    return (
        <div className="space-y-2.5 rounded-xl border border-slate-200 bg-white p-3">
            <p className="text-[15px] wrap-anywhere text-gray-900">{t("chat.askPrice")}</p>
            {inOffice && (
                <button
                    type="button"
                    onClick={() => {
                        rememberPlace("assistant");
                        void navigate({
                            to: `/${slug}/supply/price`,
                            search: { entry: ids.join(",") } as never,
                        });
                    }}
                    className={`${BIG} bg-brand/10 text-brand`}
                >
                    {t("chat.addPrice")}
                </button>
            )}
        </div>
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
function SaveButton({
    card: c,
    onSave,
    className = BIG,
}: {
    card: AssistantCard;
    onSave: () => Promise<unknown>;
    className?: string;
}) {
    const t = useT();
    return (
        <ActionButton
            action={onSave}
            // Shown by the save itself.
            onError={() => {}}
            className={`${className} text-white ${c.action === "reject" || c.delete ? "bg-red-600" : "bg-brand"}`}
        >
            {t(c.delete ? "chat.delete" : BUTTON[c.action])}
        </ActionButton>
    );
}

/** A card that ended: one line. Too late or changed says so, and asks the question again. */
function Ended({
    card: c,
    end,
    by,
    onAskAgain,
}: {
    card: AssistantCard;
    end: CardEnd;
    /** Who saved it, where others read it too. */
    by?: string;
    onAskAgain?: () => void;
}) {
    const t = useT();
    const title = useTitle(c);
    if (end === "confirmed" && c.noPrice?.length)
        return (
            <div className="space-y-2">
                <Ended card={{ ...c, noPrice: undefined }} end={end} by={by} />
                <AskPrice ids={c.noPrice} />
            </div>
        );
    if (end === "confirmed" || end === "cancelled") {
        const Icon = end === "confirmed" ? Check : X;
        return (
            <p
                className={`flex items-start gap-2 rounded-xl px-3 py-2.5 text-[15px] font-semibold ${end === "confirmed" ? "bg-green-50 text-green-900" : "bg-slate-100 text-gray-700"}`}
            >
                <Icon size={18} strokeWidth={3} className="mt-0.5 shrink-0" />
                <span className="min-w-0 wrap-anywhere">
                    {end === "confirmed"
                        ? by
                            ? doneBy(t, c, by)
                            : done(t, c)
                        : t("chat.cancelledLine").replace("{what}", () => cancelled(t, c))}
                </span>
            </p>
        );
    }
    return (
        <div className="space-y-2.5 rounded-xl border border-slate-200 bg-white p-3">
            <p className="text-[16px] font-bold wrap-anywhere text-gray-900">{title}</p>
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

/** What a card is about, without its buttons; `all`: nothing is left for its own page. */
function CardBody({ id, card: c, all }: { id: string; card: AssistantCard; all?: boolean }) {
    const t = useT();
    const seeAll = useSeeAll(id);
    const people = c.people ?? [];
    const lines = c.lines ?? [];
    if (isSupply(c)) {
        const more = !all && lines.length > LINES;
        return (
            <>
                <SupplyLines card={c} lines={more ? lines.slice(0, LINES) : lines} />
                {more && (
                    <button
                        type="button"
                        onClick={seeAll}
                        className={`${BIG} bg-brand/10 text-brand`}
                    >
                        {t("chat.seeMore").replace("{n}", String(lines.length - LINES))}
                    </button>
                )}
                <SupplyMoney card={c} />
            </>
        );
    }
    if (c.action === "change")
        return (
            <>
                <ChangeRows card={c} />
                <Warnings card={c} />
            </>
        );
    if (c.action === "post")
        return (
            <>
                {c.thread && (
                    <p className="text-[14px] wrap-anywhere text-gray-700">
                        {t("chat.cardThread").replace("{text}", () => c.thread!)}
                    </p>
                )}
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
        );
    return (
        <>
            {!all && people.length > FEW ? (
                <p className="text-[16px] text-gray-900">
                    {t("chat.people").replace("{n}", String(people.length))}
                </p>
            ) : (
                <PeopleToDecide people={people} />
            )}
            {!!c.amount && <Total amount={c.amount} />}
        </>
    );
}

function useSeeAll(id: string) {
    const slug = useSlug();
    const navigate = useNavigate();
    return () => {
        rememberPlace("assistant");
        void navigate({ to: `/${slug}/chats/assistant/card/${id}` });
    };
}

const CARD = "space-y-3 rounded-xl border border-slate-200 bg-white p-3";

/**
 * A card in a thread in VIP (task 152): everyone sees it whole and how it ended; only whoever
 * tagged the Assistant has the buttons.
 */
export function SharedCard({
    id,
    card,
    mine,
    name,
}: {
    id: string;
    card: AssistantCard;
    mine: boolean;
    /** Who tagged it. */
    name: string;
}) {
    const t = useT();
    const { end } = useCard(id, card);
    const title = useTitle(card);
    const amount = useAmount();
    if (end === "confirmed")
        return (
            <div className="space-y-2">
                <Ended card={card} end={end} by={name} />
                {/* What is there now, for whoever reads it later. */}
                {isSupply(card) && card.action !== "cost" && (
                    <ul className="space-y-0.5 px-3 text-[15px] text-gray-900">
                        {card.lines?.map((l, i) => (
                            <li key={i} className="wrap-anywhere">
                                {l.name}: {amount(l.amount, l.unit)}
                            </li>
                        ))}
                    </ul>
                )}
            </div>
        );
    if (end) return <Ended card={card} end={end} />;
    if (mine) return <DecisionCard id={id} card={card} all />;
    return (
        <div className={CARD}>
            <p className="text-[17px] font-bold wrap-anywhere text-gray-900">{title}</p>
            <CardBody id={id} card={card} all />
            <p className="rounded-xl bg-slate-100 px-3 py-2.5 text-[15px] font-semibold wrap-anywhere text-gray-700">
                {t("chat.waitingFor").replace("{name}", () => name)}
            </p>
        </div>
    );
}

/** Longer than this and a short card would hide part of what it saves, so it shows whole. */
const SHORT_MAX = 80;

/**
 * A card on one line, for one of several: everything it saves, or nothing. One that warns, deletes or
 * decides about pay is always read whole.
 */
function useOneLine(c: AssistantCard): string {
    const t = useT();
    const amount = useAmount();
    if (c.action === "change") {
        if (c.delete || c.warn?.length) return "";
        return (c.rows ?? []).map((r) => (r.was ? `${r.was} → ${r.now}` : r.now)).join(" · ");
    }
    if (c.action === "post")
        return [
            c.text,
            c.thread && t("chat.cardThread").replace("{text}", () => c.thread!),
            !!c.tagged?.length &&
                t("chat.cardTagged").replace("{names}", () => c.tagged!.join(", ")),
            c.screen && t("chat.cardScreen").replace("{name}", () => c.screen!),
        ]
            .filter(Boolean)
            .join(" · ");
    const [line, more] = c.lines ?? [];
    if (!isSupply(c) || !line || more || line.said || line.same || line.countedOn || line.new)
        return "";
    if (c.also?.length || c.leftOut?.length || c.noPriceHere || c.prices) return "";
    return [
        line.name,
        amount(line.amount, line.unit),
        c.amount && formatMoney(c.amount),
        c.paidFrom,
    ]
        .filter(Boolean)
        .join(" · ");
}

export function DecisionCard({
    id,
    card: c,
    onAskAgain,
    all,
    short,
}: {
    id: string;
    card: AssistantCard;
    /** Absent while it can't be asked. */
    onAskAgain?: () => void;
    /** Everyone and every line on the card itself. */
    all?: boolean;
    /** One of several: one line, and a tap opens it. */
    short?: boolean;
}) {
    const t = useT();
    const { end, decide } = useCard(id, c);
    const title = useTitle(c);
    const seeAll = useSeeAll(id);
    const line = useOneLine(c);
    const [open, setOpen] = useState(false);
    if (end) return <Ended card={c} end={end} onAskAgain={onAskAgain} />;
    if (short && line && line.length <= SHORT_MAX && !open)
        return (
            <div className="flex items-center gap-2 rounded-xl border border-slate-200 bg-white p-2 pl-3">
                <button
                    type="button"
                    aria-expanded={false}
                    onClick={() => setOpen(true)}
                    className="min-w-0 flex-1 py-1 text-left active:opacity-70"
                >
                    <span className="flex items-center gap-1 text-[14px] text-gray-700">
                        <span className="min-w-0 wrap-anywhere">{title}</span>
                        <ChevronDown size={16} strokeWidth={2.5} className="shrink-0" />
                    </span>
                    <span className="block text-[16px] font-semibold wrap-anywhere text-gray-900">
                        {line}
                    </span>
                </button>
                <SaveButton
                    card={c}
                    onSave={() => decide.mutateAsync({ save: true })}
                    className="min-w-20 shrink-0 rounded-xl px-3 py-3 text-[16px] font-semibold active:opacity-80"
                />
            </div>
        );
    const many = !all && (c.people?.length ?? 0) > FEW;
    return (
        <div className={CARD}>
            <p className="text-[17px] font-bold wrap-anywhere text-gray-900">{title}</p>
            <CardBody id={id} card={c} all={all} />
            <div className="space-y-2">
                {many ? (
                    <button type="button" onClick={seeAll} className={`${BIG} bg-brand text-white`}>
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

/** Everyone, or every item, on a long card: the total and the button stay at the bottom. */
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
    const router = useRouter();
    const { end, decide } = useCard(id, c, () => router.history.back());
    const title = useTitle(c);
    return (
        <div className="chat space-y-3">
            {end ? (
                <Ended card={c} end={end} />
            ) : (
                <p className="px-1 text-xl font-bold wrap-anywhere text-gray-900">{title}</p>
            )}
            <div className="rounded-2xl bg-white px-4 py-1">
                {isSupply(c) ? (
                    <SupplyLines card={c} lines={c.lines ?? []} />
                ) : (
                    <PeopleToDecide people={c.people ?? []} />
                )}
            </div>
            {!end && (
                <FooterSlot>
                    <div className="chat space-y-2.5 px-4 py-3">
                        {isSupply(c) ? <SupplyMoney card={c} /> : <Total amount={c.amount ?? 0} />}
                        <SaveButton card={c} onSave={() => decide.mutateAsync({ save: true })} />
                    </div>
                </FooterSlot>
            )}
        </div>
    );
}
