import { api } from "@tea-pos/api-client";
import { ME_KEY, type Me } from "@tea-pos/api-client/me";
import { useT } from "@tea-pos/i18n/react";
import { useQuery, useQueryClient } from "@tanstack/react-query";
import { Avatar } from "@tea-pos/ui/Avatar";
import { useEffect, useState } from "react";

import { hideSplash } from "../lib/splash";
import { useApp } from "../session/AppContext";
import { signOut } from "../session/session";

/** How often the page asks whether an admin let them in, or back in, yet. */
const CHECK_MS = 10_000;

/**
 * Signed in, but this app lets them in no further (task 111): in no business they show their code
 * to the owner, who types it in UAC; turned off, or with no level in this app, they ask their manager.
 * Sign out is always there; nobody is sent back to sign in.
 */
export default function ShutOutScreen({ me }: { me: Me }) {
    const t = useT();
    const app = useApp();
    const queryClient = useQueryClient();
    const [leaving, setLeaving] = useState(false);
    const join = me.shut === "join";
    const code = useQuery({
        queryKey: ["join-code"],
        enabled: join,
        queryFn: async () => {
            const { data, error } = await api.GET("/join-code");
            if (error) throw error;
            return data;
        },
        // A new code once this one runs out.
        refetchInterval: (q) =>
            q.state.data
                ? Math.max(new Date(q.state.data.until).getTime() - Date.now(), 1000)
                : false,
    });
    useEffect(hideSplash, []);
    useEffect(() => {
        // Let in: /me comes back without `shut`, and the app opens.
        const id = setInterval(
            () => void queryClient.invalidateQueries({ queryKey: ME_KEY }),
            CHECK_MS,
        );
        return () => clearInterval(id);
    }, [queryClient]);

    const title =
        me.shut === "join"
            ? t("shell.joinTitle")
            : me.shut === "off"
              ? t("shell.offTitle")
              : t("shell.appTitle").replace("{app}", app.name);
    const body = me.shut === "join" ? t("shell.joinBody") : t("shell.askManager");
    const digits = code.data?.code;
    return (
        <div className="flex min-h-svh flex-col bg-gray-50 px-5 pt-[calc(env(safe-area-inset-top)+2rem)] pb-[calc(env(safe-area-inset-bottom)+1.5rem)]">
            <div className="mx-auto flex w-full max-w-(--app-max-width) flex-1 flex-col gap-6">
                <div className="flex items-center gap-3">
                    <Avatar url={me.user.avatarUrl} size={48} />
                    <div className="min-w-0">
                        <p className="truncate text-lg font-semibold text-gray-900">
                            {me.user.fullName}
                        </p>
                        <p className="truncate text-[15px] text-gray-600">{me.user.email}</p>
                    </div>
                </div>
                <div className="space-y-4 rounded-2xl bg-white p-6 text-center">
                    <p className="text-xl font-bold text-gray-900">{title}</p>
                    <p className="text-[15px] text-gray-700">{body}</p>
                    {join && (
                        <p
                            aria-label={digits}
                            className="py-2 text-5xl font-bold tracking-widest text-gray-900 tabular-nums"
                        >
                            {digits ? `${digits.slice(0, 3)} ${digits.slice(3)}` : "··· ···"}
                        </p>
                    )}
                </div>
                <div className="mt-auto">
                    <button
                        onClick={() => {
                            setLeaving(true);
                            void signOut(queryClient);
                        }}
                        disabled={leaving}
                        className="w-full rounded-2xl bg-white py-4 text-[17px] font-semibold text-gray-900 ring-1 ring-gray-200 active:bg-gray-100 disabled:opacity-60"
                    >
                        {t("common.logout")}
                    </button>
                </div>
            </div>
        </div>
    );
}
