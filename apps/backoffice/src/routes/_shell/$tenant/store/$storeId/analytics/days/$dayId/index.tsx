import { loadArea } from "@tea-pos/i18n";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import { useT } from "@tea-pos/i18n/react";
import { Pencil } from "lucide-react";

import { ShareAction } from "@tea-pos/chat/ShareAction";
import { DayDetail } from "@tea-pos/shell/DayView";
import { useCanFixDay } from "../../../../../../../../store/fix/fix";
import { StoreTitle } from "../../../../../../../../store/StoreTitle";

export const Route = createFileRoute("/_shell/$tenant/store/$storeId/analytics/days/$dayId/")({
    // The Store screens\' words come with them, not on the first open.
    loader: () => loadArea("store"),
    staticData: {
        shell: { titleKey: "nav.daySummaryDetails", parent: "../..", refreshable: true },
    },
    component: function Day() {
        const { tenant, storeId, dayId } = Route.useParams();
        const t = useT();
        const navigate = useNavigate();
        const canFix = useCanFixDay(dayId);
        return (
            <>
                <StoreTitle titleKey="nav.daySummaryDetails" dayId={Route.useParams().dayId} />
                <ShareAction
                    link={{ kind: "day", id: dayId }}
                    more={
                        canFix
                            ? [
                                  {
                                      icon: Pencil,
                                      label: t("fix.editDay"),
                                      onClick: () =>
                                          void navigate({
                                              to: "/$tenant/store/$storeId/analytics/days/$dayId/edit",
                                              params: { tenant, storeId, dayId },
                                          }),
                                  },
                              ]
                            : []
                    }
                />
                <DayDetail id={dayId} />
            </>
        );
    },
});
