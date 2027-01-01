import { loadArea } from "@tea-pos/i18n";
import { RecipeGroupScreen } from "@tea-pos/supply/RecipeForms";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/recipe_/group")({
    loader: () => loadArea("supply"),
    validateSearch: ({ group }: { group?: number }) => ({
        group: group === undefined ? undefined : Number(group),
    }),
    staticData: { shell: { titleKey: "supply.recipeGroup", parent: ".." } },
    component: function RecipeGroupRoute() {
        return <RecipeGroupScreen {...Route.useSearch()} />;
    },
});
