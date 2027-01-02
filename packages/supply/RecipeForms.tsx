import { useT } from "@tea-pos/i18n/react";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { RemoveMenu } from "@tea-pos/shell/RemoveMenu";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Navigate, useRouter } from "@tanstack/react-router";
import { useState } from "react";

import { Card, TextRow } from "./fields";
import { ItemIcon } from "./icons";
import { useGroups } from "./RecipeScreen";
import {
    useRecipe,
    useSaveRecipe,
    useSupply,
    type SupplyItem,
    type SupplyRecipe,
    type SupplyRecipeLine,
} from "./supply";
import { TickList } from "./TickScreen";

/** One line of the recipe, or a new one at a group's end. */
export function RecipeLineScreen({ group, line }: { group: number; line?: number }) {
    const { canWrite } = useAccess();
    const recipe = useRecipe();
    const supply = useSupply();
    const slug = useSlug();
    const error = recipe.error ?? supply.error;
    if (!canWrite) return <Navigate to={`/${slug}/supply/recipe` as string} replace />;
    if (!recipe.data || !supply.data)
        return error ? <LoadFailed error={error} /> : <Skeleton className="h-96 rounded-2xl" />;
    return <LineForm recipe={recipe.data} items={supply.data.items} group={group} line={line} />;
}

function LineForm({
    recipe,
    items,
    group,
    line,
}: {
    recipe: SupplyRecipe;
    items: SupplyItem[];
    group: number;
    line?: number;
}) {
    const t = useT();
    const slug = useSlug();
    const router = useRouter();
    const save = useSaveRecipe();
    /** As it was on opening: a change by someone else meanwhile is refused, not mixed in. */
    const [seen] = useState(recipe);
    const groups = useGroups(seen);
    const old = line === undefined ? undefined : groups[group]?.lines[line];
    const [form, setForm] = useState<SupplyRecipeLine>(old ?? { what: "", items: [] });
    const set = (change: Partial<SupplyRecipeLine>) => setForm((f) => ({ ...f, ...change }));
    const ticked = items.filter((i) => form.items?.includes(i.id));
    /** All counted in grams: a cup's own grams say it, not what one pack holds. */
    const weighed = ticked.length > 0 && ticked.every((i) => i.unit === "gram");
    const put = async (now?: SupplyRecipeLine) => {
        await save(
            seen,
            groups.map((g, i) =>
                i !== group
                    ? g
                    : {
                          ...g,
                          lines: old
                              ? g.lines.flatMap((l) => (l === old ? (now ?? []) : l))
                              : now
                                ? [...g.lines, now]
                                : g.lines,
                      },
            ),
        );
        router.history.back();
    };
    // An old address: that line or group is gone.
    if (!groups[group] || (line !== undefined && !old))
        return <Navigate to={`/${slug}/supply/recipe` as string} replace />;
    return (
        <div className="space-y-5">
            {old && (
                <RemoveMenu
                    title={old.what}
                    label={t("common.remove")}
                    confirmTitle={t("supply.removeLineTitle")}
                    confirmMessage={t("supply.removeLineBody")}
                    emoji="receipt"
                    onConfirm={() => put()}
                />
            )}
            <Card>
                <TextRow
                    label={t("supply.lineWhat")}
                    value={form.what}
                    onChange={(what) => {
                        const named = items.find(
                            (i) => i.name.toLowerCase() === what.trim().toLowerCase(),
                        );
                        set({
                            what,
                            ...(named && !form.items?.length && { items: [named.id] }),
                        });
                    }}
                    placeholder={t("supply.lineWhatHint")}
                    maxLength={200}
                />
                <TextRow
                    label={t("supply.lineAmount")}
                    value={form.amount ?? ""}
                    onChange={(amount) => set({ amount })}
                    placeholder={t("supply.lineAmountHint")}
                    maxLength={40}
                />
                {!weighed && (
                    <TextRow
                        label={t("supply.lineHolds")}
                        value={form.holds ?? ""}
                        onChange={(holds) => set({ holds })}
                        placeholder={t("supply.lineHoldsHint")}
                        maxLength={40}
                    />
                )}
            </Card>
            <section className="space-y-2">
                <SectionLabel>{t("supply.lineItems")}</SectionLabel>
                <p className="px-1 text-[15px] text-gray-900">{t("supply.lineItemsHelp")}</p>
                <TickList
                    options={items.map((i) => ({
                        id: i.id,
                        label: i.name,
                        leading: <ItemIcon item={i} />,
                    }))}
                    ids={form.items ?? []}
                    onChange={(change) =>
                        setForm((f) => {
                            const now = change(f.items ?? []);
                            const only = items.find((i) => i.id === now[0]);
                            return { ...f, items: now, what: f.what || (only?.name ?? "") };
                        })
                    }
                    title={t("supply.ticked")}
                    search={t("supply.find")}
                />
            </section>
            <FormFooter
                label={t("common.save")}
                busyLabel={t("supply.saving")}
                disabled={!form.what.trim()}
                onSubmit={() => put(form)}
            />
        </div>
    );
}

/** A group's name, or a new group. */
export function RecipeGroupScreen({ group }: { group?: number }) {
    const { canWrite } = useAccess();
    const { data, error } = useRecipe();
    const slug = useSlug();
    if (!canWrite) return <Navigate to={`/${slug}/supply/recipe` as string} replace />;
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-24 rounded-2xl" />;
    return <GroupForm recipe={data} group={group} />;
}

function GroupForm({ recipe, group }: { recipe: SupplyRecipe; group?: number }) {
    const t = useT();
    const router = useRouter();
    const save = useSaveRecipe();
    const [seen] = useState(recipe);
    const old = group === undefined ? undefined : seen.groups[group];
    const [title, setTitle] = useState(old?.title ?? "");
    return (
        <>
            <Card>
                <TextRow
                    label={t("supply.name")}
                    value={title}
                    onChange={setTitle}
                    placeholder={t("supply.groupHint")}
                    maxLength={60}
                />
            </Card>
            <FormFooter
                label={t("common.save")}
                busyLabel={t("supply.saving")}
                disabled={!title.trim() || title.trim() === old?.title}
                onSubmit={async () => {
                    await save(
                        seen,
                        old
                            ? seen.groups.map((g) => (g === old ? { ...g, title } : g))
                            : [...seen.groups, { title, lines: [] }],
                    );
                    router.history.back();
                }}
            />
        </>
    );
}
