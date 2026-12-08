import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { MonthLines } from "../../../../finance/FinanceTab";

export const Route = createFileRoute("/_shell/$tenant/finance/lines")({
    loader: () => loadArea("finance"),
    staticData: { shell: { titleKey: "finance.thisMonth", parent: "..", refreshable: true } },
    component: MonthLines,
});
