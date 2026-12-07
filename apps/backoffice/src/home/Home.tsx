import { useT } from "@tea-pos/i18n/react";
import { UnderDevelopment } from "@tea-pos/shell/UnderDevelopment";
import { useSlug } from "@tea-pos/shell/tenant";
import { Link } from "@tanstack/react-router";

import { AREAS } from "../areas";

/** Home: the areas outside the footer as tiles, three a row; the dashboard comes later. */
export function Home() {
    const t = useT();
    const slug = useSlug();
    return (
        <div className="space-y-4">
            <div className="grid grid-cols-3 gap-2">
                {AREAS.map(({ path, labelKey, icon: Icon }) => (
                    <Link
                        key={path}
                        to={`/$tenant/${path}`}
                        params={{ tenant: slug }}
                        className="flex flex-col items-center gap-1.5 rounded-2xl bg-white px-2 py-4 text-[15px] font-semibold text-gray-900 active:bg-slate-100"
                    >
                        <Icon size={26} strokeWidth={2} className="text-brand" />
                        {t(labelKey)}
                    </Link>
                ))}
            </div>
            <UnderDevelopment />
        </div>
    );
}
