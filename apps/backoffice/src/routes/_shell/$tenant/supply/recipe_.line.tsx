import { loadArea } from "@tea-pos/i18n";
import { RecipeLineScreen } from "@tea-pos/supply/RecipeForms";
import { createFileRoute } from "@tanstack/react-router";

export const Route = createFileRoute("/_shell/$tenant/supply/recipe_/line")({
    loader: () => loadArea("supply"),
    validateSearch: ({ group, line }: { group?: number; line?: number }) => ({
        group: Number(group) || 0,
        line: line === undefined ? undefined : Number(line),
    }),
    staticData: { shell: { titleKey: "supply.recipeLine", parent: ".." } },
    component: function RecipeLineRoute() {
        return <RecipeLineScreen {...Route.useSearch()} />;
    },
});
