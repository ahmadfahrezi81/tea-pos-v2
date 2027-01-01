import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { GoesInScreen } from "../../../../products/GoesInScreen";

export const Route = createFileRoute("/_shell/$tenant/products/$product_/items")({
    loader: () => Promise.all([loadArea("products"), loadArea("supply")]),
    staticData: { shell: { titleKey: "products.goesIn", parent: ".." } },
    component: function GoesInRoute() {
        return <GoesInScreen id={Route.useParams().product} />;
    },
});
