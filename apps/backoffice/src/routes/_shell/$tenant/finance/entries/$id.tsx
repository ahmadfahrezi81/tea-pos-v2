import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { EditEntry } from "../../../../../finance/EntryForm";

export const Route = createFileRoute("/_shell/$tenant/finance/entries/$id")({
    loader: () => loadArea("finance"),
    staticData: { shell: { titleKey: "finance.editSpending", parent: "../.." } },
    component: function Entry() {
        const { id } = Route.useParams();
        return <EditEntry id={id} />;
    },
});
