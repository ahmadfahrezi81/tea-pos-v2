import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { CashFix } from "../../../../../../../../store/fix/FixPages";

export const Route = createFileRoute(
    "/_shell/$tenant/store/$storeId/analytics/days/$dayId/counted",
)({
    loader: () => loadArea("store"),
    staticData: { shell: { titleKey: "nav.fixCounted", parent: "../edit" } },
    component: function Fix() {
        return <CashFix dayId={Route.useParams().dayId} field="counted" />;
    },
});
