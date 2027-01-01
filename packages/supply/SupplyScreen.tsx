import { formatDay } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FabMenu } from "@tea-pos/shell/Fab";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useSearchParam, useSearchText } from "@tea-pos/shell/searchParam";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { SearchBox } from "@tea-pos/ui/SearchBox";
import { MenuSheet } from "@tea-pos/ui/Sheet";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Link, useNavigate } from "@tanstack/react-router";
import {
    BatteryLow,
    ChevronDown,
    ChevronRight,
    ChevronUp,
    ClipboardList,
    EllipsisVertical,
    ListChecks,
    Package,
    Plus,
    ShoppingBasket,
} from "lucide-react";
import { useState } from "react";

import { ItemTile } from "./ItemRow";
import { Latest } from "./Latest";
import { useSeesPrices, useSupply, type SupplyItem } from "./supply";

const TILES = 10;

/** Supply at a glance: the stock check while it is due, what runs out first, the latest changes; + is a purchase or a stock check. */
export function SupplyScreen() {
    const t = useT();
    const slug = useSlug();
    const { canWrite } = useAccess();
    const [typed, setTyped] = useSearchText();
    const { data, error } = useSupply();
    if (error && !data) return <LoadFailed error={error} />;
    if (!data)
        return (
            <div className="space-y-3">
                <Skeleton className="h-12 rounded-xl" />
                <Skeleton className="h-96 rounded-2xl" />
                <Skeleton className="h-48 rounded-2xl" />
            </div>
        );
    if (data.items.length === 0)
        return (
            <div className="space-y-3">
                <EmptyState
                    icon={Package}
                    title={t("supply.emptyTitle")}
                    body={t(canWrite ? "supply.emptyBody" : "supply.emptyGuest")}
                    className="py-16"
                />
                {canWrite && (
                    <Link
                        to={`/${slug}/supply/new` as string}
                        className="block rounded-xl bg-brand py-4 text-center text-base font-semibold text-white active:scale-[0.98]"
                    >
                        {t("supply.newItem")}
                    </Link>
                )}
            </div>
        );
    const q = typed.trim().toLowerCase();
    const found = q ? data.items.filter((i) => i.name.toLowerCase().includes(q)) : data.items;
    return (
        <div className="space-y-3 pb-20">
            {canWrite && data.checkDue && <CheckDue last={data.lastCheck?.at} />}
            <div className="flex gap-2">
                <div className="min-w-0 flex-1">
                    <SearchBox
                        value={typed}
                        onChange={setTyped}
                        placeholder={t("supply.find")}
                        clearLabel={t("common.close")}
                    />
                </div>
                <More />
            </div>
            {found.length === 0 ? (
                <EmptyState title={t("common.noMatch")} />
            ) : (
                <Stock items={found} whole={!!q} />
            )}
            {!q && <Latest />}
            {canWrite && (
                <FabMenu
                    label={t("supply.actions")}
                    rows={[
                        {
                            icon: ShoppingBasket,
                            label: t("supply.addPurchase"),
                            to: `/${slug}/supply/bought`,
                        },
                        {
                            icon: ListChecks,
                            label: t("supply.stockCheck"),
                            to: `/${slug}/supply/check`,
                        },
                    ]}
                />
            )}
        </div>
    );
}

/** Stays until this week's stock check is saved: there is no way to close it. */
function CheckDue({ last }: { last?: string }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    return (
        <Link
            to={`/${slug}/supply/check` as string}
            className="flex items-center gap-3 rounded-2xl bg-brand px-4 py-3.5 text-white active:opacity-90"
        >
            <ListChecks size={26} className="shrink-0" />
            <span className="min-w-0 flex-1">
                <span className="block text-[17px] leading-snug font-bold">
                    {t("supply.checkDue")}
                </span>
                <span className="block text-[14px] leading-snug">
                    {last
                        ? t("supply.checkLast").replace("{date}", formatDay(last, locale))
                        : t("supply.checkFirst")}
                </span>
            </span>
            <ChevronRight size={20} className="shrink-0" />
        </Link>
    );
}

/** What is rarely needed; the daily work is behind the +. */
function More() {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const { canWrite, admin } = useAccess();
    const inOffice = useSeesPrices();
    const [open, setOpen] = useState(false);
    const go = (page: string) => () => void navigate({ to: `/${slug}/supply/${page}` });
    if (!canWrite && !inOffice) return null;
    return (
        <>
            <button
                type="button"
                onClick={() => setOpen(true)}
                aria-label={t("supply.moreActions")}
                className="flex shrink-0 items-center justify-center rounded-xl bg-white px-3.5 text-gray-900 active:scale-95"
            >
                <EllipsisVertical size={22} />
            </button>
            <MenuSheet
                open={open}
                onClose={() => setOpen(false)}
                label={t("supply.moreActions")}
                rows={[
                    canWrite && { icon: Plus, label: t("supply.newItem"), onClick: go("new") },
                    inOffice && {
                        icon: ClipboardList,
                        label: t("supply.recipe"),
                        onClick: go("recipe"),
                    },
                    inOffice &&
                        admin && {
                            icon: BatteryLow,
                            label: t("supply.lowStock"),
                            onClick: go("low"),
                        },
                ]}
            />
        </>
    );
}

/** The items that run out first, two in a row, as batteries; the rest opens under them. */
function Stock({ items, whole }: { items: SupplyItem[]; whole: boolean }) {
    const t = useT();
    // In the address, so coming back from an item finds it as it was.
    const [all, setAll] = useSearchParam("all");
    const shown = whole || all ? items : items.slice(0, TILES);
    return (
        <div className="grid grid-cols-2 gap-2">
            {shown.map((i) => (
                <ItemTile key={i.id} item={i} />
            ))}
            {!whole && items.length > TILES && (
                <button
                    type="button"
                    onClick={() => setAll(all ? "" : "1")}
                    aria-expanded={!!all}
                    className="col-span-2 flex items-center justify-center gap-1.5 rounded-2xl bg-white py-3 text-[15px] font-semibold text-brand active:bg-slate-50"
                >
                    {all
                        ? t("supply.showLess")
                        : t("supply.showAll").replace("{n}", String(items.length))}
                    {all ? <ChevronUp size={18} /> : <ChevronDown size={18} />}
                </button>
            )}
        </div>
    );
}
