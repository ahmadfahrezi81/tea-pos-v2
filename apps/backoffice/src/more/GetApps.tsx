import { useT } from "@tea-pos/i18n/react";
import { CopyButton } from "@tea-pos/ui/CopyButton";
import { toast } from "@tea-pos/ui/toast";
import { Share2 } from "lucide-react";

const APPS = [
    { id: "seller", name: "Tea-Seller", host: "tea-pos", port: 5174 },
    { id: "backoffice", name: "Tea-Office", host: "tea-office", port: 5173 },
    { id: "center", name: "Tea-Center", host: "tea-center", port: 5175 },
] as const;

/** Each app's address beside this one's, so staging shares staging's links (task 115). */
function address(app: (typeof APPS)[number]) {
    const { protocol, hostname, host } = location;
    if (hostname === "localhost") return `${protocol}//localhost:${app.port}`;
    return `${protocol}//${host.replace("tea-office", app.host)}`;
}

/** More → Get the apps: each app's install link, to share in WhatsApp or copy (task 115). */
export function GetApps() {
    const t = useT();
    const copied = () => toast(t("getApps.copied"), { kind: "success" });
    return (
        <div className="space-y-3">
            <p className="px-1 text-[15px] text-gray-700">{t("getApps.intro")}</p>
            {APPS.map((app) => {
                const origin = address(app);
                const link = `${origin}/install`;
                // Always Indonesian: the people it goes to read it so.
                const text = `Pasang aplikasi ${app.name}: ${link}`;
                return (
                    <div key={app.id} className="space-y-3 rounded-2xl bg-white p-4">
                        <div className="flex items-center gap-3">
                            <img
                                src={`${origin}/icons/icon-192x192.png`}
                                alt=""
                                width={48}
                                height={48}
                                className="rounded-xl"
                            />
                            <div>
                                <p className="text-[17px] font-semibold text-gray-900">
                                    {app.name}
                                </p>
                                <p className="text-[14px] text-gray-600">
                                    {t(`getApps.${app.id}`)}
                                </p>
                            </div>
                        </div>
                        <div className="grid grid-cols-2 gap-2">
                            <button
                                type="button"
                                onClick={() =>
                                    navigator.share
                                        ? void navigator.share({ text }).catch(() => {})
                                        : void navigator.clipboard
                                              .writeText(text)
                                              .then(copied, () => {})
                                }
                                className="flex items-center justify-center gap-2 rounded-xl bg-brand py-3 text-[16px] font-semibold text-white active:opacity-80"
                            >
                                <Share2 size={18} />
                                {t("getApps.share")}
                            </button>
                            <CopyButton
                                value={link}
                                size={18}
                                onCopied={copied}
                                className="flex items-center justify-center gap-2 rounded-xl bg-slate-100 py-3 text-[16px] font-semibold text-gray-900 active:opacity-80"
                            >
                                {t("getApps.copy")}
                            </CopyButton>
                        </div>
                    </div>
                );
            })}
        </div>
    );
}
