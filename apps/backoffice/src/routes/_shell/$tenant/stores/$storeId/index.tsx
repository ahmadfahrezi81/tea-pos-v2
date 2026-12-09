import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { StoreDetails } from "../../../../../store/StoreSettings";
import { StoreRoutine } from "../../../../../tasks/Today";

export const Route = createFileRoute("/_shell/$tenant/stores/$storeId/")({
    loader: () => Promise.all([loadArea("store"), loadArea("tasks")]),
    staticData: { shell: { titleKey: "store.title", parent: "..", refreshable: true } },
    component: function Screen() {
        const { storeId } = Route.useParams();
        return (
            <div className="space-y-3">
                <StoreDetails storeId={storeId} />
                <StoreRoutine storeId={storeId} />
            </div>
        );
    },
});
