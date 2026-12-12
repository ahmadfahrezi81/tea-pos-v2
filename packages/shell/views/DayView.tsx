import { $api, type components } from "@tea-pos/api-client";
import { STALE } from "@tea-pos/api-client/query";
import { formatCalendarDay, formatDateTime, formatMoney, localDate } from "@tea-pos/format";
import type { MessageKey } from "@tea-pos/i18n";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { Badge } from "@tea-pos/ui/Badge";
import { ImagePreview } from "@tea-pos/ui/ImagePreview";
import { Picture } from "@tea-pos/ui/Picture";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Link } from "@tanstack/react-router";
import { ChevronRight, ImageOff, Pencil, Plus } from "lucide-react";
import { useState, type ReactNode } from "react";

import { DayPeople } from "./DayActivity";
import { useSlug } from "../session/tenant";

type Photo = components["schemas"]["DayPhoto"];

// The closing photos, in the old app's order.
const CLOSING = [
    "closing:ice",
    "closing:syrup",
    "closing:bags",
    "closing:cups",
    "closing:tea",
] as const;

/** A day from the address: the screen both apps open from their day's menu. */
export function DayDetail({ id, fix }: { id: string; fix?: string }) {
    const t = useT();
    const tenant = useSlug();
    const { data: day, error } = $api.useQuery(
        "get",
        "/tenants/{tenant}/days/{id}",
        { params: { path: { tenant, id } } },
        { enabled: !!tenant && !!id, staleTime: STALE.COLD },
    );
    if (error)
        return (
            <p className="bg-white rounded-2xl p-4 text-sm text-gray-600">
                {t("errors.day_not_found")}
            </p>
        );
    if (!day)
        return (
            <div className="space-y-4">
                {[160, 320, 120].map((h) => (
                    <div key={h} className="bg-white rounded-2xl" style={{ height: h }} />
                ))}
            </div>
        );
    return <DayView day={day} fix={fix} />;
}

/**
 * One store's day, as the old seller app's Details: cash (its expenses inside), who worked, notes,
 * photos, products. Both apps show it, and closing a day too: `counting` (the cash count) goes
 * first, `children` at the foot, the rest the same everywhere. `fix`, the day's address for an
 * admin: a pencil on the opening balance and the counted cash, each expense opens, + Expense (task 106).
 */
export function DayView({
    day,
    counting,
    fix: address,
    children,
}: {
    day: components["schemas"]["DayDetail"];
    counting?: ReactNode;
    fix?: string;
    children?: ReactNode;
}) {
    const t = useT();
    const fix = address && day.date >= fixFrom() ? address : undefined;
    const locale = useLocale();
    const row = (label: string, value: string) => (
        <div className="flex justify-between gap-3">
            <span className="text-gray-500">{label}</span>
            <span className="font-medium text-gray-800 text-right">{value}</span>
        </div>
    );
    const opening = day.photos.find((p) => p.type === "opening");
    const closing = CLOSING.map((type) => day.photos.find((p) => p.type === type)).filter(
        (p): p is Photo => !!p,
    );

    return (
        <div className="space-y-4">
            <div className="bg-white rounded-2xl p-4 space-y-3">
                <div className="flex items-start justify-between gap-2">
                    <h3 className="font-bold text-xl text-gray-800 leading-tight">
                        {formatCalendarDay(day.date, locale, "long")}
                    </h3>
                    <Badge>
                        {t(day.closedAt ? "analytics.statusClosed" : "analytics.statusOpen")}
                    </Badge>
                </div>
                <div className="text-sm space-y-1.5">
                    {row(t("daily.store"), day.storeName)}
                    {day.openedBy && row(t("daily.openedBy"), day.openedBy)}
                    {day.closedAt && day.closedBy && row(t("daily.closedBy"), day.closedBy)}
                    {day.openedAt && row(t("daily.openedAt"), formatDateTime(day.openedAt, locale))}
                    {day.closedAt && row(t("daily.closedAt"), formatDateTime(day.closedAt, locale))}
                </div>
            </div>

            {counting}

            <div className="bg-white rounded-2xl p-3 space-y-2">
                <h4 className="text-sm font-semibold text-gray-800">{t("daily.cashSummary")}</h4>
                <Tile
                    label={t("analytics.openingBalance")}
                    value={formatMoney(day.openingBalance)}
                    tone="bg-blue-100 text-blue-900"
                    edit={fix && `${fix}/opening`}
                />
                <div className="grid grid-cols-4 gap-2">
                    <Tile
                        label={`+ ${t("analytics.totalSales")}`}
                        value={formatMoney(day.sales)}
                        tone="bg-green-100 text-green-900"
                        className="col-span-2"
                    />
                    <Tile
                        label={t("analytics.orders")}
                        value={String(day.orders)}
                        tone="bg-violet-100 text-violet-900"
                    />
                    <Tile
                        label={t("analytics.cups")}
                        value={String(day.cups)}
                        tone="bg-orange-100 text-orange-900"
                    />
                </div>
                <Tile
                    label={`${t("analytics.openingBalance")} + ${t("analytics.totalSales")}`}
                    value={formatMoney(day.openingBalance + day.sales)}
                    tone="bg-blue-100 text-blue-900"
                />
                <hr className="border-gray-200" />
                <Tile
                    label={`− ${t("daily.expenses")}`}
                    value={formatMoney(day.expenses)}
                    tone="bg-red-100 text-red-900"
                >
                    {day.expenseItems.length > 0 && (
                        <div className="mt-1.5 rounded-lg bg-white/50 px-2 py-1.5 space-y-0.5">
                            {day.expenseItems.map((e) => {
                                const line = (
                                    <>
                                        <span className="text-red-800 truncate flex-1">
                                            {e.type}
                                        </span>
                                        <span className="font-semibold text-red-800 shrink-0">
                                            {formatMoney(e.amount)}
                                        </span>
                                    </>
                                );
                                return fix ? (
                                    <Link
                                        key={e.id}
                                        to={`${fix}/expense` as never}
                                        search={{ id: e.id } as never}
                                        className="flex items-center gap-3 text-sm min-h-10 active:opacity-60"
                                    >
                                        {line}
                                        <ChevronRight size={16} className="text-red-800 shrink-0" />
                                    </Link>
                                ) : (
                                    <div key={e.id} className="flex justify-between gap-3 text-sm">
                                        {line}
                                    </div>
                                );
                            })}
                        </div>
                    )}
                    {fix && (
                        <Link
                            to={`${fix}/expense` as never}
                            className="mt-1.5 flex min-h-10 items-center justify-center gap-1.5 rounded-lg bg-white/60 text-sm font-semibold text-red-900 active:opacity-60"
                        >
                            <Plus size={16} strokeWidth={2.5} />
                            {t("fix.addExpense")}
                        </Link>
                    )}
                </Tile>
                <hr className="border-gray-200 my-2" />
                <div className="grid grid-cols-2 gap-2">
                    <Tile
                        label={t("analytics.expectedCash")}
                        value={formatMoney(day.expectedCash)}
                        tone="bg-purple-100 text-purple-900"
                    />
                    <Tile
                        label={t("analytics.actualCash")}
                        value={day.actualCash === null ? "—" : formatMoney(day.actualCash)}
                        tone="bg-amber-100 text-amber-900"
                        edit={fix && day.closedAt ? `${fix}/counted` : undefined}
                    />
                </div>
                {day.variance !== null && (
                    <Tile
                        label={t("analytics.variance")}
                        value={`${day.variance >= 0 ? "+" : ""}${formatMoney(day.variance)}`}
                        tone={
                            day.variance >= 0
                                ? "bg-green-100 text-green-900"
                                : "bg-red-100 text-red-900"
                        }
                    />
                )}
            </div>

            <Section title={t("daily.whoWorked")}>
                <DayPeople id={day.id} sellers={day.sellers} />
            </Section>

            {day.notes && (
                <Section title={t("analytics.notes")}>
                    <p className="text-sm text-gray-700 bg-slate-100 p-2.5 rounded-xl">
                        {day.notes}
                    </p>
                </Section>
            )}

            {(opening || closing.length > 0) && (
                <Section title={t("daily.photos")}>
                    {opening && (
                        <PhotoGroup title={t("daily.photoOpening")}>
                            <PhotoTile photo={opening} label={t("daily.photoOpening")} />
                        </PhotoGroup>
                    )}
                    {closing.length > 0 && (
                        <PhotoGroup title={t("daily.photoClosing")}>
                            {closing.map((p) => (
                                <PhotoTile
                                    key={p.type}
                                    photo={p}
                                    label={t(`store.photo.${p.type.slice(8)}` as MessageKey)}
                                />
                            ))}
                        </PhotoGroup>
                    )}
                </Section>
            )}

            <Section title={t("daily.breakdown")}>
                {day.products.length === 0 ? (
                    <p className="text-sm text-gray-400 text-center py-4">
                        {t("daily.noBreakdown")}
                    </p>
                ) : (
                    <div className="grid grid-cols-3 gap-1.5">
                        {day.products.map((p) => (
                            <div key={p.name} className="bg-slate-100 px-2 py-1.5 rounded-xl">
                                <p className="font-semibold text-gray-800 text-xs truncate">
                                    {p.name || t("common.unknown")}
                                </p>
                                <p className="font-bold text-gray-800 text-sm">
                                    {p.quantity}{" "}
                                    {t(p.quantity === 1 ? "analytics.cup" : "analytics.cups")}
                                </p>
                                <p className="text-xs text-gray-500 truncate">
                                    {formatMoney(p.revenue)}
                                </p>
                            </div>
                        ))}
                    </div>
                )}
            </Section>
            {children}
        </div>
    );
}

/** The first day a fix reaches: 3 months back, as Go's fixMonths. */
function fixFrom() {
    const d = new Date();
    d.setMonth(d.getMonth() - 3);
    return localDate(d);
}

function Tile({
    label,
    value,
    tone,
    className = "",
    edit,
    children,
}: {
    label: string;
    value: string;
    tone: string;
    className?: string;
    /** Where its pencil goes: the page that fixes it. */
    edit?: string | false;
    children?: ReactNode;
}) {
    const t = useT();
    const [bg, text] = tone.split(" ");
    return (
        <div className={`${bg} p-2 rounded-lg ${className}`}>
            <div className="flex items-start justify-between gap-2">
                <div className="min-w-0">
                    <p className="text-xs font-semibold text-gray-700">{label}</p>
                    <p className={`text-xl font-bold ${text}`}>{value}</p>
                </div>
                {edit && (
                    <Link
                        to={edit}
                        aria-label={`${t("fix.edit")}: ${label}`}
                        className={`flex size-10 shrink-0 items-center justify-center rounded-lg bg-white/60 active:opacity-60 ${text}`}
                    >
                        <Pencil size={18} strokeWidth={2.5} />
                    </Link>
                )}
            </div>
            {children}
        </div>
    );
}

function Section({ title, children }: { title: string; children: ReactNode }) {
    return (
        <div className="bg-white rounded-2xl p-3 space-y-2">
            <h4 className="text-sm font-semibold text-gray-800">{title}</h4>
            {children}
        </div>
    );
}

function PhotoGroup({ title, children }: { title: string; children: ReactNode }) {
    return (
        <div className="space-y-1.5 pb-2">
            <SectionLabel inset={false}>{title}</SectionLabel>
            <div className="grid grid-cols-2 gap-2">{children}</div>
        </div>
    );
}

/** A day photo; a tap opens it full screen. Its address is signed for a few minutes. */
export function PhotoTile({ photo, label }: { photo: Photo; label: string }) {
    const [open, setOpen] = useState(false);
    return (
        <div className="bg-slate-50 rounded-xl overflow-hidden">
            <button
                onClick={() => photo.url && setOpen(true)}
                className="block w-full aspect-square bg-gray-100"
            >
                {photo.url ? (
                    <Picture src={photo.url} alt={label} className="size-full" />
                ) : (
                    <ImageOff className="m-auto text-gray-400" />
                )}
            </button>
            <div className="p-2">
                <p className="text-xs font-semibold text-gray-800">{label}</p>
                {photo.quantity && (
                    <p className="text-xs text-gray-500">
                        {photo.quantity.value} {photo.quantity.unit}
                    </p>
                )}
            </div>
            <ImagePreview
                open={open}
                onClose={() => setOpen(false)}
                src={photo.url}
                title={label}
            />
        </div>
    );
}
