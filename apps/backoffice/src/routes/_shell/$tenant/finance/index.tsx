import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { FinanceTab } from "../../../../finance/FinanceTab";

export const Route = createFileRoute("/_shell/$tenant/finance/")({
    loader: () => loadArea("finance"),
    staticData: { shell: { titleKey: "nav.finance", parent: null, refreshable: true } },
    component: FinanceTab,
});
