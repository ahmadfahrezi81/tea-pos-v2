import { formatDateTime } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { Skeleton } from "@tea-pos/ui/Skeleton";

import { useSchedules, type Trigger } from "./data";
import { Row } from "./Row";

/** A message something that happens sends: what starts it, where it goes, who is notified. View only. */
export function TriggerScreen({ id }: { id: Trigger["id"] }) {
    const t = useT();
    const locale = useLocale();
    const { data, error } = useSchedules();
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-64 rounded-2xl" />;
    const last = data.triggers.find((g) => g.id === id)?.last;
    return (
        <div className="space-y-2">
            <HeaderTitle>{t(`automations.trigger.${id}.name`)}</HeaderTitle>
            <div className="rounded-2xl bg-white px-4 py-1">
                <Row label={t("automations.starts")}>{t(`automations.trigger.${id}.starts`)}</Row>
                <Row label={t("automations.sendsTo")}>{t(`automations.trigger.${id}.to`)}</Row>
                <Row label={t("automations.notifies")}>
                    {t(`automations.trigger.${id}.notifies`)}
                </Row>
                <Row label={t("automations.lastSent")}>
                    {last ? formatDateTime(last, locale) : t("automations.notSent")}
                </Row>
            </div>
            {id === "payout_paid" && (
                <p className="px-3 text-sm text-gray-700">
                    {t("automations.trigger.payout_paid.note")}
                </p>
            )}
            <p className="px-3 text-sm text-gray-700">{t("automations.alwaysOn")}</p>
        </div>
    );
}
