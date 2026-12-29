import { formatDay } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useSearchParam } from "@tea-pos/shell/searchParam";
import { useAccess } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { LoadMore } from "@tea-pos/ui/LoadMore";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { TickMark } from "@tea-pos/ui/TickMark";
import { useRouter } from "@tanstack/react-router";
import { useState } from "react";

import { AskSheet } from "./AskSheet";
import { Card, CostCard, MissingQuestion, useCostBody, type Cost } from "./fields";
import { useNoPrice, usePreviewCost, useSaveCost, type SupplyEntry } from "./supply";
import { useAmount } from "./words";

/** Purchases without a price: pick what was paid together, then the total. `?entry=` starts with those picked, by id with commas between. */
export function PriceScreen() {
    const t = useT();
    const router = useRouter();
    const { canWrite } = useAccess();
    const [entry] = useSearchParam("entry");
    const costBody = useCostBody();
    const list = useNoPrice();
    const preview = usePreviewCost();
    const save = useSaveCost();
    const [picked, setPicked] = useState<string[]>(entry ? entry.split(",") : []);
    const [cost, setCost] = useState<Cost>({ total: null, from: "" });
    const [missing, setMissing] = useState<{ checkId: string; at: string; amount: number }>();
    const [wasIt, setWasIt] = useState(false);
    if (list.error && !list.data) return <LoadFailed error={list.error} />;
    if (!list.data) return <Skeleton className="h-96 rounded-2xl" />;
    if (list.data.length === 0) return <EmptyState title={t("supply.noPriceDone")} />;
    const money = costBody(cost);
    // One asked for in the address may have its price by now.
    const entries = picked.filter((id) => list.data.some((e) => e.id === id)).map((id) => ({ id }));
    const put = async (checkId?: string) => {
        if (!money) return;
        await save.mutateAsync({ ...money, checkId, entries });
        router.history.back();
    };
    return (
        <div className="space-y-3">
            {canWrite && (
                <p className="px-1 text-[15px] text-gray-900">{t("supply.noPriceHelp")}</p>
            )}
            <Card>
                {list.data.map((e) => (
                    <PurchaseRow
                        key={e.id}
                        entry={e}
                        on={picked.includes(e.id)}
                        onToggle={
                            canWrite
                                ? () =>
                                      setPicked((all) =>
                                          all.includes(e.id)
                                              ? all.filter((x) => x !== e.id)
                                              : [...all, e.id],
                                      )
                                : undefined
                        }
                    />
                ))}
            </Card>
            <LoadMore
                hasMore={list.hasNextPage}
                loading={list.isFetchingNextPage}
                onMore={() => void list.fetchNextPage()}
                label={t("common.loadMore")}
            />
            {canWrite && (
                <>
                    {entries.length > 0 && (
                        <CostCard
                            value={cost}
                            onChange={(change) => setCost((c) => ({ ...c, ...change }))}
                        />
                    )}
                    <FormFooter
                        label={t("common.save")}
                        busyLabel={t("supply.saving")}
                        disabled={!money || entries.length === 0}
                        onSubmit={async () => {
                            if (!money) return false;
                            const seen = await preview.mutateAsync({ ...money, entries });
                            if (!seen.missing) return put();
                            setMissing(seen.missing);
                            return false;
                        }}
                    />
                </>
            )}
            {missing && (
                <AskSheet
                    open
                    onClose={() => setMissing(undefined)}
                    onSave={() => put(wasIt ? missing.checkId : undefined)}
                >
                    <MissingQuestion missing={missing} value={wasIt} onChange={setWasIt} />
                </AskSheet>
            )}
        </div>
    );
}

function PurchaseRow({
    entry: e,
    on,
    onToggle,
}: {
    entry: SupplyEntry;
    on: boolean;
    onToggle?: () => void;
}) {
    const locale = useLocale();
    const amount = useAmount();
    const body = (
        <>
            {onToggle && <TickMark on={on} />}
            <span className="min-w-0 flex-1">
                <span className="block truncate text-[16px] font-semibold text-gray-900">
                    {e.item}
                </span>
                <span className="block truncate text-[13px] text-gray-700">
                    {formatDay(e.date, locale)} · {e.createdBy}
                </span>
            </span>
            <span className="shrink-0 text-[15px] font-bold text-gray-900">
                {amount(e.amount, e.unit)}
            </span>
        </>
    );
    const row = "flex w-full items-center gap-3 py-3 text-left";
    return onToggle ? (
        <button type="button" role="checkbox" aria-checked={on} onClick={onToggle} className={row}>
            {body}
        </button>
    ) : (
        <div className={row}>{body}</div>
    );
}
