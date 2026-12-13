import { SalesCard } from "@tea-pos/shell/SalesCard";
import { addDays, formatDate, localDate } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useAccess, useFirstMonth, useSlug } from "@tea-pos/shell/tenant";
import { AreaChart } from "@tea-pos/ui/AreaChart";
import { DateInput } from "@tea-pos/ui/form/DateInput";
import { LoadMore } from "@tea-pos/ui/LoadMore";
import { Link, useNavigate } from "@tanstack/react-router";
import { CalendarDays, ReceiptText } from "lucide-react";

import { fixFrom } from "./fix/fix";
import { RangeBar, useRange } from "./range";
import { useRangeOrders, useSalesHours, useScopeStores, useStoreId } from "./sales";
import { Skeleton, SkeletonChart } from "@tea-pos/ui/Skeleton";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { OrderCard } from "@tea-pos/shell/OrderCard";

const hourLabel = (h: number) => `${String(h).padStart(2, "0")}:00`;

/** A day for the orders, picked in our own sheet (the phone's date input breaks on iOS). */
function DatePicker({ date, onChange }: { date: string; onChange: (date: string) => void }) {
    const t = useT();
    const locale = useLocale();
    const firstMonth = useFirstMonth();
    const today = localDate();
    const yesterday = addDays(today, -1);
    return (
        <div className="bg-white p-4 rounded-2xl space-y-2">
            <p className="text-sm font-medium text-gray-700">
                <CalendarDays size={16} className="inline mr-1" />
                {t("orders.selectDate")}
            </p>
            <DateInput
                value={date}
                onChange={onChange}
                text={
                    date === today
                        ? t("store.today")
                        : date === yesterday
                          ? t("store.yesterday")
                          : formatDate(date, locale)
                }
                title={t("orders.selectDate")}
                quick={[
                    { label: t("store.today"), value: today },
                    { label: t("store.yesterday"), value: yesterday },
                ]}
                max={today}
                firstMonth={firstMonth}
                locale={locale}
            />
        </div>
    );
}

/**
 * The old seller app's Orders for the picked stores and range: the totals, on one day cups by hour, and every
 * order with its items, a page at a time; new orders arrive live.
 */
export function StoreOrders() {
    const t = useT();
    const slug = useSlug();
    const storeId = useStoreId();
    const { from, to, label, single } = useRange();
    const { totals } = useScopeStores(from, to);
    const hours = useSalesHours(single ? from : "");
    const orders = useRangeOrders(from, to);
    const list = orders.data ?? [];
    const fix = useAccess().level === "admin" ? `/${slug}/store/${storeId}/orders` : undefined;

    return (
        <div className="flex flex-col gap-3">
            <RangeBar />
            {/* The totals and, on one day, the cups by hour: one card. */}
            <SalesCard totals={totals}>
                {single && hours.data && hours.data.hours.length > 0 && (
                    <Link
                        to="/$tenant/store/$storeId/orders/chart"
                        params={{ tenant: slug, storeId }}
                        search={{ date: from }}
                        className="block"
                    >
                        <AreaChart
                            points={hours.data.hours.map((h) => ({
                                key: String(h.hour),
                                label: hourLabel(h.hour),
                                value: h.cups,
                            }))}
                            unit={t("orders.cups")}
                            height={130}
                        />
                    </Link>
                )}
            </SalesCard>

            {orders.isPending ? (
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
                        <h3 className="text-lg font-semibold text-gray-800">{label}</h3>
                        <span className="text-sm text-gray-600">
                            {totals?.orders ?? list.length} {t("analytics.orders").toLowerCase()}
                        </span>
                    </div>
                    {list.map((order, i) => (
                        <OrderCard
                            key={order.id}
                            order={order}
                            number={(totals?.orders ?? list.length) - i}
                            fix={localDate(order.at) >= fixFrom() ? fix : undefined}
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

export function OrdersChart({ date }: { date: string }) {
    const t = useT();
    const navigate = useNavigate();
    const slug = useSlug();
    const storeId = useStoreId();
    const { data } = useSalesHours(date);
    return (
        <div className="space-y-4">
            <DatePicker
                date={date}
                onChange={(d) =>
                    void navigate({
                        to: "/$tenant/store/$storeId/orders/chart",
                        params: { tenant: slug, storeId },
                        search: { date: d },
                        replace: true,
                    })
                }
            />
            <div className="bg-white rounded-2xl p-4">
                <div className="flex items-start justify-between mb-3">
                    <div>
                        <h3 className="font-semibold text-gray-800 text-lg">
                            {t("orders.hourlySales")}
                        </h3>
                        <p className="text-sm text-gray-600">{t("orders.hourlySalesSubtitle")}</p>
                    </div>
                    <div className="text-right">
                        <p className="text-xs text-gray-800">{t("analytics.total")}</p>
                        {data ? (
                            <p className="text-2xl font-bold text-brand">{data.cups}</p>
                        ) : (
                            <Skeleton className="ml-auto mt-1 h-7 w-10 rounded" />
                        )}
                    </div>
                </div>
                {!data ? (
                    <SkeletonChart height={220} />
                ) : data.hours.length === 0 ? (
                    <p className="py-12 text-center text-sm text-gray-600">
                        {t("orders.noSalesData")}
                    </p>
                ) : (
                    <AreaChart
                        points={data.hours.map((h) => ({
                            key: String(h.hour),
                            label: hourLabel(h.hour),
                            value: h.cups,
                        }))}
                        unit={t("orders.cups")}
                        height={220}
                        slot={64}
                    />
                )}
            </div>
        </div>
    );
}
