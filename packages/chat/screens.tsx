import { formatCalendarDay, formatCount, formatMoney, localDate, weeks } from "@tea-pos/format";
import type { MessageKey } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useApp } from "@tea-pos/shell/AppContext";
import { useAppUpdate } from "@tea-pos/shell/AppUpdate";
import { APP_TAG } from "@tea-pos/api-client/status";
import { toast } from "@tea-pos/ui/toast";
import { useSlug } from "@tea-pos/shell/tenant";
import { Avatar } from "@tea-pos/ui/Avatar";
import { Sheet, SheetMenu } from "@tea-pos/ui/Sheet";
import { isNight, weatherOf } from "@tea-pos/ui/weather";
import { useQueryClient } from "@tanstack/react-query";
import { useNavigate } from "@tanstack/react-router";
import {
    BellOff,
    ChevronRight,
    ClipboardCheck,
    CloudRain,
    Download,
    EllipsisVertical,
    ExternalLink,
    ListChecks,
    Package,
    ReceiptText,
    Scale,
    RefreshCw,
    Sparkles,
    Store,
    Sun,
    Wallet,
    type LucideIcon,
} from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";

import { period } from "./events";
import type { ChatLink } from "./links";
import { linkTo } from "./links";
import { Photos } from "./photos";
import { refreshThreads } from "./queries";

// A shared screen in chat is the screen itself, in short (task 078, owner: "a copy of the real
// screen"): the same layout and words as its page, live, as wide as the chat, and an Open button
// at its bottom. Each kind draws from the shape Go fills for it; a new kind is a component here.

type Person = NonNullable<ChatLink["day"]>["sellers"][number];

/** The full-width frame every screen in chat sits in, with its Open button. */
/** What every card says at its top (task 079, as Jira's card): the kind's icon, a title, a line. */
type Head = { icon: LucideIcon; title: string; line: string; status?: string };

function Frame({
    head,
    children,
    open,
    openLabel,
    below,
}: {
    head: Head;
    children: ReactNode;
    open: (() => void) | null;
    openLabel: MessageKey;
    /** Under the Open button: What's new's Update the app, a payslip's receipt (task 084). */
    below?: ReactNode;
}) {
    const t = useT();
    const queryClient = useQueryClient();
    const [menu, setMenu] = useState(false);
    const Icon = head.icon;
    return (
        <div className="w-full space-y-2">
            <div className="w-full overflow-hidden rounded-xl border border-slate-200 bg-white">
                <div
                    className={`flex items-start gap-2.5 px-3 py-2.5 ${children ? "border-b border-slate-100" : ""}`}
                >
                    <span className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-brand/10 text-brand">
                        <Icon size={20} />
                    </span>
                    <span className="min-w-0 flex-1">
                        <span className="flex items-start gap-2.5">
                            <span className="min-w-0 flex-1 break-words text-[16px] font-bold leading-5 text-gray-900">
                                {head.title}
                            </span>
                            {head.status && <Status status={head.status} />}
                        </span>
                        <span className="block text-[13px] leading-5 wrap-anywhere text-gray-600">
                            {head.line}
                        </span>
                    </span>
                    <button
                        type="button"
                        aria-label={t("chat.cardMenu")}
                        onClick={(e) => {
                            e.stopPropagation();
                            setMenu(true);
                        }}
                        className="-mr-1 shrink-0 rounded-lg p-1 text-gray-600 active:bg-slate-100"
                    >
                        <EllipsisVertical size={20} />
                    </button>
                </div>
                {children && <div className="space-y-3 p-3">{children}</div>}
            </div>
            {open && (
                <button
                    type="button"
                    onClick={(e) => {
                        e.stopPropagation();
                        open();
                    }}
                    className="flex w-full items-center justify-center rounded-xl bg-brand py-2.5 text-[15px] font-semibold text-white active:opacity-80"
                >
                    {t(openLabel)}
                </button>
            )}
            {below}
            <Sheet open={menu} onClose={() => setMenu(false)} title={head.title}>
                <div className="chat space-y-3 pb-2">
                    <p className="text-[15px] text-gray-600">{head.line}</p>
                    <SheetMenu
                        rows={[
                            {
                                icon: RefreshCw,
                                label: t("chat.refresh"),
                                onClick: () => {
                                    refreshThreads(queryClient);
                                    setMenu(false);
                                },
                            },
                            open && {
                                icon: ExternalLink,
                                label: t(openLabel),
                                onClick: () => {
                                    setMenu(false);
                                    open();
                                },
                            },
                        ]}
                    />
                </div>
            </Sheet>
        </div>
    );
}

/** Number boxes side by side; one that would be cut short goes to the next line instead. */
const TILES = "flex flex-wrap gap-1.5 *:grow";
const HALF = "basis-[calc(50%-0.25rem)]";

const Tile = ({
    label,
    value,
    tone,
    half,
}: {
    label: string;
    value: string;
    tone: string;
    half?: boolean;
}) => (
    <div className={`rounded-xl px-3 py-2 whitespace-nowrap ${half ? HALF : ""} ${tone}`}>
        <p className="text-xs font-medium">{label}</p>
        <p className="text-[17px] font-bold">{value}</p>
    </div>
);

const STATUS: Record<string, [MessageKey, string]> = {
    paid: ["chat.paid", "bg-green-100 text-green-800"],
    pending: ["chat.pending", "bg-amber-100 text-amber-800"],
    skipped: ["chat.skipped", "bg-slate-100 text-gray-700"],
    open: ["chat.dayOpen", "bg-amber-100 text-amber-800"],
    closed: ["chat.dayClosed", "bg-slate-100 text-gray-700"],
    over: ["chat.weatherDone", "bg-slate-100 text-gray-700"],
};

function Status({ status }: { status: string }) {
    const t = useT();
    const s = STATUS[status];
    if (!s) return null;
    return (
        <span className={`shrink-0 rounded-sm px-1.5 text-[12px] font-semibold leading-5 ${s[1]}`}>
            {t(s[0])}
        </span>
    );
}

function People({
    people,
    value,
    more,
    onOpen,
}: {
    people: Person[];
    value: (p: Person) => string;
    more?: number;
    /** Each person opens their own screen (a pay period's: their payslip, task 108). */
    onOpen?: (userId: string) => void;
}) {
    const t = useT();
    return (
        <div>
            {people.map((p, i) => {
                const go = onOpen && p.userId ? () => onOpen(p.userId!) : undefined;
                const Row = go ? "button" : "div";
                return (
                    <Row
                        key={i}
                        {...(go && {
                            type: "button" as const,
                            onClick: (e: { stopPropagation(): void }) => {
                                e.stopPropagation();
                                go();
                            },
                        })}
                        className={`flex w-full items-center gap-2.5 border-b border-slate-100 py-2 text-left last:border-b-0 ${go ? "active:opacity-60" : ""}`}
                    >
                        <Avatar url={p.avatar} size={28} />
                        {/* On a small phone the amount goes under the name, not over it. */}
                        <span className="flex min-w-0 flex-1 flex-wrap items-center gap-x-2.5 text-[15px] text-gray-900">
                            <span className="min-w-0 grow basis-24 break-words">{p.name}</span>
                            <span className="shrink-0 font-semibold">{value(p)}</span>
                        </span>
                        {p.status && <Status status={p.status} />}
                        {go && <ChevronRight size={18} className="shrink-0 text-gray-600" />}
                    </Row>
                );
            })}
            {!!more && (
                <p className="pt-1.5 text-[13px] text-gray-600">
                    {t("chat.andMore").replace("{n}", String(more))}
                </p>
            )}
        </div>
    );
}

function Line({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="flex items-baseline justify-between gap-3">
            <span className="text-[15px] text-gray-700">{label}</span>
            <span className="whitespace-nowrap text-[15px] font-semibold text-gray-900">
                {children}
            </span>
        </div>
    );
}

/** A store's day in short: the money, the cash, who sold. The rest is on its page. */
function DayScreen({ d }: { d: NonNullable<ChatLink["day"]> }) {
    const t = useT();
    const off = (d.counted ?? d.expected) - d.expected;
    return (
        <div className="-my-2.5 divide-y divide-slate-200">
            <div className="space-y-1.5 py-2.5">
                <Line label={t("chat.sales")}>{formatMoney(d.sales)}</Line>
                <Line label={t("chat.expenses")}>{formatMoney(d.expenses)}</Line>
            </div>
            <div className="space-y-1.5 py-2.5">
                <Line label={t("chat.expected")}>{formatMoney(d.expected)}</Line>
                {d.counted !== undefined && d.counted !== null && (
                    <>
                        <Line label={t("chat.counted")}>{formatMoney(d.counted)}</Line>
                        {off !== 0 && (
                            <Line label={t("chat.difference")}>
                                <span className={off < 0 ? "text-red-700" : "text-green-700"}>
                                    {off < 0 ? "−" : "+"}
                                    {formatMoney(Math.abs(off))}
                                </span>
                            </Line>
                        )}
                    </>
                )}
            </div>
            {d.sellers.length > 0 && (
                <div className="py-1">
                    <People
                        people={d.sellers}
                        value={(p) => t("chat.cups").replace("{n}", formatCount(p.value))}
                    />
                </div>
            )}
        </div>
    );
}

/** A pay period, as the Pay tab at that week. */
function PeriodScreen({
    p,
    onOpen,
}: {
    p: NonNullable<ChatLink["period"]>;
    onOpen?: (userId: string) => void;
}) {
    const t = useT();
    // Everyone paid: no "To pay Rp 0", the paid total alone (owner, 2026-12-10).
    const done = p.toPay === 0 && p.toReview === 0 && p.paid > 0;
    return (
        <>
            <div className={TILES}>
                {!done && (
                    <Tile
                        half
                        label={t("chat.toPay")}
                        value={formatMoney(p.toPay)}
                        tone="bg-amber-50 text-amber-900"
                    />
                )}
                <Tile
                    half
                    label={t("chat.paidTotal")}
                    value={formatMoney(p.paid)}
                    tone="bg-green-50 text-green-900"
                />
            </div>
            {p.toReview > 0 && (
                <p className="text-[13px] font-medium text-red-700">
                    {t("chat.toReview").replace("{n}", String(p.toReview))}
                </p>
            )}
            <People
                people={p.people}
                value={(x) => formatMoney(x.value)}
                more={p.more}
                onOpen={onOpen}
            />
        </>
    );
}

/** A payslip, as its top, in one row; who paid and when under it. */
function PayslipScreen({ s }: { s: NonNullable<ChatLink["payslip"]> }) {
    const t = useT();
    const locale = useLocale();
    return (
        <>
            <div className={TILES}>
                <div className={`${TILES} ${HALF}`}>
                    <Tile
                        label={t("chat.orders")}
                        value={formatCount(s.orders)}
                        tone="bg-violet-50 text-violet-900"
                    />
                    <Tile
                        label={t("chat.cupsLabel")}
                        value={formatCount(s.cups)}
                        tone="bg-orange-50 text-orange-900"
                    />
                </div>
                <Tile
                    half
                    label={t("chat.totalPay")}
                    value={formatMoney(s.total)}
                    tone="bg-green-50 text-green-900"
                />
            </div>
            {s.paidAt && (
                <p className="text-[13px] text-gray-900">
                    {t("chat.paidOn")
                        .replace("{date}", formatCalendarDay(localDate(s.paidAt), locale, "short"))
                        .replace("{name}", s.paidBy || "—")}
                </p>
            )}
        </>
    );
}

/** A release, as its What's new card: this app's lines, as bullet points. */
function ReleaseScreen({ link }: { link: ChatLink }) {
    const locale = useLocale();
    const { id: app } = useApp();
    const note = link.notes?.find((n) => n.apps.includes(app)) ?? link.notes?.[0];
    const lines = note?.lines[locale] ?? note?.lines.en ?? [];
    return (
        <>
            {lines.length > 0 && (
                <ul className="list-disc space-y-1 pl-5 text-[15px] text-gray-800">
                    {lines.map((l) => (
                        <li key={l}>{l}</li>
                    ))}
                </ul>
            )}
        </>
    );
}

/** Whether a link has a screen to draw for this reader (else the message line, or a chip). */
export const hasScreen = (link: ChatLink) =>
    !!(
        link.day ||
        link.period ||
        link.payslip ||
        link.waiting ||
        (link.kind === "whats_new" && link.notes?.length) ||
        (["supply", "permissions", "balance_check"].includes(link.kind) && link.open)
    );

const OPEN: Partial<Record<ChatLink["kind"], MessageKey>> = {
    day: "chat.openDay",
    pay_period: "chat.openPeriod",
    payout: "chat.openPayslip",
    whats_new: "chat.openWhatsNew",
    waiting: "chat.openPay",
    supply: "chat.openSupply",
    permissions: "chat.openPermissions",
    balance_check: "chat.openBalance",
};

/**
 * A message's shared screen, full width: the screen itself when the reader may see it; null when
 * there is nothing to draw (the message line says enough).
 */
export function ScreenCard({ link }: { link: ChatLink }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const navigate = useNavigate();
    const { id: app } = useApp();
    const where = linkTo(link, slug, app);
    const open = where
        ? () =>
              void navigate({
                  to: where,
                  search: (link.kind === "whats_new" ? { v: link.id } : {}) as never,
              })
        : null;
    const check = link.kind === "supply" && link.id === "check";
    let body: ReactNode = null;
    let head: Head | null = null;
    if (link.day) {
        const d = link.day;
        head = {
            icon: Store,
            title: d.store,
            line: `${t("chat.linkDay")} · ${formatCalendarDay(d.date, locale, "short")}`,
            status: d.closed ? "closed" : "open",
        };
        body = <DayScreen d={d} />;
    } else if (link.period) {
        const p = link.period;
        head = {
            icon: Wallet,
            title: weeks(p.start, p.end, t("chat.week")),
            line: `${t("chat.linkPayPeriod")} · ${period(p.start, p.end, locale)}`,
        };
        body = (
            <PeriodScreen
                p={p}
                onOpen={
                    where
                        ? (userId) =>
                              void navigate({ to: `/${slug}/pay/${p.start}/${userId}` as never })
                        : undefined
                }
            />
        );
    } else if (link.payslip) {
        const s = link.payslip;
        head = {
            icon: ReceiptText,
            title: s.person,
            line: `${t("chat.linkPayout")} · ${period(s.start, s.end, locale)}`,
            status: s.status,
        };
        body = <PayslipScreen s={s} />;
    } else if (link.waiting) {
        const w = link.waiting;
        head = {
            icon: ClipboardCheck,
            title: t("chat.linkWaiting"),
            line: `${t("chat.waitingCount").replace("{n}", String(w.count))} · ${formatMoney(w.amount)}`,
        };
        if (w.people.length > 0)
            body = <People people={w.people} value={(x) => formatMoney(x.value)} more={w.more} />;
    } else if (link.kind === "whats_new" && link.notes?.length) {
        head = { icon: Sparkles, title: link.id, line: t("chat.linkWhatsNew") };
        body = <ReleaseScreen link={link} />;
    } else if (link.kind === "supply") {
        head = check
            ? { icon: ListChecks, title: t("chat.stockCheck"), line: t("chat.stockCheckLine") }
            : { icon: Package, title: t("chat.linkSupply"), line: t("chat.supplyLine") };
    } else if (link.kind === "balance_check") {
        head = { icon: Scale, title: t("chat.linkBalance"), line: t("chat.balanceLine") };
    } else if (link.kind === "permissions") {
        head = {
            icon: BellOff,
            title: t("chat.linkPermissions"),
            line: t("chat.permissionsLine"),
        };
    }
    if (!head) return null;
    return (
        <Frame
            head={head}
            open={open}
            openLabel={check ? "chat.openStockCheck" : (OPEN[link.kind] ?? "chat.openDay")}
            below={
                link.kind === "whats_new" ? (
                    <UpdateButton version={link.id} />
                ) : link.payslip?.receipt ? (
                    <Photos
                        photos={[
                            {
                                url: link.payslip.receipt,
                                previewUrl: link.payslip.receipt,
                                width: 0,
                                height: 0,
                            },
                        ]}
                        title={`${t("chat.receipt")} · ${link.payslip.person}`}
                        square
                    />
                ) : undefined
            }
        >
            {body}
        </Frame>
    );
}

type Hour = { hour: number; code: number; chance: number; temp: number };

/** Rain's proof (task 078): the coming hours, as the weather sheet draws them. */
/**
 * The coming hours, as the weather sheet draws them. Today's card (task 081) has its date; the
 * chance of rain is each hour's main number (no temperature: in the tropics it hardly changes).
 */
export function RainCard({
    hours,
    now,
    summary,
    over,
    recap,
}: {
    hours: Hour[];
    /** The hour it was read at (task 085): the hours before it are dimmed. None: the first is now. */
    now?: number;
    summary?: string;
    /** A day that is over: Done, and one row of when it rained (task 102); no hours. */
    over?: boolean;
    recap?: { text: string; rained: boolean };
}) {
    const t = useT();
    if (!hours.length && !over) return null;
    return (
        <Frame
            head={{
                icon: CloudRain,
                title: t(summary && !over ? "chat.weatherToday" : "chat.weather"),
                // Today's card (task 082): its rain under the title; the date is in its message.
                line: over ? t("chat.weatherOver") : (summary ?? t("chat.nextHours")),
                status: over ? "over" : undefined,
            }}
            open={null}
            openLabel="chat.openDay"
        >
            {over ? (
                // A card from before task 083 kept no rain: its title says it all, no body.
                recap && (
                    <div className="flex items-center gap-2 rounded-xl bg-gray-50 py-2 pr-3 pl-2.5 text-[15px]">
                        {recap.rained ? (
                            <CloudRain size={22} className="text-blue-700" />
                        ) : (
                            <Sun size={22} className="text-amber-600" />
                        )}
                        <span className="font-medium text-gray-700">{recap.text}</span>
                    </div>
                )
            ) : (
                <div className="space-y-1">
                    {hours.map((h, i) => {
                        const w = weatherOf(h.code, isNight(h.hour));
                        const isNow = now === undefined ? i === 0 : h.hour === now;
                        const past = now !== undefined && h.hour < now;
                        return (
                            <div
                                key={h.hour}
                                className={`flex items-center justify-between rounded-xl py-2 pr-3 pl-2.5 text-[15px] ${isNow ? "bg-blue-50" : "bg-gray-50"} ${past ? "opacity-50" : ""}`}
                            >
                                {/* One size for the time, the weather and its chance (task 082). */}
                                <span
                                    className={`w-16 font-semibold ${isNow ? "text-blue-700" : "text-gray-900"}`}
                                >
                                    {isNow
                                        ? t("chat.now")
                                        : `${String(h.hour).padStart(2, "0")}:00`}
                                </span>
                                <span className="flex flex-1 items-center gap-2">
                                    <w.icon size={26} className="text-gray-900" />
                                    <span className="font-medium text-gray-700">
                                        {t(`weather.${w.key}` as MessageKey)}
                                    </span>
                                </span>
                                {/* Dark blue, as older eyes read it (the cyan was under 2:1). */}
                                {h.chance > 0 && (
                                    <span className="font-bold tabular-nums text-blue-700">
                                        {Math.round(h.chance)}%
                                    </span>
                                )}
                            </div>
                        );
                    })}
                </div>
            )}
        </Frame>
    );
}

/** Whether a What's new card has asked for the served build yet (this page load). */
let peeked = false;

/**
 * What's new's second button (task 084): loads the new build at once, as the header's update does.
 * Only on the message of the release the server has now (version.json), and only while this
 * phone is on an older one and has not downloaded it yet (owner, task 085).
 */
function UpdateButton({ version }: { version: string }) {
    const t = useT();
    const update = useAppUpdate();
    const { served, peek } = update;
    useEffect(() => {
        // Once for every card on screen: several What's new cards ask a single time.
        if (served === undefined && !peeked) {
            peeked = true;
            peek();
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps -- once, as the card shows
    }, []);
    const servedRelease = served?.split("@")[1]?.split("+")[0];
    if (
        servedRelease !== version ||
        !older(APP_TAG.split("@")[1]?.split("+")[0] ?? "", version) ||
        update.phase === "ready"
    )
        return null;
    return (
        <button
            type="button"
            disabled={update.phase === "downloading"}
            onClick={async (e) => {
                e.stopPropagation();
                const r = await update.checkNow();
                if (r === "latest") toast(t("more.updateIsLatest"), { kind: "success" });
                else if (r === "offline") toast(t("more.updateOffline"), { kind: "error" });
            }}
            // Red, as More's Update now (task 085).
            className="flex w-full items-center justify-center gap-2 rounded-xl bg-red-500 py-2.5 text-[15px] font-semibold text-white active:opacity-80 disabled:opacity-60"
        >
            <Download size={18} strokeWidth={2.5} />
            {update.phase === "downloading" ? t("shell.updateDownloading") : t("chat.updateApp")}
        </button>
    );
}

/** A release before `than` (2026.12.2 before 2026.12.10); a build that is no release (staging, dev) is. */
function older(mine: string, than: string): boolean {
    const a = mine.split(".").map(Number);
    const b = than.split(".").map(Number);
    if (a.length !== 3 || a.some(Number.isNaN)) return true;
    for (let i = 0; i < 3; i++) if (a[i] !== b[i]) return a[i]! < b[i]!;
    return false;
}
