import { createFileRoute, redirect } from "@tanstack/react-router";

import { rangeSearch } from "../../../../store/range";

// The sales of every store live on Home now; /store/<id>/… is still one store's sales.
export const Route = createFileRoute("/_shell/$tenant/store/")({
    validateSearch: rangeSearch,
    beforeLoad: ({ params, search }) => {
        throw redirect({ to: "/$tenant/home", params, search, replace: true });
    },
});
