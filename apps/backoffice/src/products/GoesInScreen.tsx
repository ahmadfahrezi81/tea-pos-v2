import { useT } from "@tea-pos/i18n/react";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { ItemIcon } from "@tea-pos/supply/icons";
import { useSupply } from "@tea-pos/supply/supply";
import { TickScreen } from "@tea-pos/supply/TickScreen";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Navigate } from "@tanstack/react-router";

import { useCatalog, useSaveProduct } from "./products";

/** The supply that goes in a drink; only an admin's. */
export function GoesInScreen({ id }: { id: string }) {
    const t = useT();
    const slug = useSlug();
    const { admin } = useAccess();
    const catalog = useCatalog();
    const supply = useSupply();
    const save = useSaveProduct(id);
    const error = catalog.error ?? supply.error;
    if (!admin) return <Navigate to={`/${slug}/products` as string} replace />;
    if (!catalog.data || !supply.data)
        return error ? <LoadFailed error={error} /> : <Skeleton className="h-96 rounded-2xl" />;
    const p = catalog.data.products.find((x) => x.id === id);
    if (!p) return <EmptyState title={t("errors.product_not_found")} />;
    const { name, price, imageUrl, sold } = p;
    return (
        <>
            <HeaderTitle>{t("products.goesInTitle").replace("{name}", name)}</HeaderTitle>
            <TickScreen
                initial={p.items.map((i) => i.id)}
                title={t("products.inIt")}
                search={t("supply.find")}
                options={supply.data.items.map((i) => ({
                    id: i.id,
                    label: i.name,
                    leading: <ItemIcon item={i} />,
                }))}
                onSave={(items) => save.mutateAsync({ name, price, imageUrl, sold, items })}
            />
        </>
    );
}
