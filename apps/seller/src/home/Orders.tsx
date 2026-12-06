import { SalesCard } from "@tea-pos/shell/SalesCard";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { formatCalendarDay, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { OrderCard } from "@tea-pos/shell/OrderCard";
import { useTenant } from "@tea-pos/shell/tenant";
import { AreaChart } from "@tea-pos/ui/AreaChart";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { LoadMore } from "@tea-pos/ui/LoadMore";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { ReceiptText } from "lucide-react";

import { useDayOrders, useHours } from "./home";
import { DayBar, useSellerDay } from "./period";

const hourLabel = (h: number) => `${String(h).padStart(2, "0")}:00`;

/** The store's opening hours at 0 cups, so a day without orders still shows its chart. */
function emptyHours(open = "", close = "") {
    const from = Number(open.split(":")[0]) || 10;
    const to = Number(close.split(":")[0]) || 22;
    return Array.from({ length: Math.max(to - from + 1, 1) }, (_, i) => ({
        hour: from + i,
        cups: 0,
    }));
}

/** A day's orders at the store (today unless picked, back to SellerEarliest): its totals, its cups by hour, every order. */
export function Orders() {
    const t = useT();
    const locale = useLocale();
    const [date] = useSellerDay();
    const { data: day } = useHours(date);
    const orders = useDayOrders(date);
    const store = useTenant()?.store;
    const list = orders.data ?? [];
    const title =
        date === localDate() ? t("orders.today") : formatCalendarDay(date, locale, "short");
    return (
        <div className="flex flex-col gap-3">
            <DayBar />
            {/* The totals and the cups by hour: one card. */}
            <SalesCard totals={day}>
                {day && (
                    <AreaChart
                        points={(day.hours.length > 0
                            ? day.hours
                            : emptyHours(store?.openTime, store?.closeTime)
                        ).map((h) => ({
                            key: String(h.hour),
                            label: hourLabel(h.hour),
                            value: h.cups,
                        }))}
                        unit={t("orders.cups")}
                        height={130}
                    />
                )}
            </SalesCard>

            {orders.error && list.length === 0 ? (
                <LoadFailed error={orders.error} />
            ) : orders.isPending ? (
                Array.from({ length: 3 }).map((_, i) => (
                    <Skeleton key={i} delay={i * 80} className="h-24 rounded-2xl" />
                ))
            ) : list.length === 0 ? (
                <EmptyState
                    title={t("orders.noOrders")}
                    body={t("orders.noOrdersForDate")}
                    icon={ReceiptText}
                />
            ) : (
                <div className="space-y-3">
                    <div className="flex items-center justify-between">
                        <h3 className="text-lg font-semibold text-gray-800">{title}</h3>
                        <span className="text-sm text-gray-500">
                            {day?.orders ?? list.length} {t("analytics.orders").toLowerCase()}
                        </span>
                    </div>
                    {list.map((order, i) => (
                        <OrderCard
                            key={order.id}
                            order={order}
                            number={(day?.orders ?? list.length) - i}
                        />
                    ))}
                    <LoadMore
                        hasMore={!!orders.hasNextPage}
                        loading={orders.isFetchingNextPage}
                        onMore={() => void orders.fetchNextPage()}
                        label={t("common.loadMore")}
                    />
                </div>
            )}
        </div>
    );
}
