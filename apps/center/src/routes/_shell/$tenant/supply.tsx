import { createFileRoute } from "@tanstack/react-router";
import { UnderDevelopment } from "@tea-pos/shell/UnderDevelopment";

export const Route = createFileRoute("/_shell/$tenant/supply")({
    staticData: { shell: { titleKey: "nav.supply", parent: null } },
    component: UnderDevelopment,
});
