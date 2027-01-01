import { useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useSlug } from "@tea-pos/shell/tenant";
import { EmptyState } from "@tea-pos/ui/EmptyState";
import { Switch } from "@tea-pos/ui/form/Switch";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { useNavigate, useRouter } from "@tanstack/react-router";
import { MessageCircle } from "lucide-react";
import { useState } from "react";

import { Card, TextRow, UnitInput } from "./fields";
import { IconInput } from "./icons";
import { fieldsOf, useSaveItem, useSupply, type SupplyItemFields } from "./supply";

/** A new item, or one to change: a name and a unit are enough. */
export function ItemFormScreen({ id }: { id?: string }) {
    const t = useT();
    const { data, error } = useSupply();
    if (!id)
        return (
            <ItemForm initial={{ name: "", unit: "pack", watched: true }} lowDays={data?.lowDays} />
        );
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-96 rounded-2xl" />;
    const item = data.items.find((i) => i.id === id);
    if (!item) return <EmptyState title={t("errors.supply_item_not_found")} />;
    return (
        <>
            <HeaderTitle>{item.name}</HeaderTitle>
            <ItemForm
                id={id}
                initial={fieldsOf(item)}
                lowDays={data.lowDays}
                lasts={!!item.perWeek}
            />
        </>
    );
}

function ItemForm({
    id,
    initial,
    lowDays,
    lasts = true,
}: {
    id?: string;
    initial: SupplyItemFields;
    /** Under how many days it is low. */
    lowDays?: number;
    /** The app can tell how long it lasts. */
    lasts?: boolean;
}) {
    const t = useT();
    const slug = useSlug();
    const router = useRouter();
    const navigate = useNavigate();
    const save = useSaveItem(id);
    const [form, setForm] = useState(initial);
    const set = (change: Partial<SupplyItemFields>) => setForm((f) => ({ ...f, ...change }));
    return (
        <div className="space-y-6 pt-2">
            <IconInput item={form} onChange={(icon) => set({ icon })} />
            <Card>
                <div className="py-1">
                    <TextRow
                        label={t("supply.name")}
                        value={form.name}
                        onChange={(name) => set({ name })}
                        placeholder={t("supply.typeName")}
                        maxLength={60}
                    />
                    <UnitInput value={form.unit} onChange={(u) => set({ unit: u })} />
                </div>
                <div className="flex min-h-14 items-center gap-3 py-3">
                    <MessageCircle size={22} className="shrink-0 text-gray-700" />
                    <span className="min-w-0 flex-1 text-base text-gray-900">
                        {t("supply.tellVip")}
                        {lowDays !== undefined && (
                            <span className="block text-sm text-gray-700">
                                {lasts
                                    ? t(
                                          lowDays === 1 ? "supply.lowWhenOne" : "supply.lowWhen",
                                      ).replace("{n}", String(lowDays))
                                    : t("supply.lowUnknown")}
                            </span>
                        )}
                    </span>
                    <Switch
                        on={!!form.watched}
                        onChange={(watched) => set({ watched })}
                        label={t("supply.tellVip")}
                    />
                </div>
            </Card>
            <FormFooter
                label={t("common.save")}
                busyLabel={t("supply.saving")}
                disabled={!form.name.trim()}
                onSubmit={async () => {
                    const saved = await save.mutateAsync({ ...form, name: form.name.trim() });
                    // A new one opens: its drinks and first count are set on its page.
                    if (id) router.history.back();
                    else await navigate({ to: `/${slug}/supply/${saved.id}`, replace: true });
                }}
            />
        </div>
    );
}
