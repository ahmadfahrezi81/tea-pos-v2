import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { Settings } from "../../../../more/Settings";

export const Route = createFileRoute("/_shell/$tenant/settings/")({
    loader: () => loadArea("pay"),
    staticData: { shell: { titleKey: "pay.settingsTitle", parent: "lastRootTab" } },
    component: Settings,
});
