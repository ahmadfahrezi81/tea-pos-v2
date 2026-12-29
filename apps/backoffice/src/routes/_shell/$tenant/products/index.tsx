import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { ProductList } from "../../../../products/ProductList";

export const Route = createFileRoute("/_shell/$tenant/products/")({
    loader: () => Promise.all([loadArea("products"), loadArea("supply")]),
    staticData: { shell: { titleKey: "nav.products", parent: "lastRootTab", refreshable: true } },
    component: ProductList,
});
