import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { ProductFormScreen } from "../../../../products/ProductForm";

export const Route = createFileRoute("/_shell/$tenant/products/$product_/edit")({
    loader: () => Promise.all([loadArea("products"), loadArea("supply")]),
    staticData: { shell: { titleKey: "products.edit", parent: ".." } },
    component: function ProductFormRoute() {
        return <ProductFormScreen id={Route.useParams().product} />;
    },
});
