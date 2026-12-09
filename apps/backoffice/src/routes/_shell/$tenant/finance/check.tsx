import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { BalanceCheck } from "../../../../finance/BalanceCheck";

export const Route = createFileRoute("/_shell/$tenant/finance/check")({
    loader: () => loadArea("finance"),
    staticData: { shell: { titleKey: "finance.checkTitle", parent: ".." } },
    component: BalanceCheck,
});
