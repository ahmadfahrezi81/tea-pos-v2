import { formatCalendarDay, formatMoney, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { Link } from "@tanstack/react-router";
import {
    ArrowLeftRight,
    ChevronRight,
    Ellipsis,
    Truck,
    House,
    Landmark,
    Lightbulb,
    ListChecks,
    Package,
    Pencil,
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
/** A pocket's icon in a picker: white on its colour. */
export const POCKET_TONE = {
    cash: `${POCKET_COLOR.cash} text-white`,
    bank: `${POCKET_COLOR.bank} text-white`,
    savings: `${POCKET_COLOR.savings} text-white`,
} as const;

export const TYPE_ICON: Record<SpendingType, LucideIcon> = {
    supply: Package,
    rent: House,
    utilities: Lightbulb,
    equipment: Wrench,
    transport: Truck,
    owner: UserRound,
    other: Ellipsis,
};

/** A pocket in its own colour, on top of its page. */
export function PocketCard({ place, onRename }: { place: FinancePlace; onRename?: () => void }) {
    const t = useT();
    const name = usePlaceName()(place);
    const checked = useChecked(place) || t("finance.notChecked");
    const Icon = POCKET_ICON[place.kind];
    return (
        <div className={`space-y-1 rounded-3xl p-5 text-white ${POCKET_COLOR[place.kind]}`}>
            <span className="flex items-center gap-2 text-[15px] font-semibold">
                <Icon size={18} className="shrink-0" />
                <span className="truncate">{name}</span>
                {onRename && (
                    <button
                        type="button"
                        onClick={onRename}
                        aria-label={t("shell.edit")}
                        className="-m-1.5 shrink-0 rounded-full p-1.5 active:bg-white/20"
                    >
                        <Pencil size={16} />
                    </button>
                )}
            </span>
            <span className="block truncate text-[28px] leading-tight font-bold tracking-tight">
                {formatMoney(place.balance)}
            </span>
            <span className="block truncate text-[13px] font-semibold">{checked}</span>
        </div>
    );
}

/** A pocket as a row under the total: its icon in its colour, the balance, opening its page. */
export function PocketRow({ place }: { place: FinancePlace }) {
    const t = useT();
    const slug = useSlug();
    const name = usePlaceName()(place);
    const checked = useChecked(place) || t("finance.notChecked");
    const Icon = POCKET_ICON[place.kind];
    return (
        <Link
            to="/$tenant/finance/$pocket"
            params={{ tenant: slug, pocket: place.kind }}
            className="-mx-4 flex items-center gap-3 px-4 py-1.5 active:bg-slate-50"
        >
            <span
                className={`flex size-8 shrink-0 items-center justify-center rounded-full text-white ${POCKET_COLOR[place.kind]}`}
            >
                <Icon size={17} />
            </span>
            <span className="min-w-0 flex-1">
                <span className="block truncate text-[15px] leading-snug font-semibold text-gray-900">
                    {name}
                </span>
                <span className="block truncate text-[13px] leading-snug text-gray-700">
                    {checked}
                </span>
            </span>
            <span className="text-[16px] font-bold text-gray-900">
                {formatMoney(place.balance)}
            </span>
            <ChevronRight size={18} className="-mr-1 shrink-0 text-gray-600" />
        </Link>
    );
}

/** Spending, Move money and Balance check as round buttons in one card; from a pocket, they start from it. */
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
                    className="flex min-w-0 flex-col items-center justify-center gap-2 rounded-2xl bg-white px-1 py-4 text-center text-[13px] leading-tight font-semibold text-gray-900 active:bg-slate-100"
                >
                    <Icon size={28} strokeWidth={2} className="text-brand" />
                    {label}
                </Link>
            ))}
        </div>
    );
}
