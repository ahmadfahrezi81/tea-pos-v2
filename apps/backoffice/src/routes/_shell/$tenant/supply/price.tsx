import { loadArea } from "@tea-pos/i18n";
import { PriceScreen } from "@tea-pos/supply/PriceScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/price")({
    loader: () => Promise.all([loadArea("supply"), loadArea("finance")]),
    staticData: { shell: { titleKey: "supply.addPrice", parent: ".." } },
    component: PriceScreen,
});
