import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { HistoryPage } from "../../../../finance/History";

export const Route = createFileRoute("/_shell/$tenant/finance/lines")({
    loader: () => loadArea("finance"),
    staticData: { shell: { titleKey: "finance.history", parent: "..", refreshable: true } },
    component: HistoryPage,
});
