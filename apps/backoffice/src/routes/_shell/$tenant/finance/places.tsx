import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { Places } from "../../../../finance/Places";

export const Route = createFileRoute("/_shell/$tenant/finance/places")({
    loader: () => loadArea("finance"),
    staticData: { shell: { titleKey: "finance.places", parent: ".." } },
    component: Places,
});
