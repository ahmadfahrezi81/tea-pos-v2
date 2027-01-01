import { useT } from "@tea-pos/i18n/react";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Skeleton } from "@tea-pos/ui/Skeleton";

import { ProductPhoto } from "./ProductPhoto";
import { fieldsOf, useSaveItem, useSupply } from "./supply";
import { TickScreen } from "./TickScreen";

/** The drinks an item goes in; one no longer sold only while it is ticked. */
export function UsedInScreen({ id }: { id: string }) {
    const t = useT();
    const { data, error } = useSupply();
    const save = useSaveItem(id);
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-96 rounded-2xl" />;
    const item = data.items.find((i) => i.id === id);
    if (!item) return <EmptyState title={t("errors.supply_item_not_found")} />;
    const picked = item.products ?? [];
    return (
        <>
            <HeaderTitle>{t("supply.drinksWith").replace("{item}", item.name)}</HeaderTitle>
            <TickScreen
                initial={picked}
                title={t("supply.usedIn")}
                search={t("supply.findDrink")}
                all={{
                    label: t("supply.usedInAll"),
                    ids: data.products.filter((p) => p.sold).map((p) => p.id),
                }}
                options={data.products
                    .filter((p) => p.sold || picked.includes(p.id))
                    .map((p) => ({
                        id: p.id,
                        label: p.name,
                        leading: <ProductPhoto url={p.imageUrl} className="size-10" />,
                    }))}
                onSave={(products) => save.mutateAsync({ ...fieldsOf(item), products })}
            />
        </>
    );
}
