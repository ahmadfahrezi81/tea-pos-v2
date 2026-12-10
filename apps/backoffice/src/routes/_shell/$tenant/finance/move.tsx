import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { NewEntry } from "../../../../finance/EntryForm";

export const Route = createFileRoute("/_shell/$tenant/finance/move")({
    loader: () => loadArea("finance"),
    staticData: { shell: { titleKey: "finance.newMove", parent: ".." } },
    component: () => <NewEntry mode="move" />,
});
