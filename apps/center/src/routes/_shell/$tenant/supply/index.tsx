import { loadArea } from "@tea-pos/i18n";
import { SupplyScreen } from "@tea-pos/supply/SupplyScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/")({
    loader: () => loadArea("supply"),
    staticData: { shell: { titleKey: "nav.supply", parent: null, refreshable: true } },
    component: SupplyScreen,
});
