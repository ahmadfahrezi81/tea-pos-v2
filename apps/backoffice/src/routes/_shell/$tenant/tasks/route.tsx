import { createFileRoute } from "@tanstack/react-router";

import { AreaGate } from "../../../../access/AreaGate";

export const Route = createFileRoute("/_shell/$tenant/tasks")({
    component: () => <AreaGate area="tasks" />,
});
