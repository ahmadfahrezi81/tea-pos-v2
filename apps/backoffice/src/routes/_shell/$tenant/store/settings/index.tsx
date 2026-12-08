import { createFileRoute, redirect } from "@tanstack/react-router";

// Store settings became the Store area (task 096); an old address still lands.
export const Route = createFileRoute("/_shell/$tenant/store/settings/")({
    beforeLoad: ({ params }) => {
        throw redirect({ to: "/$tenant/stores", params, replace: true });
    },
});
