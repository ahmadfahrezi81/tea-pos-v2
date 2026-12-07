import { UnderDevelopment } from "@tea-pos/shell/UnderDevelopment";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply")({
    staticData: { shell: { titleKey: "nav.supply", parent: "lastRootTab" } },
    component: UnderDevelopment,
});
