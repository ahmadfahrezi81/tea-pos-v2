import { loadArea } from "@tea-pos/i18n";
import { RecipeScreen } from "@tea-pos/supply/RecipeScreen";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/recipe")({
    loader: () => loadArea("supply"),
    staticData: { shell: { titleKey: "supply.recipe", parent: "..", refreshable: true } },
    component: RecipeScreen,
});
