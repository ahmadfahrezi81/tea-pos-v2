import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { StoreRoutine } from "../../../../../../tasks/Today";

export const Route = createFileRoute("/_shell/$tenant/store/settings/routine/$storeId")({
    loader: () => loadArea("tasks"),
    staticData: { shell: { titleKey: "tasks.routine", parent: "../.." } },
    component: function Screen() {
        return <StoreRoutine storeId={Route.useParams().storeId} />;
    },
});
