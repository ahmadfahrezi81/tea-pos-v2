import { loadArea } from "@tea-pos/i18n";
import { HistoryScreen } from "@tea-pos/supply/HistoryScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/history")({
    loader: () => loadArea("supply"),
    staticData: { shell: { titleKey: "supply.history", parent: "..", refreshable: true } },
    component: HistoryScreen,
});
