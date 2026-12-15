import type { MessageKey } from "@tea-pos/i18n";
import { useT } from "@tea-pos/i18n/react";
import { Avatar } from "@tea-pos/ui/Avatar";
import { Panel } from "@tea-pos/ui/Panel";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { HeaderTitle } from "@tea-pos/shell/HeaderActions";
import { rowIcon, SettingsGroup, SettingsRow } from "@tea-pos/shell/Settings";
import { useSlug, useTenant } from "@tea-pos/shell/tenant";
import { useNavigate, useRouter, useSearch } from "@tanstack/react-router";
import { LayoutGrid, Store } from "lucide-react";
import { useState } from "react";

import { AppLevels, StoreChecks } from "./PersonPage";
import { APP_LABEL, APPS, useAddPerson, useFindByCode, type Change } from "./uac";

/**
 * Adding someone (task 111): type the code on their phone, see who it is, then set their apps and
 * stores as on their own page (each on a sub page, `?part=`), and let them in.
 */
export function AddPersonPage() {
    const t = useT();
    const slug = useSlug();
    const router = useRouter();
    const navigate = useNavigate();
    const stores = useTenant()?.tenant.stores ?? [];
    const part = useSearch({ strict: false, select: (s) => (s as { part?: string }).part });
    const find = useFindByCode();
    const add = useAddPerson();
    const [code, setCode] = useState("");
    const [change, setChange] = useState<Change>({
        access: { seller: "member", backoffice: "", chat: "" },
        storeIds: [],
        active: true,
    });
    const set = (next: Partial<Change>) => setChange((c) => ({ ...c, ...next }));
    const found = find.data;

    const type = (raw: string) => {
        const next = raw.replace(/\D/g, "").slice(0, 6);
        setCode(next);
        if (next === code) return;
        find.reset();
        if (next.length === 6) find.mutate({ code: next });
    };

    // A sub page: what is picked here shows on the rows when they go back.
    if (found && (part === "apps" || part === "stores")) {
        const Fields = part === "apps" ? AppLevels : StoreChecks;
        return (
            <>
                <HeaderTitle>{t(part === "apps" ? "uac.apps" : "uac.stores")}</HeaderTitle>
                <Panel>
                    <Fields change={change} set={set} disabled={false} />
                </Panel>
                <FormFooter label={t("uac.done")} onSubmit={() => router.history.back()} />
            </>
        );
    }

    const level = (app: (typeof APPS)[number]) =>
        `${t(APP_LABEL[app])}: ${t(`uac.${change.access[app] || "none"}` as MessageKey)}`;
    return (
        <div className="space-y-4">
            <label className="block space-y-2 rounded-2xl bg-white p-4">
                <span className="block text-[15px] font-medium text-gray-900">
                    {t("uac.codeLabel")}
                </span>
                <input
                    value={code.length > 3 ? `${code.slice(0, 3)} ${code.slice(3)}` : code}
                    onChange={(e) => type(e.target.value)}
                    inputMode="numeric"
                    autoComplete="one-time-code"
                    autoFocus={!found}
                    placeholder="000 000"
                    className="w-full rounded-xl bg-gray-100 px-4 py-3 text-center text-3xl font-bold tracking-widest text-gray-900 tabular-nums placeholder:text-gray-400"
                />
                <span className="block text-sm text-gray-600">{t("uac.codeHint")}</span>
            </label>

            {found && (
                <>
                    <div className="flex items-center gap-3 rounded-2xl bg-white p-3">
                        <Avatar url={found.avatarUrl} size={48} />
                        <div className="min-w-0 flex-1 text-sm text-gray-900">
                            <p className="truncate text-lg font-semibold leading-tight">
                                {found.name}
                            </p>
                            <p className="truncate">{found.email}</p>
                        </div>
                    </div>
                    <SettingsGroup>
                        <SettingsRow
                            icon={<LayoutGrid {...rowIcon} />}
                            label={t("uac.apps")}
                            sublabel={APPS.map(level).join(" · ")}
                            to={`/${slug}/uac/add`}
                            search={{ part: "apps" }}
                        />
                        <SettingsRow
                            icon={<Store {...rowIcon} />}
                            label={t("uac.stores")}
                            sublabel={
                                stores
                                    .filter((s) => change.storeIds.includes(s.id))
                                    .map((s) => s.name)
                                    .join(", ") || t("uac.noStores")
                            }
                            to={`/${slug}/uac/add`}
                            search={{ part: "stores" }}
                        />
                    </SettingsGroup>
                    <FormFooter
                        label={t("uac.letIn")}
                        busyLabel={t("uac.saving")}
                        confirmTitle={t("uac.letInTitle").replace("{name}", found.name)}
                        note={{ title: t("uac.noteTitle"), body: t("uac.confirmBody") }}
                        onSubmit={async () => {
                            await add.mutateAsync({ ...change, code });
                            // Their page next: commission, claims and bank are set there.
                            void navigate({
                                to: "/$tenant/uac/$userId",
                                params: { tenant: slug, userId: found.id },
                                replace: true,
                            });
                        }}
                    />
                </>
            )}
        </div>
    );
}
