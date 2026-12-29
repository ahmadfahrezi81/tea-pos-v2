import { uploadPhoto } from "@tea-pos/api-client/files";
import { formatMoney } from "@tea-pos/format";
import { useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { Card, TextRow } from "@tea-pos/supply/fields";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { NumberInput } from "@tea-pos/ui/form/NumberInput";
import { Switch } from "@tea-pos/ui/form/Switch";
import { PhotoInput } from "@tea-pos/ui/PhotoInput";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Navigate, useNavigate, useRouter } from "@tanstack/react-router";
import { Camera, Store } from "lucide-react";
import { useState } from "react";

import { useCatalog, useSaveProduct, type Product, type ProductChange } from "./products";

/** A new product, or one to change; only an admin's. */
export function ProductFormScreen({ id }: { id?: string }) {
    const t = useT();
    const slug = useSlug();
    const { admin } = useAccess();
    const { data, error } = useCatalog();
    if (!admin) return <Navigate to={`/${slug}/products` as string} replace />;
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-96 rounded-2xl" />;
    const was = data.products.find((p) => p.id === id);
    if (id && !was) return <EmptyState title={t("errors.product_not_found")} />;
    return <ProductForm was={was} usual={usualItems(data.products)} />;
}

/** The supply that most drinks have (cups, sugar), so a new one only needs what is its own. */
function usualItems(products: Product[]): string[] {
    const sold = products.filter((p) => p.sold);
    const ids = sold.flatMap((p) => p.items.map((i) => i.id));
    return [...new Set(ids)].filter(
        (id) => ids.filter((x) => x === id).length > Math.max(1, sold.length / 2),
    );
}

type Form = Omit<ProductChange, "price"> & { price: number | null };

function ProductForm({ was, usual }: { was?: Product; usual: string[] }) {
    const t = useT();
    const slug = useSlug();
    const router = useRouter();
    const navigate = useNavigate();
    const save = useSaveProduct(was?.id);
    const [form, setForm] = useState<Form>(
        was
            ? {
                  name: was.name,
                  price: was.price,
                  imageUrl: was.imageUrl,
                  sold: was.sold,
              }
            : { name: "", price: null, sold: true, items: usual },
    );
    const set = (change: Partial<Form>) => setForm((f) => ({ ...f, ...change }));
    return (
        <div className="space-y-3">
            {was && <HeaderTitle>{was.name}</HeaderTitle>}
            <Card>
                <div className="py-1">
                    <TextRow
                        label={t("products.name")}
                        value={form.name}
                        onChange={(name) => set({ name })}
                        placeholder={t("products.namePlaceholder")}
                        maxLength={60}
                    />
                </div>
                <div className="py-3">
                    <p className="text-[15px] font-semibold text-gray-900">{t("products.price")}</p>
                    <NumberInput
                        bare
                        currency
                        label={t("products.price")}
                        value={form.price}
                        onChange={(price) => set({ price })}
                    />
                </div>
                <div className="py-1">
                    <PhotoInput
                        row={Camera}
                        choose={{
                            title: t("products.photo"),
                            camera: t("products.takePhoto"),
                            gallery: t("products.fromGallery"),
                        }}
                        preview={was?.imageUrl}
                        upload={async (photo, onProgress) => {
                            const { url } = await uploadPhoto(
                                { tenant: slug, purpose: "product_image" },
                                photo,
                                onProgress,
                            );
                            set({ imageUrl: url });
                        }}
                        onRemove={() => set({ imageUrl: undefined })}
                        failedLabel={t("products.photoFailed")}
                        retakeLabel={t("common.retake")}
                        removeLabel={t("common.remove")}
                        title={t("products.photo")}
                    >
                        {t("products.photo")}
                    </PhotoInput>
                </div>
                {was && (
                    <div className="flex min-h-14 items-center gap-3 py-2">
                        <Store size={22} className="shrink-0 text-gray-700" />
                        <span className="min-w-0 flex-1 text-base text-gray-900">
                            {t("products.inStores")}
                        </span>
                        <Switch
                            on={form.sold}
                            onChange={(sold) => set({ sold })}
                            label={t("products.inStores")}
                        />
                    </div>
                )}
            </Card>
            <FormFooter
                label={t("common.save")}
                busyLabel={t("products.saving")}
                disabled={!form.name.trim() || !form.price}
                {...useAsk(form, was)}
                note={null}
                emoji="convenienceStore"
                onSubmit={async () => {
                    if (!form.price) return false;
                    const saved = await save.mutateAsync({
                        ...form,
                        price: form.price,
                        name: form.name.trim(),
                    });
                    // A new one opens: what else goes in it is picked on its page.
                    if (was) router.history.back();
                    else await navigate({ to: `/${slug}/products/${saved.id}`, replace: true });
                }}
            />
        </div>
    );
}

/** What the stores notice is asked once: a new product, a new price, or no longer selling it. */
function useAsk(form: Form, was?: Product): { confirmTitle?: string; confirmMessage?: string } {
    const t = useT();
    const say = (text: string) =>
        text
            .replace("{name}", form.name.trim())
            .replace("{price}", formatMoney(form.price ?? 0))
            .replace("{before}", formatMoney(was?.price ?? 0));
    if (!was)
        return {
            confirmTitle: say(t("products.confirmNew")),
            confirmMessage: t("products.confirmNewBody"),
        };
    if (was.sold && !form.sold)
        return {
            confirmTitle: say(t("products.confirmStop")),
            confirmMessage: t("products.confirmStopBody"),
        };
    if (!was.sold && form.sold)
        return {
            confirmTitle: say(t("products.confirmAgain")),
            confirmMessage: t("products.confirmNewBody"),
        };
    if (form.sold && form.price !== was.price)
        return {
            confirmTitle: say(t("products.confirmPrice")),
            confirmMessage: say(t("products.confirmPriceBody")),
        };
    return {};
}
