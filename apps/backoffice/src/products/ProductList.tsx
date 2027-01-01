import { formatMoney } from "@tea-pos/format";
import { useT } from "@tea-pos/i18n/react";
import { Fab } from "@tea-pos/shell/Fab";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { ProductPhoto } from "@tea-pos/supply/ProductPhoto";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { ListCard, ListRow, ListRowSkeleton } from "@tea-pos/ui/ListRow";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { useNavigate } from "@tanstack/react-router";
import { ChevronRight } from "lucide-react";

import { useCatalog, type Product } from "./products";

/** What we sell: a photo, the price, and what goes in it; what is no longer sold at the bottom. */
export function ProductList() {
    const t = useT();
    const slug = useSlug();
    const { admin } = useAccess();
    const { data, error } = useCatalog();
    if (error && !data) return <LoadFailed error={error} />;
    if (!data)
        return (
            <ListCard>
                {[1, 2, 3, 4].map((i) => (
                    <ListRowSkeleton key={i} withLeading />
                ))}
            </ListCard>
        );
    const gone = data.products.filter((p) => !p.sold);
    return (
        <div className="space-y-5 pb-20">
            {admin && <Fab to={`/${slug}/products/new`} label={t("products.new")} />}
            {data.products.length === 0 && <EmptyState title={t("products.none")} />}
            <Products products={data.products.filter((p) => p.sold)} />
            <Products label={t("products.notSold")} products={gone} />
        </div>
    );
}

function Products({ label, products }: { label?: string; products: Product[] }) {
    const slug = useSlug();
    const navigate = useNavigate();
    if (products.length === 0) return null;
    return (
        <section className="space-y-2">
            {label && <SectionLabel>{label}</SectionLabel>}
            <ListCard>
                {products.map((p) => (
                    <ListRow
                        key={p.id}
                        leading={<ProductPhoto url={p.imageUrl} className="size-12" />}
                        title={p.name}
                        subtitle={p.items.map((i) => i.name).join(", ")}
                        trailing={
                            <span className="flex shrink-0 items-center gap-1.5 text-[16px] font-bold text-gray-900">
                                {formatMoney(p.price)}
                                <ChevronRight size={18} className="-mr-1 text-gray-600" />
                            </span>
                        }
                        onClick={() => void navigate({ to: `/${slug}/products/${p.id}` })}
                    />
                ))}
            </ListCard>
        </section>
    );
}
