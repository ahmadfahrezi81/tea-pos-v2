import { formatMoney } from "@tea-pos/format";
import { useT } from "@tea-pos/i18n/react";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import type { ReactNode } from "react";

/** Orders, cups and sales over a chart, in both apps; the totals undefined while loading. */
export function SalesCard({
    totals,
    children,
}: {
    totals: { orders: number; cups: number; sales: number } | undefined;
    children?: ReactNode;
}) {
    const t = useT();
    return (
        <div className="bg-white rounded-2xl p-1.5 flex flex-col gap-1.5">
            <div className="grid grid-cols-4 gap-1.5">
                <Big
                    label={t("analytics.orders")}
                    value={totals && String(totals.orders)}
                    className="bg-blue-100 text-blue-900"
                />
                <Big
                    label={t("analytics.cups")}
                    value={totals && String(totals.cups)}
                    className="bg-orange-100 text-orange-900"
                />
                <Big
                    label={t("analytics.totalSales")}
                    value={totals && formatMoney(totals.sales)}
                    className="col-span-2 bg-green-100 text-green-900"
                />
            </div>
            {children}
        </div>
    );
}

function Big({
    label,
    value,
    className,
}: {
    label: string;
    value: string | undefined;
    className: string;
}) {
    return (
        <div className={`min-w-0 rounded-xl px-3 py-2 ${className}`}>
            <p className="text-sm font-semibold text-gray-900 truncate">{label}</p>
            {value === undefined ? (
                <Skeleton className="mt-1 h-7 w-12 rounded bg-black/10" />
            ) : (
                <p className="text-xl font-extrabold truncate">{value}</p>
            )}
        </div>
    );
}
