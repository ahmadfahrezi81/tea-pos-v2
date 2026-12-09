import { createFileRoute } from "@tanstack/react-router";
import { UnderDevelopment } from "@tea-pos/shell/UnderDevelopment";

export const Route = createFileRoute("/_shell/$tenant/cash")({
    staticData: { shell: { titleKey: "nav.cash", parent: null } },
    component: UnderDevelopment,
});
