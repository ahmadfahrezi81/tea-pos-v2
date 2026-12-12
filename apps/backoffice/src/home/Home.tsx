import { useT } from "@tea-pos/i18n/react";
import { useAccess, useSlug } from "@tea-pos/shell/tenant";
import { SectionLabel } from "@tea-pos/ui/SectionLabel";
import { Link } from "@tanstack/react-router";

import { AREAS } from "../areas";
import { usePayPending } from "../pay/pay";
import { SalesSummary } from "../store/SalesSummary";

/** Home: the areas outside the footer as chips, a dashed break, then how the business is doing. */
export function Home() {
    const t = useT();
    const slug = useSlug();
    // Only those who approve see what waits for them.
    const admin = useAccess().level === "admin";
    const pending = usePayPending(admin).data?.count ?? 0;
    return (
        <div className="space-y-3">
            {/* Wider than the phone: it scrolls sideways, edge to edge. */}
            <div className="-mx-4 flex gap-2 overflow-x-auto px-4 pb-1 no-scrollbar">
                {AREAS.map(({ path, labelKey, icon: Icon }) => (
                    <Link
                        key={path}
                        to={`/$tenant/${path}`}
                        params={{ tenant: slug }}
                        className="flex shrink-0 items-center gap-1.5 rounded-full bg-white px-3.5 py-2 text-[15px] font-semibold text-gray-900 active:bg-slate-100"
                    >
                        <Icon size={18} strokeWidth={2.25} className="text-brand" />
                        {t(labelKey)}
                        {/* Inside the chip: the row scrolls sideways and cuts off anything sticking out. */}
                        {path === "pay" && pending > 0 && (
                            <span
                                aria-label={t("nav.payToApprove").replace("{n}", String(pending))}
                                className="ml-0.5 flex h-6 min-w-6 items-center justify-center rounded-full bg-red-600 px-1.5 text-[13px] font-bold text-white"
                            >
                                {pending > 99 ? "99+" : pending}
                            </span>
                        )}
                    </Link>
                ))}
            </div>
            <div className="flex items-center gap-3 py-1">
                <span className="flex-1 border-t-2 border-dashed border-gray-300" />
                <SectionLabel inset={false}>{t("store.overview")}</SectionLabel>
                <span className="flex-1 border-t-2 border-dashed border-gray-300" />
            </div>
            <SalesSummary />
        </div>
    );
}
