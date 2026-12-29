import { useQueryClient, type QueryClient } from "@tanstack/react-query";
import { useT } from "@tea-pos/i18n/react";
import { useEffect, useState } from "react";

import { errorMessage } from "../session/errors";

/** What a screen waits for and did not get. */
const failed = (queryClient: QueryClient) =>
    queryClient
        .getQueryCache()
        .findAll({ type: "active" })
        .filter((q) => q.state.status === "error" && q.state.data === undefined);

/** A screen whose data did not come: says so, rather than looking empty or loading for ever. */
export function LoadFailed({ error }: { error: unknown }) {
    const t = useT();
    const queryClient = useQueryClient();
    return (
        <Failed
            message={errorMessage(t, error)}
            onRetry={() => {
                for (const q of failed(queryClient)) void q.fetch().catch(() => {});
            }}
        />
    );
}

/** What went wrong, and a big Retry. */
export function Failed({ message, onRetry }: { message: string; onRetry: () => void }) {
    const t = useT();
    return (
        <div className="bg-white rounded-2xl p-6 text-center">
            <p className="text-sm text-gray-600">{message}</p>
            <button
                onClick={onRetry}
                className="mt-4 rounded-xl bg-brand px-6 py-3 text-base font-semibold text-white active:opacity-80"
            >
                {t("common.retry")}
            </button>
        </div>
    );
}

/** A query's failure settles before the screen is judged. */
const SETTLE_MS = 400;

/** Over a screen left with grey boxes and nothing on its way: whichever screen forgot to say it failed. */
export function StuckNotice() {
    const queryClient = useQueryClient();
    const [error, setError] = useState<unknown>();
    useEffect(() => {
        let timer: ReturnType<typeof setTimeout> | undefined;
        const look = () => {
            timer = undefined;
            const waiting = queryClient
                .getQueryCache()
                .findAll({ type: "active" })
                .some((q) => q.state.status === "pending");
            const grey = document.querySelector("#shell-scroll .skeleton");
            setError(!waiting && grey ? failed(queryClient)[0]?.state.error : undefined);
        };
        const off = queryClient.getQueryCache().subscribe(() => {
            timer ??= setTimeout(look, SETTLE_MS);
        });
        return () => {
            off();
            clearTimeout(timer);
        };
    }, [queryClient]);
    return error ? (
        <div className="mb-3">
            <LoadFailed error={error} />
        </div>
    ) : null;
}
