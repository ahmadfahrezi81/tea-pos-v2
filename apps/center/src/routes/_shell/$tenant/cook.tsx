import { createFileRoute } from "@tanstack/react-router";

import { Cook } from "../../../cook/Cook";

export const Route = createFileRoute("/_shell/$tenant/cook")({
    staticData: { shell: { titleKey: "nav.cook", parent: null, refreshable: true } },
    component: Cook,
});
