import { formatDate, formatDateTime, formatMoney } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { RemoveMenu } from "@tea-pos/shell/RemoveMenu";
import { useSlug } from "@tea-pos/shell/tenant";
import { NumberInput } from "@tea-pos/ui/form/NumberInput";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Link, useRouter } from "@tanstack/react-router";
import { ChevronRight, Tag } from "lucide-react";
import { useState } from "react";

import { Card, DayInput, YesNo } from "./fields";
import {
    useDeleteEntry,
    useSaveEntry,
    useSeesPrices,
    useSupplyEntry,
    type SupplyEntry,
} from "./supply";
import { useAmount, useUnitWord } from "./words";

/** One purchase, to change or remove. */
export function EntryScreen({ id }: { id: string }) {
    const { data, error } = useSupplyEntry(id);
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-96 rounded-2xl" />;
    return <EntryForm entry={data} />;
}

function EntryForm({ entry: e }: { entry: SupplyEntry }) {
    const t = useT();
    const locale = useLocale();
    const router = useRouter();
    const word = useUnitWord();
    const seesPrices = useSeesPrices();
    const save = useSaveEntry(e.id);
    const [amount, setAmount] = useState<number | null>(e.amount);
    const [date, setDate] = useState(e.date);
    // Unset: as it was, or by the new date.
    const [inCount, setInCount] = useState<boolean>();
    const [note, setNote] = useState(e.note ?? "");
    const show = useAmount();
    const ask = !!e.countedOn && date <= e.countedOn;
    const seen = inCount ?? (date === e.date ? e.counted : true);
    const was = amount !== e.amount ? e.amount : e.amountBefore;
    return (
        <div className="space-y-3">
            <HeaderTitle>{e.item}</HeaderTitle>
            <Card>
                <div className="py-3">
                    <NumberInput
                        bare
                        label={e.item}
                        unit={word(e.unit, amount ?? 0)}
                        value={amount}
                        onChange={setAmount}
                    />
                    {!!was && (
                        <p className="text-[15px] text-gray-700">
                            {t("supply.was")}{" "}
                            <span className="line-through">{show(was, e.unit)}</span>
                        </p>
                    )}
                    <textarea
                        value={note}
                        onChange={(x) => setNote(x.target.value)}
                        placeholder={t("supply.note")}
                        maxLength={500}
                        rows={2}
                        aria-label={t("supply.note")}
                        className="w-full resize-none py-1 text-[16px] text-gray-900 placeholder:text-gray-600 focus:outline-none"
                    />
                </div>
                <DayInput value={date} onChange={setDate} />
                {ask && (
                    <YesNo
                        question={t("supply.inCount").replace(
                            "{date}",
                            formatDate(e.countedOn ?? date, locale),
                        )}
                        yes={t("supply.wasThere")}
                        no={t("supply.cameAfter")}
                        value={seen}
                        onChange={setInCount}
                    />
                )}
            </Card>
            {seesPrices && <Price entry={e} />}
            <div className="space-y-1 px-1 text-sm text-gray-700">
                <p>
                    {t("supply.addedBy").replace("{name}", e.createdBy)} ·{" "}
                    {formatDateTime(e.createdAt, locale)}
                </p>
                {e.changedBy && e.changedAt && (
                    <p>
                        {t("supply.changedBy").replace("{name}", e.changedBy)} ·{" "}
                        {formatDateTime(e.changedAt, locale)}
                    </p>
                )}
            </div>
            <RemoveEntry entry={e} />
            <FormFooter
                label={t("common.save")}
                busyLabel={t("supply.saving")}
                disabled={!amount}
                onSubmit={async () => {
                    await save.mutateAsync({
                        amount: amount ?? 0,
                        date,
                        inCount: ask && (date !== e.date || seen !== e.counted) ? seen : undefined,
                        note: note.trim() || undefined,
                    });
                    router.history.back();
                }}
            />
        </div>
    );
}

/** What it cost, opening its spending in Finance; or a way to say so. */
function Price({ entry: e }: { entry: SupplyEntry }) {
    const t = useT();
    const slug = useSlug();
    const spending = formatMoney(e.spending ?? 0);
    return (
        <Card>
            <Link
                to={
                    (e.spendingId
                        ? `/${slug}/finance/entries/${e.spendingId}`
                        : `/${slug}/supply/price`) as string
                }
                search={(e.spendingId ? undefined : { entry: e.id }) as never}
                className="flex min-h-14 items-center gap-3 py-2 active:opacity-60"
            >
                <Tag size={22} className="shrink-0 text-gray-700" />
                <span className="min-w-0 flex-1">
                    <span className="block text-base text-gray-900">
                        {!e.spendingId
                            ? t("supply.addPrice")
                            : e.price
                              ? formatMoney(e.price)
                              : t("supply.price")}
                    </span>
                    {e.spendingId && e.price !== e.spending && (
                        <span className="block text-[13px] text-gray-700">
                            {t(e.spendingItems === 1 ? "supply.partOfMore" : "supply.partOf")
                                .replace("{amount}", spending)
                                .replace("{n}", String(e.spendingItems ?? 0))}
                        </span>
                    )}
                </span>
                <ChevronRight size={20} className="shrink-0 text-gray-600" />
            </Link>
        </Card>
    );
}

function RemoveEntry({ entry: e }: { entry: SupplyEntry }) {
    const t = useT();
    const router = useRouter();
    const amount = useAmount();
    const seesPrices = useSeesPrices();
    const remove = useDeleteEntry(e.id);
    return (
        <RemoveMenu
            title={`${e.item} · ${amount(e.amount, e.unit)}`}
            label={t("common.remove")}
            confirmTitle={t("supply.removeEntryTitle")}
            confirmMessage={[
                t(e.counted ? "supply.removeEntryCounted" : "supply.removeEntryBody"),
                seesPrices && e.spendingId && t("supply.removeEntryPaid"),
            ]
                .filter(Boolean)
                .join(" ")}
            emoji="receipt"
            onConfirm={async () => {
                await remove.mutateAsync({});
                router.history.back();
            }}
        />
    );
}
