import { formatRelative } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { ConfirmSheet } from "@tea-pos/shell/FormFooter";
import { HeaderActions, HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { Avatar } from "@tea-pos/ui/Avatar";
import { Badge } from "@tea-pos/ui/Badge";
import { InfoList, InfoRow } from "@tea-pos/ui/DetailList";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { ICON } from "@tea-pos/ui/icon";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { MenuSheet } from "@tea-pos/ui/Sheet";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Link, useNavigate } from "@tanstack/react-router";
import { Pencil, Trash2, TriangleAlert, X } from "lucide-react";
import { useState } from "react";

import { DaysRing, ItemIcon } from "./icons";
import { Latest } from "./Latest";
import { SectionHead } from "./SectionHead";
import { isBelow, isLow, useDeleteItem, useSupply, type SupplyItem } from "./supply";
import { useAmount, useLeftAmount, useWeekAmount } from "./words";

/** One item: what is left, what uses it, its latest changes. */
export function ItemScreen({ id }: { id: string }) {
    const t = useT();
    const { canWrite } = useAccess();
    const { data, error } = useSupply();
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-96 rounded-2xl" />;
    const item = data.items.find((i) => i.id === id);
    if (!item) return <EmptyState title={t("errors.supply_item_not_found")} />;
    return (
        <div className="space-y-3">
            <HeaderTitle>{item.name}</HeaderTitle>
            {canWrite && <ItemMenu item={item} />}
            {isLow(item) && <RunsOut key={id} days={item.daysLeft ?? 0} />}
            <Stock item={item} />
            <Details item={item} />
            <UsedIn item={item} />
            <Latest item={id} />
        </div>
    );
}

/** What is rarely needed for one item. */
function ItemMenu({ item }: { item: SupplyItem }) {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const remove = useDeleteItem(item.id);
    const [menu, setMenu] = useState(false);
    const [removing, setRemoving] = useState(false);
    return (
        <>
            <HeaderActions actions={[{ kind: "more", onClick: () => setMenu(true) }]} />
            <MenuSheet
                open={menu}
                onClose={() => setMenu(false)}
                label={t("supply.moreActions")}
                rows={[
                    {
                        icon: Pencil,
                        label: t("supply.editItem"),
                        onClick: () => void navigate({ to: `/${slug}/supply/${item.id}/edit` }),
                    },
                    {
                        icon: Trash2,
                        label: t("supply.removeItem"),
                        danger: true,
                        onClick: () => setRemoving(true),
                    },
                ]}
            />
            <ConfirmSheet
                open={removing}
                title={t("supply.removeItemTitle").replace("{item}", item.name)}
                message={t("supply.removeItemBody")}
                emoji="receipt"
                tone="red"
                label={t("supply.removeItem")}
                onConfirm={async () => {
                    await remove.mutateAsync({});
                    // Not back: its own page is gone.
                    await navigate({ to: `/${slug}/supply`, replace: true });
                }}
                onCancel={() => setRemoving(false)}
            />
        </>
    );
}

/** On top of a low item's page, as a day not closed: when it runs out. Closed, it is back the next time. */
function RunsOut({ days }: { days: number }) {
    const t = useT();
    const [closed, setClosed] = useState(false);
    if (closed) return null;
    return (
        <div className="flex items-center gap-2 rounded-xl bg-red-100 py-1 pr-1 pl-3.5 text-red-600">
            <TriangleAlert size={ICON} className="shrink-0" />
            <p className="min-w-0 flex-1 font-semibold text-red-800">
                {days === 0
                    ? t("supply.outToday")
                    : days === 1
                      ? t("supply.outInDay")
                      : t("supply.outInDays").replace("{n}", String(days))}
            </p>
            <button
                type="button"
                onClick={() => setClosed(true)}
                aria-label={t("common.close")}
                className="flex size-11 shrink-0 items-center justify-center rounded-full active:opacity-60"
            >
                <X size={ICON} />
            </button>
        </div>
    );
}

/** What is left and for how long, and the way to put it right. */
function Stock({ item: i }: { item: SupplyItem }) {
    const t = useT();
    const slug = useSlug();
    const { canWrite } = useAccess();
    const amount = useAmount();
    const left = useLeftAmount();
    const below = isBelow(i);
    return (
        <div className="space-y-4 rounded-2xl bg-white p-4">
            <div className="flex items-center gap-3">
                <ItemIcon item={i} size={60} />
                <div className="min-w-0 flex-1">
                    <p className="text-[15px] font-semibold text-gray-900">{i.name}</p>
                    <p className="text-2xl leading-tight font-bold tracking-tight text-gray-900 first-letter:uppercase">
                        {i.left === undefined
                            ? t("supply.neverCounted")
                            : below
                              ? t("supply.pleaseRecheck")
                              : t("supply.left").replace("{amount}", left(i))}
                    </p>
                    {below && <p className="text-[15px] text-gray-900">{t("supply.belowZero")}</p>}
                    {i.left === undefined && i.bought > 0 && (
                        <p className="text-[15px] text-gray-900">
                            {t("supply.boughtSoFar").replace("{amount}", amount(i.bought, i.unit))}
                        </p>
                    )}
                </div>
                <DaysRing item={i} />
            </div>
            {canWrite && (
                <Link
                    to={`/${slug}/supply/${i.id}/adjust` as string}
                    className="block rounded-xl bg-slate-100 py-3.5 text-center text-base font-semibold text-gray-900 active:bg-slate-200"
                >
                    {t("supply.adjust")}
                </Link>
            )}
        </div>
    );
}

/** How fast it goes, and who last checked it and when. */
function Details({ item: i }: { item: SupplyItem }) {
    const t = useT();
    const locale = useLocale();
    const week = useWeekAmount();
    if (!i.perWeek && !i.recipePerWeek && !i.checkedAt) return null;
    return (
        <section className="space-y-2">
            <SectionLabel>{t("supply.details")}</SectionLabel>
            <InfoList>
                {!!i.perWeek && (
                    <InfoRow label={t("supply.normalWeek")}>{week(i.perWeek, i.unit)}</InfoRow>
                )}
                {!!i.recipePerWeek && (
                    <InfoRow label={t("supply.byRecipe")}>{week(i.recipePerWeek, i.unit)}</InfoRow>
                )}
                {i.checkedAt && (
                    <InfoRow label={t("supply.lastChecked")}>
                        {formatRelative(i.checkedAt, locale)}
                    </InfoRow>
                )}
                {i.checkedBy && (
                    <InfoRow label={t("supply.checkedBy")}>
                        <span className="flex items-center gap-2">
                            <Avatar url={i.checkedByAvatar} size={22} />
                            <span className="truncate">{i.checkedBy}</span>
                        </span>
                    </InfoRow>
                )}
            </InfoList>
        </section>
    );
}

/** The drinks it goes in, as names, and the way to change them. */
function UsedIn({ item: i }: { item: SupplyItem }) {
    const t = useT();
    const slug = useSlug();
    const { canWrite } = useAccess();
    const products = useSupply().data?.products ?? [];
    const names = products.filter((p) => i.products?.includes(p.id)).map((p) => p.name);
    const title = t("supply.usedIn");
    return (
        <section className="space-y-2">
            <SectionHead
                title={names.length ? `${title} · ${names.length}` : title}
                link={
                    canWrite
                        ? { label: t("supply.change"), to: `/${slug}/supply/${i.id}/uses` }
                        : undefined
                }
            />
            <div className="flex flex-wrap gap-1.5 rounded-2xl bg-white p-4">
                {names.map((name) => (
                    <Badge key={name}>{name}</Badge>
                ))}
                {!names.length && (
                    <p className="text-[15px] text-gray-900">{t("supply.usesNothing")}</p>
                )}
            </div>
        </section>
    );
}
