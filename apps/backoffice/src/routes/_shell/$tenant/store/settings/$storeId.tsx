import { createFileRoute, redirect } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/store/settings/$storeId")({
    beforeLoad: ({ params }) => {
        throw redirect({ to: "/$tenant/stores/$storeId", params, replace: true });
    },
});
