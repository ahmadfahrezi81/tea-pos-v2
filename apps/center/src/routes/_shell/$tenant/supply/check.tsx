import { loadArea } from "@tea-pos/i18n";
import { CheckScreen } from "@tea-pos/supply/CheckScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/check")({
    loader: () => loadArea("supply"),
    staticData: { shell: { titleKey: "supply.stockCheck", parent: ".." } },
    component: CheckScreen,
});
