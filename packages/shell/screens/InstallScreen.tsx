import { useT } from "@tea-pos/i18n/react";
import { CircleCheck } from "lucide-react";

import { InstallCard } from "../frame/InstallCard";
import { useInstall } from "../lib/install";
import { useApp } from "../session/AppContext";

/** /install: the link the owner sends, and v1's block screen opens (task 115). */
export function InstallScreen() {
    const done = useInstall() === "done";
    return (
        <div className="min-h-svh flex items-center justify-center bg-gray-50">
            <div className="w-full max-w-md mx-auto p-6 flex flex-col items-center gap-8">
                {done ? <Done /> : <Offer />}
            </div>
        </div>
    );
}

function Offer() {
    const t = useT();
    const { name } = useApp();
    return (
        <>
            <div className="flex flex-col items-center gap-4 text-center">
                <AppIcon size={90} />
                <div>
                    <h1 className="text-2xl font-bold text-gray-900 mb-1">{name}</h1>
                    <p className="text-base text-gray-800">{t("install.title")}</p>
                </div>
            </div>
            <div className="w-full">
                <InstallCard />
            </div>
        </>
    );
}

/** A page cannot press Home or open the installed app, so it shows the way (task 115, item 14). */
function Done() {
    const t = useT();
    const { name } = useApp();
    return (
        <>
            <div className="flex flex-col items-center gap-3">
                <CircleCheck size={64} className="text-green-600" />
                <h1 className="text-2xl font-bold text-gray-900">{t("install.doneTitle")}</h1>
            </div>
            <ol className="w-full space-y-6 text-[18px] text-gray-900">
                <li className="flex gap-3">
                    <Step n={1} />
                    {t("install.done1")}
                </li>
                <li className="space-y-4">
                    <div className="flex gap-3">
                        <Step n={2} />
                        {t("install.done2")}
                    </div>
                    <div className="flex flex-col items-center gap-2">
                        <AppIcon size={72} />
                        <span className="text-[15px] font-medium text-gray-900">{name}</span>
                    </div>
                </li>
            </ol>
        </>
    );
}

function Step({ n }: { n: number }) {
    return (
        <span className="flex size-7 shrink-0 items-center justify-center rounded-full bg-brand text-[15px] font-semibold text-white">
            {n}
        </span>
    );
}

function AppIcon({ size }: { size: number }) {
    const { signIn } = useApp();
    if (!signIn.logo) return null;
    return <img src={signIn.logo} alt="" width={size} height={size} className="rounded-xl" />;
}
