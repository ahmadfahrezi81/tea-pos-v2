import { formatCount, formatDateTime } from "@tea-pos/format";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { ConfirmSheet } from "@tea-pos/shell/FormFooter";
import { LoadFailed } from "@tea-pos/shell/LoadFailed";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { MenuSheet } from "@tea-pos/ui/Sheet";
import { Skeleton } from "@tea-pos/ui/Skeleton";
import { Link, useNavigate } from "@tanstack/react-router";
import { ChevronRight, MoreHorizontal, Pencil, Plus, Trash2 } from "lucide-react";
import { useState } from "react";

import { Card } from "./fields";
import { SubLine } from "./ItemRow";
import {
    useRecipe,
    useSaveRecipe,
    useSupply,
    type SupplyItem,
    type SupplyRecipe,
    type SupplyRecipeGroup,
    type SupplyRecipeLine,
} from "./supply";
import { useAmount } from "./words";

/** The groups, or a first one to start in. */
export function useGroups(recipe: SupplyRecipe | undefined): SupplyRecipeGroup[] {
    const t = useT();
    return recipe?.groups.length ? recipe.groups : [{ title: t("supply.everyCup"), lines: [] }];
}

/** What goes in a cup, in people's own lines and groups. Only in the Office. */
export function RecipeScreen() {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const { canWrite } = useAccess();
    const { data, error } = useRecipe();
    const groups = useGroups(data);
    if (error && !data) return <LoadFailed error={error} />;
    if (!data) return <Skeleton className="h-96 rounded-2xl" />;
    return (
        <div className="space-y-5">
            <p className="px-1 text-[15px] text-gray-900">{t("supply.recipeHelp")}</p>
            {groups.map((group, g) => (
                <section key={g} className="space-y-2">
                    <div className="flex items-center justify-between">
                        <SectionLabel>{group.title}</SectionLabel>
                        {canWrite && data.groups.length > 0 && <GroupMenu recipe={data} at={g} />}
                    </div>
                    <Card>
                        {group.lines.map((line, l) => (
                            <LineRow key={l} line={line} at={{ group: g, line: l }} />
                        ))}
                        {canWrite && (
                            <Link
                                to={`/${slug}/supply/recipe/line` as string}
                                search={{ group: g } as never}
                                className="flex min-h-14 items-center gap-2.5 text-[16px] font-semibold text-brand active:opacity-60"
                            >
                                <Plus size={20} strokeWidth={2.5} />
                                {t("supply.addLine")}
                            </Link>
                        )}
                        {!canWrite && group.lines.length === 0 && (
                            <p className="py-4 text-[15px] text-gray-700">{t("supply.noLines")}</p>
                        )}
                    </Card>
                </section>
            ))}
            {canWrite && data.groups.length > 0 && (
                <Link
                    to={`/${slug}/supply/recipe/group` as string}
                    className="flex min-h-14 items-center justify-center gap-2 rounded-2xl bg-white text-base font-semibold text-gray-900 active:bg-slate-50"
                >
                    <Plus size={20} strokeWidth={2.5} />
                    {t("supply.addGroup")}
                </Link>
            )}
            <NotInIt recipe={data} />
            {data.updatedBy && data.updatedAt && (
                <p className="px-1 text-sm text-gray-700">
                    {t("supply.changedBy").replace("{name}", data.updatedBy)} ·{" "}
                    {formatDateTime(data.updatedAt, locale)}
                </p>
            )}
        </div>
    );
}

/** A line as typed, and under it what the app makes of it; a tap changes it. */
function LineRow({ line, at }: { line: SupplyRecipeLine; at: { group: number; line: number } }) {
    const slug = useSlug();
    const { canWrite } = useAccess();
    const { names, says } = useLineWords(line);
    const note = !line.amount && !line.holds && !line.items?.length;
    const body = (
        <>
            <span className="min-w-0 flex-1">
                <span className="flex items-baseline justify-between gap-3 text-[16px] text-gray-900">
                    <span className={`min-w-0 wrap-anywhere ${note ? "" : "font-semibold"}`}>
                        {line.what}
                    </span>
                    <span className="max-w-[50%] shrink-0 text-right font-bold">{line.amount}</span>
                </span>
                {names && <SubLine>{names}</SubLine>}
                {says && <SubLine>{says}</SubLine>}
            </span>
            {canWrite && <ChevronRight size={20} className="shrink-0 text-gray-600" />}
        </>
    );
    const row = "flex min-h-14 items-center gap-2 py-3";
    return canWrite ? (
        <Link
            to={`/${slug}/supply/recipe/line` as string}
            search={at as never}
            className={`${row} active:opacity-60`}
        >
            {body}
        </Link>
    ) : (
        <div className={row}>{body}</div>
    );
}

/** Which items a line is, when it does not say so itself, and what the app makes of its amounts. */
function useLineWords({ what, items = [], cups, grams, again }: SupplyRecipeLine) {
    const t = useT();
    const locale = useLocale();
    const amount = useAmount();
    const mine = useSupply().data?.items.filter((i) => items.includes(i.id)) ?? [];
    const units = new Set(mine.map((i) => i.unit));
    const same = mine.length === 1 && mine[0]!.name.toLowerCase() === what.toLowerCase();
    const one = units.size === 1 ? amount(1, mine[0]!.unit) : t("supply.oneOf");
    const about = [
        cups &&
            t(cups === 1 ? "supply.aboutCup" : "supply.aboutCups")
                .replace("{one}", one)
                .replace("{n}", formatCount(cups)),
        grams && t("supply.cupTakes").replace("{n}", grams.toLocaleString(locale)),
    ]
        .filter(Boolean)
        .join(". ");
    return {
        names: same ? "" : mine.map((i) => i.name).join(", "),
        says: again
            ? t("supply.lineAgain")
            : about
              ? items.length
                  ? about
                  : `${about}. ${t("supply.lineLoose")}`
              : items.length
                ? t("supply.lineLearned")
                : "",
    };
}

/** What sells by the cup and has no amount here: the stock checks work it out. */
function NotInIt({ recipe }: { recipe: SupplyRecipe }) {
    const t = useT();
    const lines = recipe.groups.flatMap((g) => g.lines);
    const known = (i: SupplyItem) =>
        lines.some((l) => l.items?.includes(i.id) && (i.unit === "gram" ? l.grams : l.cups));
    const missing = useSupply().data?.items.filter((i) => i.products?.length && !known(i)) ?? [];
    if (!missing.length) return null;
    return (
        <p className="px-1 text-[15px] text-gray-900">
            {t("supply.notInRecipe").replace("{items}", missing.map((i) => i.name).join(", "))}
        </p>
    );
}

function GroupMenu({ recipe, at }: { recipe: SupplyRecipe; at: number }) {
    const t = useT();
    const slug = useSlug();
    const navigate = useNavigate();
    const save = useSaveRecipe();
    const [menu, setMenu] = useState(false);
    const [removing, setRemoving] = useState(false);
    const group = recipe.groups[at]!;
    return (
        <>
            <button
                type="button"
                onClick={() => setMenu(true)}
                aria-label={`${t("supply.moreActions")}, ${group.title}`}
                className="-my-2 flex size-11 items-center justify-center text-gray-900 active:opacity-60"
            >
                <MoreHorizontal size={22} />
            </button>
            <MenuSheet
                open={menu}
                onClose={() => setMenu(false)}
                label={t("supply.moreActions")}
                rows={[
                    {
                        icon: Pencil,
                        label: t("supply.renameGroup"),
                        onClick: () =>
                            void navigate({
                                to: `/${slug}/supply/recipe/group`,
                                search: { group: at } as never,
                            }),
                    },
                    {
                        icon: Trash2,
                        label: t("supply.removeGroup"),
                        danger: true,
                        onClick: () => setRemoving(true),
                    },
                ]}
            />
            <ConfirmSheet
                open={removing}
                title={t("supply.removeItemTitle").replace("{item}", group.title)}
                message={t("supply.removeGroupBody")}
                emoji="receipt"
                tone="red"
                label={t("supply.removeGroup")}
                onConfirm={async () => {
                    await save(
                        recipe,
                        recipe.groups.filter((_, i) => i !== at),
                    );
                    setRemoving(false);
                }}
                onError={() => setRemoving(false)}
                onCancel={() => setRemoving(false)}
            />
        </>
    );
}
