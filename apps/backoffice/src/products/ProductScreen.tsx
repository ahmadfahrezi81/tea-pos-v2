import { formatMoney } from "@tea-pos/format";
import { useT } from "@tea-pos/i18n/react";
import { HeaderActions, HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { ItemIcon } from "@tea-pos/supply/icons";
import { ProductPhoto } from "@tea-pos/supply/ProductPhoto";
import { SectionHead } from "@tea-pos/supply/SectionHead";
import { Badge } from "@tea-pos/ui/Badge";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { ListCard, ListRow } from "@tea-pos/ui/ListRow";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useNavigate } from "@tanstack/react-router";

import { useCatalog } from "./products";

/** One product: its price, and what goes in it; a tap opens that item in Supply. */
export function ProductScreen({ id }: { id: string }) {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const { admin } = useAccess();
    const { data, error } = useCatalog();
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-64 rounded-2xl" />;
    const p = data.products.find((x) => x.id === id);
    if (!p) return <EmptyState title={t("errors.product_not_found")} />;
    return (
        <div className="space-y-3">
            <HeaderTitle>{p.name}</HeaderTitle>
            {admin && <HeaderActions actions={[{ kind: "edit", to: "edit" }]} />}
            <div className="flex items-center gap-4 rounded-2xl bg-white p-4">
                <ProductPhoto url={p.imageUrl} className="size-20" />
                <div className="min-w-0 space-y-1.5">
                    <p className="text-[18px] leading-tight font-semibold text-gray-900">
                        {p.name}
                    </p>
                    <p className="text-[24px] leading-none font-bold tracking-tight text-gray-900">
                        {formatMoney(p.price)}
                    </p>
                    <Badge tone={p.sold ? "green" : "slate"}>
                        {t(p.sold ? "products.sold" : "products.notSold")}
                    </Badge>
                </div>
            </div>
            <section className="space-y-2">
                <SectionHead
                    title={t("products.goesIn")}
                    link={
                        admin
                            ? { label: t("products.change"), to: `/${slug}/products/${p.id}/items` }
                            : undefined
                    }
                />
                <ListCard>
                    {p.items.length === 0 && (
                        <p className="py-4 text-[16px] text-gray-900">{t("products.goesInNone")}</p>
                    )}
                    {p.items.map((i) => (
                        <ListRow
                            key={i.id}
                            leading={<ItemIcon item={i} />}
                            title={i.name}
                            onClick={() => void navigate({ to: `/${slug}/supply/${i.id}` })}
                        />
                    ))}
                </ListCard>
            </section>
        </div>
    );
}
