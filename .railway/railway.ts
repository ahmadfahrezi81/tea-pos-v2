import { defineRailway, github, preserve, project, service } from "railway/iac";

// Production runs releases from main, staging runs merges into staging (deploy.yml). Change settings here, never in the dashboard.
export default defineRailway((ctx) => {
    const prod = ctx.isEnvironment("production");
    // Railway never deploys by itself: deploy.yml deploys each commit in order (migrations, the
    // API, then the apps) through scripts/railway-deploy.mjs. Railway can only express "no auto
    // deploy" as a trigger on a branch nobody pushes, so that is what this names. No branch at all
    // would mean the default branch, main.
    const repo = github("ahmadfahrezi81/tea-pos-v2", {
        branch: "railway-manual",
        checkSuites: false,
    });
    const replicas = { "asia-southeast1-eqsg3a": 1 };
    const build = { builder: "DOCKERFILE" as const };
    // A sleeping service drops every WebSocket.
    const deploy = { sleepApplication: false };
    // Railway manages every variable from this file: an undeclared one is removed on apply.
    // Secrets Infisical syncs in must be declared too, as preserve(), so their values are kept.
    const env = (gomemlimit: string, dbMaxConns: string) => ({
        ENV: prod ? "prod" : "staging",
        LOG_LEVEL: "info",
        GOMEMLIMIT: gomemlimit,
        // Fixed pools, as small as works: api 4 (a /me runs 4 queries at once), worker 2 (River's LISTEN
        // and its jobs; 3 on staging, with the Assistant), realtime 1 and its LISTEN: 8 of the pooler's
        // 24 (9 on staging), room for a deploy and a laptop.
        DB_MAX_CONNS: dbMaxConns,
        // The release's version (or "staging"), set by scripts/railway-deploy.mjs before each deploy.
        APP_VERSION: preserve(),
    });

    const api = service("api", {
        source: repo,
        build,
        deploy,
        start: "/app/api",
        healthcheck: "/health",
        replicas,
        // Infisical syncs these into api only; the others reference what they need.
        env: {
            ...env("200MiB", "4"),
            DATABASE_URL: preserve(),
            EDGE_SECRET: preserve(),
            SUPABASE_URL: preserve(),
            SUPABASE_PUBLISHABLE_KEY: preserve(),
            // Signs photo uploads and private reads (Storage); never leaves Go.
            SUPABASE_SECRET_KEY: preserve(),
            // PostHog: errors, the apps' events, flags. Each rules download is billed as 10 flag
            // checks (1M free a month): every 5 min is 86k.
            POSTHOG_KEY: preserve(),
            POSTHOG_FLAGS_KEY: preserve(),
            POSTHOG_FLAGS_POLL_SECONDS: "300",
            // The worker's weather (it references this; Infisical syncs into api only).
            TOMORROW_IO_API_KEY: preserve(),
            // Web Push for chat (Step 68): api hands phones the public key, the worker signs with both.
            VAPID_PUBLIC_KEY: preserve(),
            VAPID_PRIVATE_KEY: preserve(),
            // The Assistant's model (RFC: Assistant and MCP): only staging's worker reads it (task 135).
            OPENROUTER_API_KEY: preserve(),
            // The Developer chat's Monday cards (task 123): Railway's cost and PostHog's week; not read yet.
            ...(prod
                ? { RAILWAY_API_TOKEN: preserve(), POSTHOG_PERSONAL_API_KEY: preserve() }
                : {}),
            // When a release breaks older apps, its PR adds e.g. MIN_APP_VERSION: "seller@2026.11.2"
            // (426, and the app updates itself).

            // Staging only, compiled in by the build tag: the test sign-in for end-to-end tests, and
            // /mcp, whose previews ASSISTANT_SIGNING_KEY signs. The Assistant's model, hosts and daily
            // cap come from Infisical when set there (the defaults are in Go's config).
            ...(prod
                ? {}
                : {
                      GO_BUILD_TAGS: "testlogin",
                      TEST_LOGIN_KEY: preserve(),
                      ASSISTANT_SIGNING_KEY: preserve(),
                      ASSISTANT_MODELS: preserve(),
                      ASSISTANT_HOSTS: preserve(),
                      ASSISTANT_DAILY_CAP_USD: preserve(),
                  }),
        },
    });
    const realtime = service("realtime", {
        source: repo,
        build,
        deploy,
        start: "/app/realtime",
        healthcheck: "/health",
        replicas,
        env: {
            ...env("100MiB", "1"),
            DATABASE_URL: api.env.DATABASE_URL,
            EDGE_SECRET: api.env.EDGE_SECRET,
            POSTHOG_KEY: api.env.POSTHOG_KEY,
        },
    });
    const worker = service("worker", {
        source: repo,
        build,
        deploy,
        start: "/app/worker",
        replicas,
        env: {
            // Staging's worker also runs the Assistant's turns, whose tools use the database too: 3.
            ...env("100MiB", prod ? "2" : "3"),
            DATABASE_URL: api.env.DATABASE_URL,
            TOMORROW_IO_API_KEY: api.env.TOMORROW_IO_API_KEY,
            VAPID_PUBLIC_KEY: api.env.VAPID_PUBLIC_KEY,
            VAPID_PRIVATE_KEY: api.env.VAPID_PRIVATE_KEY,
            POSTHOG_KEY: api.env.POSTHOG_KEY,
            // v2's cron, its schedules per environment in internal/jobs (Schedules).
            JOBS_SCHEDULE: "on",
            // Staging only until the Assistant ships (task 135): its turns call the API's routes in
            // memory (Supabase for photos), the model, and sign previews. Production's worker has
            // no model key, so it runs no turn.
            ...(prod
                ? {}
                : {
                      OPENROUTER_API_KEY: api.env.OPENROUTER_API_KEY,
                      ASSISTANT_SIGNING_KEY: api.env.ASSISTANT_SIGNING_KEY,
                      ASSISTANT_MODELS: api.env.ASSISTANT_MODELS,
                      ASSISTANT_HOSTS: api.env.ASSISTANT_HOSTS,
                      SUPABASE_URL: api.env.SUPABASE_URL,
                      SUPABASE_PUBLISHABLE_KEY: api.env.SUPABASE_PUBLISHABLE_KEY,
                      SUPABASE_SECRET_KEY: api.env.SUPABASE_SECRET_KEY,
                  }),
        },
    });

    // Nightly dump of production to R2 at 20:00 UTC (03:00 WIB); runs, uploads, exits. Staging's data is fake.
    const backup = service("backup", {
        source: repo,
        rootDirectory: "ops/backup",
        build: { builder: "DOCKERFILE" as const },
        deploy: { cronSchedule: "0 20 * * *", restartPolicyType: "NEVER" as const },
        replicas,
        env: {
            R2_BUCKET: "tea-pos-backups",
            DATABASE_URL: preserve(),
            R2_ACCOUNT_ID: preserve(),
            R2_ACCESS_KEY_ID: preserve(),
            R2_SECRET_ACCESS_KEY: preserve(),
            HC_PING_URL: preserve(),
            APP_VERSION: preserve(),
        },
    });

    return project("tea-pos-v2", {
        resources: [api, realtime, worker, ...(prod ? [backup] : [])],
    });
});
