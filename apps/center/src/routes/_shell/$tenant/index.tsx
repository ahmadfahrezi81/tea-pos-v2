import { createFileRoute, redirect } from "@tanstack/react-router";

// Tea-Center opens on Cook.
export const Route = createFileRoute("/_shell/$tenant/")({
    beforeLoad: ({ params }) => {
        throw redirect({ to: "/$tenant/cook", params, replace: true });
    },
});
