import { loadArea } from "@tea-pos/i18n";
import { createFileRoute } from "@tanstack/react-router";

import { ProductFormScreen } from "../../../../products/ProductForm";

export const Route = createFileRoute("/_shell/$tenant/products/new")({
    loader: () => Promise.all([loadArea("products"), loadArea("supply")]),
    staticData: { shell: { titleKey: "products.new", parent: ".." } },
    component: () => <ProductFormScreen />,
});
