import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { ProductScreen } from "../../../../products/ProductScreen";

export const Route = createFileRoute("/_shell/$tenant/products/$product")({
    loader: () => Promise.all([loadArea("products"), loadArea("supply")]),
    staticData: { shell: { titleKey: "nav.products", parent: "..", refreshable: true } },
    component: function ProductRoute() {
        return <ProductScreen id={Route.useParams().product} />;
    },
});
