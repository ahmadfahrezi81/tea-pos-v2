import { useT } from "@tea-pos/i18n/react";

import { InstallCard } from "../frame/InstallCard";
import { useApp } from "../session/AppContext";

/** /install: the link the owner sends, and v1's block screen opens (task 115). */
export function InstallScreen() {
    const t = useT();
    const { name, signIn } = useApp();
    return (
        <div className="min-h-svh flex items-center justify-center bg-gray-50">
            <div className="w-full max-w-md mx-auto p-6 flex flex-col items-center gap-8">
                <div className="flex flex-col items-center gap-4 text-center">
                    {signIn.logo && (
                        <img
                            src={signIn.logo}
                            alt=""
                            width={90}
                            height={90}
                            className="rounded-xl"
                        />
                    )}
                    <div>
                        <h1 className="text-2xl font-bold text-gray-900 mb-1">{name}</h1>
                        <p className="text-base text-gray-800">{t("install.title")}</p>
                    </div>
                </div>
                <div className="w-full">
                    <InstallCard />
                </div>
            </div>
        </div>
    );
}
