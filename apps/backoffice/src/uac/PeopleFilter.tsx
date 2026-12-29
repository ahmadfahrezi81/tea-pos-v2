import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { FilterSheet, type FilterQuestion } from "@tea-pos/shell/FilterSheet";
import { rowIcon } from "@tea-pos/shell/Settings";
import { Switch } from "@tea-pos/ui/form/Switch";
import { LayoutGrid, Store, UserX } from "lucide-react";
import type { ReactNode } from "react";

import type { Person } from "./uac";

/** The levels each app offers, plus any; '' is no access (as on the person's page). */
const LEVELS = {
    seller: ["any", "member", ""],
    backoffice: ["any", "admin", "member", "guest", ""],
} as const;
type App = keyof typeof LEVELS;

export type PeopleFilter = {
    seller: (typeof LEVELS.seller)[number];
    backoffice: (typeof LEVELS.backoffice)[number];
    inactive: boolean;
};

export const NO_FILTER: PeopleFilter = { seller: "any", backoffice: "any", inactive: false };

export const isFiltered = (f: PeopleFilter) =>
    f.seller !== "any" || f.backoffice !== "any" || f.inactive;

/** The owner counts as every app's top level. */
export function matches(f: PeopleFilter, p: Person): boolean {
    if (!p.active) return f.inactive && f.seller === "any" && f.backoffice === "any";
    const level = (app: App) => (p.owner ? (app === "seller" ? "member" : "admin") : p.access[app]);
    return (
        (f.seller === "any" || level("seller") === f.seller) &&
        (f.backoffice === "any" || level("backoffice") === f.backoffice)
    );
}

const levelKey = (l: string): MessageKey => `uac.${l || "none"}` as MessageKey;

/** The filter, one app at a time: a row per app opens its levels; a switch for inactive people. */
export function PeopleFilterSheet({
    open,
    value,
    onChange,
    onClose,
}: {
    open: boolean;
    value: PeopleFilter;
    onChange: (f: PeopleFilter) => void;
    onClose: () => void;
}) {
    const t = useT();
    const question = (app: App, icon: ReactNode): FilterQuestion => ({
        key: app,
        label: t(app === "seller" ? "uac.seller" : "uac.office"),
        icon,
        value: value[app],
        choices: LEVELS[app].map((l) => ({
            value: l,
            label: t(l === "any" ? "uac.any" : levelKey(l)),
        })),
    });
    return (
        <FilterSheet
            open={open}
            onClose={onClose}
            questions={[
                question("seller", <Store {...rowIcon} />),
                question("backoffice", <LayoutGrid {...rowIcon} />),
            ]}
            onPick={(app, level) => onChange({ ...value, [app]: level })}
            onReset={isFiltered(value) ? () => onChange(NO_FILTER) : undefined}
        >
            <div className="flex items-center gap-3 py-5">
                <UserX {...rowIcon} />
                <p className="flex-1 text-[17px] font-medium text-gray-800">
                    {t("uac.showInactive")}
                </p>
                <Switch
                    on={value.inactive}
                    onChange={(inactive) => onChange({ ...value, inactive })}
                    label={t("uac.showInactive")}
                />
            </div>
        </FilterSheet>
    );
}
