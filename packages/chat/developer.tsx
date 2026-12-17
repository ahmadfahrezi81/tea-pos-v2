import { useApp } from "@tea-pos/shell/AppContext";
import { useSlug } from "@tea-pos/shell/tenant";
import { useLocale, useT } from "@tea-pos/i18n/react";
import { useNavigate } from "@tanstack/react-router";
import { UserPlus } from "lucide-react";

import { devRows } from "./events";

/** A Developer card's lines (task 123): label left, value right; a new person has Let them in. */
export function DevCard({ m }: { m: { event?: string; data?: Record<string, unknown> } }) {
    const t = useT();
    const locale = useLocale();
    const slug = useSlug();
    const navigate = useNavigate();
    const { id: app } = useApp();
    const rows = devRows(m, t, locale);
    if (!rows?.length) return null;
    return (
        <div className="my-1 min-w-52 rounded-xl bg-white p-2.5 ring-1 ring-black/5">
            <dl className="grid grid-cols-[auto_1fr] gap-x-3 gap-y-1 text-[14px] leading-5">
                {rows.map(([label, value]) => (
                    <div key={label} className="contents">
                        <dt className="text-gray-600">{label}</dt>
                        <dd className="min-w-0 truncate font-medium text-gray-900">{value}</dd>
                    </div>
                ))}
            </dl>
            {m.event === "dev_join" && app === "backoffice" && (
                <button
                    type="button"
                    onClick={() => navigate({ to: `/${slug}/uac/add` })}
                    className="mt-2 flex h-10 w-full items-center justify-center gap-2 rounded-lg bg-brand text-[14px] font-semibold text-white active:opacity-80"
                >
                    <UserPlus size={18} />
                    {t("chat.devLetIn")}
                </button>
            )}
        </div>
    );
}
