import { UnderDevelopment } from "@tea-pos/shell/UnderDevelopment";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/finance")({
    staticData: { shell: { titleKey: "nav.finance", parent: null } },
    component: UnderDevelopment,
});
