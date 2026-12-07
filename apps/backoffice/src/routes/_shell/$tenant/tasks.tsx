import { createFileRoute } from "@tanstack/react-router";
import { UnderDevelopment } from "@tea-pos/shell/UnderDevelopment";

export const Route = createFileRoute("/_shell/$tenant/tasks")({
    staticData: { shell: { titleKey: "nav.tasks", parent: null } },
    component: UnderDevelopment,
});
