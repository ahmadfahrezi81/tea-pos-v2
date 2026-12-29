import { loadArea } from "@tea-pos/i18n";
import { LowScreen } from "@tea-pos/supply/LowScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/low")({
    loader: () => loadArea("supply"),
    staticData: { shell: { titleKey: "supply.lowStock", parent: "..", refreshable: true } },
    component: LowScreen,
});
