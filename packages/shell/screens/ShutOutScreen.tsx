import { $api } from "@tea-pos/api-client";
import { forgetDrafts } from "@tea-pos/api-client/leave";
import { ME_KEY, type Me } from "@tea-pos/api-client/me";
import { useT } from "@tea-pos/i18n/react";
import { useQueryClient } from "@tanstack/react-query";
import { Avatar } from "@tea-pos/ui/Avatar";
import { useEffect } from "react";

import { LogOutButton } from "../frame/Settings";
import { useApp } from "../session/AppContext";
import { showFailure } from "../session/failed";
import { signOut } from "../session/session";

/** Being let in reaches the page over the live socket; this asks too, in case the socket is down. */
const CHECK_MS = 30_000;
/** At most this often a new code: a phone's clock ahead of Go's would otherwise ask every second. */
const NEW_CODE_MIN_MS = 60_000;

/**
 * Signed in, but this app lets them in no further (task 111): in no business they show their code
 * to the owner, who types it in UAC; turned off, or with no level in this app, they ask their manager.
 * Log Out is always there; nobody is sent back to sign in.
 */
export function ShutOutScreen({ me }: { me: Me }) {
    const t = useT();
    const app = useApp();
    const queryClient = useQueryClient();
    const join = me.shut === "join";
    const code = $api.useQuery(
        "get",
        "/join-code",
        {},
        {
            enabled: join,
            // A new code once this one runs out.
            refetchInterval: (q) =>
                q.state.data
                    ? Math.max(new Date(q.state.data.until).getTime() - Date.now(), NEW_CODE_MIN_MS)
                    : false,
        },
    );
    // Nothing of the app they can no longer use stays on the phone (task 140).
    useEffect(() => {
        queryClient.removeQueries({
            predicate: (q) => q.queryKey[0] !== ME_KEY[0] && q.queryKey[1] !== "/join-code",
        });
        forgetDrafts();
    }, [queryClient]);
    useEffect(() => {
        const id = setInterval(() => {
            if (document.visibilityState === "visible")
                void queryClient.invalidateQueries({ queryKey: ME_KEY });
        }, CHECK_MS);
        return () => clearInterval(id);
    }, [queryClient]);

    const title = join
        ? t("shell.joinTitle")
        : me.shut === "off"
          ? t("shell.offTitle")
          : t("shell.appTitle").replace("{app}", app.name);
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
                    <p className="text-[15px] text-gray-700">
                        {join ? t("shell.joinBody") : t("shell.askManager")}
                    </p>
                    {join && (
                        <p
                            aria-label={digits}
                            className="py-2 text-5xl font-bold tracking-widest text-gray-900 tabular-nums"
                        >
                            {digits ? `${digits.slice(0, 3)} ${digits.slice(3)}` : "··· ···"}
                        </p>
                    )}
                </div>
                <div className="mt-auto flex justify-center">
                    <LogOutButton
                        label={t("common.logout")}
                        onClick={() => void signOut().catch((e: unknown) => showFailure(t, e))}
                    />
                </div>
            </div>
        </div>
    );
}
