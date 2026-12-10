import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { NewEntry } from "../../../../finance/EntryForm";

export const Route = createFileRoute("/_shell/$tenant/finance/spending")({
    loader: () => loadArea("finance"),
    staticData: { shell: { titleKey: "finance.newSpending", parent: ".." } },
    component: () => <NewEntry mode="spending" />,
});
