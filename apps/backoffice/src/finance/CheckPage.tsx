import { formatDateTime, formatMoney } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { PLACE_WORD } from "@tea-pos/shell/pockets";
import { RemoveMenu } from "@tea-pos/shell/RemoveMenu";
import { useAccess } from "@tea-pos/shell/tenant";
import { InfoList, InfoRow } from "@tea-pos/ui/DetailList";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useRouter } from "@tanstack/react-router";

import { useDeleteCheck, useFinanceCheck } from "./finance";

/** A balance check (task 108): what was counted against what was expected; the pocket's latest can be removed. */
export function CheckPage({ id }: { id: string }) {
    const t = useT();
    const locale = useLocale();
    const router = useRouter();
    const { canWrite } = useAccess();
    const { data: c, error } = useFinanceCheck(id);
    const remove = useDeleteCheck(id);
    if (error && !c) return <LoadFailed error={error} />;
    if (!c) return <Skeleton className="h-64 rounded-2xl" />;

    const place = c.placeName || t(PLACE_WORD[c.placeKind]);
    const gap = c.expected - c.counted - c.explained;
    const [tone, said] =
        gap > 0
            ? ["text-red-700", t("finance.missing").replace("{amount}", formatMoney(gap))]
            : gap < 0
              ? ["text-green-700", t("finance.extra").replace("{amount}", formatMoney(-gap))]
              : ["text-gray-900", t("finance.matched")];
    return (
        <div className="space-y-3">
            <InfoList>
                <p className="text-[15px] font-semibold text-gray-900">
                    {place} · {formatDateTime(c.at, locale)}
                </p>
                <InfoRow label={t("finance.counted")}>{formatMoney(c.counted)}</InfoRow>
                {c.first ? (
                    <p className="text-sm text-gray-700">{t("finance.firstCount")}</p>
                ) : (
                    <>
                        <InfoRow label={t("finance.expectedThen")}>
                            {formatMoney(c.expected)}
                        </InfoRow>
                        {c.explained > 0 && (
                            <InfoRow label={t("finance.explained")}>
                                {formatMoney(c.explained)}
                            </InfoRow>
                        )}
                        <p
                            className={`border-t-2 border-slate-100 pt-2.5 text-[16px] font-bold ${tone}`}
                        >
                            {said}
                        </p>
                    </>
                )}
                {c.createdBy && (
                    <p className="text-sm text-gray-700">
                        {t("finance.countedBy").replace("{name}", c.createdBy)}
                    </p>
                )}
            </InfoList>
            {canWrite && !c.latest && (
                <p className="px-1 text-sm text-gray-700">{t("finance.onlyLatest")}</p>
            )}
            {canWrite && c.latest && (
                <RemoveMenu
                    title={`${place} · ${formatMoney(c.counted)}`}
                    label={t("finance.removeCount")}
                    confirmTitle={t("finance.removeCountTitle")}
                    confirmMessage={t("finance.removeCountBody")}
                    emoji="receipt"
                    onConfirm={async () => {
                        await remove.mutateAsync({});
                        router.history.back();
                    }}
                />
            )}
        </div>
    );
}
