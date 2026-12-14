import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { CheckPage } from "../../../../../finance/CheckPage";

export const Route = createFileRoute("/_shell/$tenant/finance/checks/$id")({
    loader: () => loadArea("finance"),
    staticData: { shell: { titleKey: "finance.check", parent: "../.." } },
    component: function Check() {
        const { id } = Route.useParams();
        return <CheckPage id={id} />;
    },
});
