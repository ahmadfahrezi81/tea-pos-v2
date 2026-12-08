import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { Insight } from "../../../../finance/Insight";

export const Route = createFileRoute("/_shell/$tenant/finance/insight")({
    loader: () => loadArea("finance"),
    staticData: { shell: { titleKey: "finance.insight", parent: "..", refreshable: true } },
    component: Insight,
});
