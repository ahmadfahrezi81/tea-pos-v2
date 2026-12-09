import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { StoreSettingsList } from "../../../../store/StoreSettings";

export const Route = createFileRoute("/_shell/$tenant/stores/")({
    loader: () => loadArea("store"),
    staticData: { shell: { titleKey: "store.title", parent: "lastRootTab", refreshable: true } },
    component: StoreSettingsList,
});
