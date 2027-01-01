import { formatRelative } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useSlug } from "@tea-pos/shell/tenant";
import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";

import { ItemBattery } from "./icons";
import { isBelow, isLow, type SupplyItem } from "./supply";
import { useLeftAmount, useShortDays } from "./words";

/** An item as half a row: its battery, what is left and for how long; a badge when it is low. */
export function ItemTile({ item: i }: { item: SupplyItem }) {
    const slug = useSlug();
    const { value, todo } = useLeft()(i);
    return (
        <Link
            to={`/${slug}/supply/${i.id}` as string}
            className="relative flex min-w-0 items-center gap-2.5 rounded-2xl bg-white p-2.5 active:bg-slate-50 max-[349px]:flex-col max-[349px]:items-start"
        >
            {isLow(i) && (
                <span
                    aria-hidden="true"
                    className="absolute -top-1 -right-1 flex size-5 items-center justify-center rounded-full bg-red-600 text-[13px] leading-none font-bold text-white"
                >
                    !
                </span>
            )}
            <ItemBattery item={i} />
            <span className="min-w-0">
                <span className="line-clamp-2 text-[15px] leading-tight font-semibold text-gray-900">
                    {i.name}
                </span>
                <span
                    className={`block text-[17px] leading-snug font-bold ${todo ? "text-brand" : "text-gray-900"}`}
                >
                    {value}
                </span>
                <LastsLine item={i} />
            </span>
        </Link>
    );
}

/** What is left of an item for its row; to count when that is not known. */
function useLeft() {
    const t = useT();
    const left = useLeftAmount();
    return (i: SupplyItem) =>
        i.left === undefined || isBelow(i)
            ? { value: t("supply.countIt"), todo: true }
            : { value: left(i) };
}

/** How long it lasts, red when it is low; without that, when it was last counted. */
function LastsLine({ item: i }: { item: SupplyItem }) {
    const t = useT();
    const locale = useLocale();
    const lasts = useShortDays();
    return (
        <SubLine tone={isLow(i) ? "red" : undefined}>
            {isBelow(i)
                ? t("supply.numberOff")
                : i.daysLeft !== undefined
                  ? lasts(i.daysLeft)
                  : i.checkedAt
                    ? t("supply.checked").replace("{when}", formatRelative(i.checkedAt, locale))
                    : t("supply.neverCounted")}
        </SubLine>
    );
}

export function SubLine({ tone, children }: { tone?: "red" | "brand"; children: ReactNode }) {
    const color =
        tone === "red"
            ? "font-semibold text-red-700"
            : tone === "brand"
              ? "font-semibold text-brand"
              : "text-gray-700";
    return <span className={`block text-[14px] leading-snug ${color}`}>{children}</span>;
}
