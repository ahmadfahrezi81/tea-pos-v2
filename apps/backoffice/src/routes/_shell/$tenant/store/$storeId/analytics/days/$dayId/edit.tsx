import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { DayEdit } from "../../../../../../../../store/fix/FixPages";

export const Route = createFileRoute("/_shell/$tenant/store/$storeId/analytics/days/$dayId/edit")({
    loader: () => loadArea("store"),
    staticData: { shell: { titleKey: "nav.editDay", parent: ".." } },
    component: function Edit() {
        const { tenant, storeId, dayId } = Route.useParams();
        return (
            <DayEdit
                dayId={dayId}
                address={`/${tenant}/store/${storeId}/analytics/days/${dayId}`}
            />
        );
    },
});
