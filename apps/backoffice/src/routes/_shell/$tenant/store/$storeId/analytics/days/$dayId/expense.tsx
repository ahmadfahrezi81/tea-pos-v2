import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { ExpenseFix } from "../../../../../../../../store/fix/FixPages";

export const Route = createFileRoute(
    "/_shell/$tenant/store/$storeId/analytics/days/$dayId/expense",
)({
    validateSearch: (s: Record<string, unknown>): { id?: string } => ({
        id: typeof s.id === "string" && s.id ? s.id : undefined,
    }),
    loader: () => loadArea("store"),
    staticData: { shell: { titleKey: "nav.fixExpense", parent: "../edit" } },
    component: function Fix() {
        return <ExpenseFix dayId={Route.useParams().dayId} expenseId={Route.useSearch().id} />;
    },
});
