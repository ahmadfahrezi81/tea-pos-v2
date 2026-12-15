import { useT } from "@tea-pos/i18n/react";
import { Avatar } from "@tea-pos/ui/Avatar";
import { FormFooter } from "@tea-pos/shell/FormFooter";
import { useRouter } from "@tanstack/react-router";
import { useState } from "react";

import { AccessFields } from "./PersonPage";
import { useAddPerson, useFindByCode, type Change } from "./uac";

/**
 * Adding someone (task 111): type the code on their phone, see who it is, pick their levels and
 * stores, and let them in. Their phone then opens the app by itself.
 */
export function AddPersonPage() {
    const t = useT();
    const router = useRouter();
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
                    autoFocus
                    placeholder="000 000"
                    className="w-full rounded-xl bg-gray-100 px-4 py-3 text-center text-3xl font-bold tracking-widest text-gray-900 tabular-nums placeholder:text-gray-400"
                />
                <span className="block text-sm text-gray-600">{t("uac.codeHint")}</span>
            </label>

            {found && (
                <>
                    <div className="flex items-center gap-3 rounded-2xl bg-white p-4">
                        <Avatar url={found.avatarUrl} size={44} />
                        <div className="min-w-0 flex-1">
                            <p className="truncate text-[17px] font-semibold text-gray-900">
                                {found.name}
                            </p>
                            <p className="truncate text-[15px] text-gray-600">{found.email}</p>
                        </div>
                    </div>
                    <AccessFields change={change} set={set} disabled={false} />
                    <FormFooter
                        label={t("uac.letIn")}
                        busyLabel={t("uac.saving")}
                        confirmTitle={t("uac.letInTitle").replace("{name}", found.name)}
                        note={{ title: t("uac.noteTitle"), body: t("uac.confirmBody") }}
                        onSubmit={async () => {
                            await add.mutateAsync({ ...change, code });
                            router.history.back();
                        }}
                    />
                </>
            )}
        </div>
    );
}
