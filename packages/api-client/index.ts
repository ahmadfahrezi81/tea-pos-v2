import createFetchClient from "openapi-fetch";
import createQueryHooks from "openapi-react-query";

import type { paths } from "./schema";
import { createBrake } from "./brake";
import { noteAnswer, noteTrouble, setCheck, watchRead } from "./connection";
import { recordFailure } from "./failures";
import { leave } from "./leave";
import { APP_TAG, appTooOld, brakeTripped, setMaintenance } from "./status";

// Every app calls the API on its own address (/api, forwarded by the Cloudflare Worker): no CORS.
export const api = createFetchClient<paths>({ baseUrl: "/api" });

const brake = createBrake();
// Each request in flight: when it left, to time its way to the API and back, and, for a read, what
// ends its watches (the read limit, connection.ts's Slow) when it settles.
const inflight = new WeakMap<Request, { at: number; settle?: () => void }>();
// A read with no answer by then is stopped and counts as trouble; saves never are.
const READ_LIMIT_MS = 30_000;

/** A read's own signal (a screen left) plus the read limit; one timer, cleared when it settles. */
function limitRead(request: Request): [Request, () => void] {
    const stop = new AbortController();
    const own = request.signal;
    if (own.aborted) stop.abort(own.reason);
    else own.addEventListener("abort", () => stop.abort(own.reason), { once: true });
    const timer = setTimeout(
        () => stop.abort(new DOMException("No answer in time", "TimeoutError")),
        READ_LIMIT_MS,
    );
    const slow = watchRead();
    return [
        new Request(request, { signal: stop.signal }),
        () => {
            clearTimeout(timer);
            slow();
        },
    ];
}

/** Go's own time in a response (Server-Timing `app;dur=`), so only the way is left. */
function serverMs(response: Response): number {
    const m = /app;dur=([\d.]+)/.exec(response.headers.get("Server-Timing") ?? "");
    return m ? Number(m[1]) : 0;
}
const TOO_MANY = {
    status: 429,
    code: "too_many_requests",
    message: "Too many requests from this app",
};

api.use({
    async onRequest({ request }) {
        // Answered here, so a loop costs nothing past the phone; per address, not its query.
        const path = new URL(request.url).pathname;
        const verdict = brake(`${request.method} ${path}`);
        if (!verdict.go) {
            if (verdict.tripped) brakeTripped(path);
            await new Promise((resolve) => setTimeout(resolve, verdict.waitMs));
            return new Response(JSON.stringify(TOO_MANY), {
                status: 429,
                headers: { "Content-Type": "application/json" },
            });
        }
        request.headers.set("X-App-Version", APP_TAG);
        // A write without its action's key (useApiMutation sets one) gets its own: Go needs one.
        if (request.method !== "GET" && !request.headers.has("Idempotency-Key")) {
            request.headers.set("Idempotency-Key", crypto.randomUUID());
        }
        let settle: (() => void) | undefined;
        if (request.method === "GET") [request, settle] = limitRead(request);
        inflight.set(request, { at: performance.now(), settle });
        return request;
    },
    async onResponse({ request, response }) {
        const sent = inflight.get(request);
        sent?.settle?.();
        // Cloudflare's own answer when the API is down or too slow: the way to it fails.
        if ([502, 504, 522, 524].includes(response.status)) noteTrouble();
        else noteAnswer(sent && performance.now() - sent.at - serverMs(response));
        if (!response.ok) {
            const body = (await response
                .clone()
                .json()
                .catch(() => null)) as { code?: string; message?: string } | null;
            recordFailure({
                at: new Date().toISOString(),
                method: request.method,
                path: new URL(request.url).pathname,
                status: response.status,
                code: body?.code,
                message: body?.message,
                requestId: response.headers.get("X-Request-Id") ?? undefined,
            });
        }
        // A session that ended (expired, signed out elsewhere) sends the user to sign in again.
        if (response.status === 401 && window.location.pathname !== "/login") {
            void leave();
        }
        if (response.status === 426) appTooOld();
        if (response.status === 503) {
            const body = (await response
                .clone()
                .json()
                .catch(() => null)) as { code?: string } | null;
            if (body?.code === "maintenance") setMaintenance(true);
        } else if (response.ok) {
            setMaintenance(false);
        }
    },
    onError({ request, error }) {
        inflight.get(request)?.settle?.();
        // Cancelled by the app (a screen left before its data came): not the connection's fault.
        if ((error as Error | null)?.name === "AbortError") return;
        // No answer at all: no network, a dead connection, or the time limit.
        if (navigator.onLine) noteTrouble();
        recordFailure({
            at: new Date().toISOString(),
            method: request.method,
            path: new URL(request.url).pathname,
            message: error instanceof Error ? `${error.name}: ${error.message}` : String(error),
        });
    },
});

// While the connection is in trouble, connection.ts asks this to see whether it is back.
setCheck(() => api.GET("/health"));

// React Query hooks over the same client, e.g. $api.useQuery("get", "/health").
export const $api = createQueryHooks(api);

export type { components, paths } from "./schema";
