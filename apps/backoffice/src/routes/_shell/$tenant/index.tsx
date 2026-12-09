import { createFileRoute, redirect } from "@tanstack/react-router";

// The backoffice opens on Home.
export const Route = createFileRoute("/_shell/$tenant/")({
    beforeLoad: ({ params }) => {
        throw redirect({ to: "/$tenant/home", params, replace: true });
    },
});
