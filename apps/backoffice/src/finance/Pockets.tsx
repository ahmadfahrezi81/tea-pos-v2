import { formatCalendarDay, formatMoney, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { Link } from "@tanstack/react-router";
import {
    ArrowLeftRight,
    Ellipsis,
    Truck,
    House,
    Landmark,
    Lightbulb,
    ListChecks,
    Package,
    PiggyBank,
    Receipt,
    UserRound,
    Wallet,
    Wrench,
    type LucideIcon,
} from "lucide-react";

import { usePlaceName, type FinancePlace, type SpendingType } from "./finance";

/** "Checked today", "Checked 7 Dec", or nothing before the first count. */
function useChecked(place: FinancePlace) {
    const t = useT();
    const locale = useLocale();
    const day = place.checkedAt && localDate(place.checkedAt);
    if (!day) return "";
    return day === localDate()
        ? t("finance.checkedToday")
        : t("finance.checkedOn").replace("{date}", formatCalendarDay(day, locale, "dayMonth"));
}

const POCKET_COLOR = {
    cash: "bg-emerald-700",
    bank: "bg-sky-800",
    savings: "bg-violet-800",
} as const;
export const POCKET_ICON = { cash: Wallet, bank: Landmark, savings: PiggyBank } as const;

export const TYPE_ICON: Record<SpendingType, LucideIcon> = {
    supply: Package,
    rent: House,
    utilities: Lightbulb,
    equipment: Wrench,
    transport: Truck,
    owner: UserRound,
    other: Ellipsis,
};

/** A pocket in its own colour: a tile opening its page, or `big` on top of that page. */
export function PocketCard({ place, big }: { place: FinancePlace; big?: boolean }) {
    const slug = useSlug();
    const name = usePlaceName()(place);
    const checked = useChecked(place);
    const Icon = POCKET_ICON[place.kind];
    const body = (
        <>
            <span
                className={`flex items-center font-semibold ${big ? "gap-2 text-[15px]" : "gap-1.5 text-[14px]"}`}
            >
                <Icon size={big ? 18 : 16} className="shrink-0" />
                <span className="truncate">{name}</span>
            </span>
            <span
                className={`block truncate font-bold tracking-tight ${big ? "text-[28px] leading-tight" : "text-[16px]"}`}
            >
                {formatMoney(place.balance)}
            </span>
            {checked && (
                <span
                    className={`block truncate font-semibold ${big ? "text-[13px]" : "text-[12px]"}`}
                >
                    {checked}
                </span>
            )}
        </>
    );
    const box = `block min-w-0 text-white ${POCKET_COLOR[place.kind]}`;
    // A tile is one of a row that scrolls sideways: a bit under half the width, so the next one peeks in.
    return big ? (
        <div className={`${box} space-y-1 rounded-3xl p-5`}>{body}</div>
    ) : (
        <Link
            to="/$tenant/finance/$pocket"
            params={{ tenant: slug, pocket: place.kind }}
            className={`${box} w-[44%] shrink-0 snap-start space-y-0.5 rounded-2xl p-3 active:opacity-90`}
        >
            {body}
        </Link>
    );
}

/** Spending, Move money and Balance check as three tiles, as Home's; from a pocket, they start from it. */
export function ActionTiles({ pocket }: { pocket?: FinancePlace["kind"] }) {
    const t = useT();
    const slug = useSlug();
    if (!useAccess("finance").canWrite) return null;
    const tiles = [
        ["/$tenant/finance/spending", Receipt, t("finance.spending")],
        ["/$tenant/finance/move", ArrowLeftRight, t("finance.moveMoney")],
        ["/$tenant/finance/check", ListChecks, t("finance.check")],
    ] as const;
    return (
        <div className="grid grid-cols-3 gap-2">
            {tiles.map(([to, Icon, label]) => (
                <Link
                    key={to}
                    to={to}
                    params={{ tenant: slug }}
                    search={pocket ? { pocket } : undefined}
                    className="flex min-w-0 flex-col items-center gap-1 rounded-2xl bg-white px-1 py-2 text-center text-[14px] leading-tight font-semibold text-gray-900 active:bg-slate-100"
                >
                    <Icon size={22} strokeWidth={2} className="text-brand" />
                    {label}
                </Link>
            ))}
        </div>
    );
}
