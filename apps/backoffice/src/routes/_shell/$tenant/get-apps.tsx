import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { GetApps } from "../../../more/GetApps";

export const Route = createFileRoute("/_shell/$tenant/get-apps")({
    loader: () => loadArea("more"),
    staticData: { shell: { titleKey: "getApps.title", parent: "lastRootTab" } },
    component: GetApps,
});
