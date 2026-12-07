import { UnderDevelopment } from "@tea-pos/shell/UnderDevelopment";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/home")({
    staticData: { shell: { titleKey: "nav.home", parent: null } },
    component: UnderDevelopment,
});
