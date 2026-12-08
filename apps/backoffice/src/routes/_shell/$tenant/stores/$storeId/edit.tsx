import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { StoreSettingsEdit } from "../../../../../store/StoreSettings";

export const Route = createFileRoute("/_shell/$tenant/stores/$storeId/edit")({
    loader: () => loadArea("store"),
    staticData: { shell: { titleKey: "storeSettings.editDetails", parent: ".." } },
    component: function Screen() {
        return <StoreSettingsEdit storeId={Route.useParams().storeId} />;
    },
});
