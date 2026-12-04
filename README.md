# tea-pos v2

A point of sale and back office for a chain of small tea stands in Indonesia, by Lykos Tech. Sellers ring up cups on their own Android phones; the owner runs the stores, the money and the team from theirs. v2 is the rebuild of tea-pos, made for **slow phones on slow connections**: every choice favours light and fast.

## The apps

| App                                | Who                  | What                                                                                                                                                     |
| ---------------------------------- | -------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Tea-POS** (`apps/seller`)        | Sellers              | The point of sale: open the day, sell, expenses, close with a cash count; their pay and claims                                                           |
| **Tea-Office** (`apps/backoffice`) | The owner and admins | Every store's day live, sales, pay periods and payouts, people and access                                                                                |
| **Chat** (`packages/chat`)         | Everyone             | Slack-style chat inside both apps: channels per store, threads, reactions, photos, and what the app says by itself (each store's weather, pay, releases) |

Both are installable web apps (PWA) with push notifications, in English and Indonesian.

## The stack

```
 phone ── Cloudflare Pages (static Vite + React apps)
              │  /api, same address (a Pages Function adds a secret header)
              ▼
          Go on Railway ── api · worker (River jobs, cron) · realtime (WebSocket hub)
              │
              ▼
          Supabase: Postgres, Google sign-in, photo storage
```

- **Apps:** Vite, React 19 with the React Compiler, TanStack Router and Query, Tailwind. One component library (`packages/ui`) and one app shell (`packages/shell`) for every app
- **API:** Go, one module (`api/`). The request and response shapes are Go structs ([Huma](https://huma.rocks)); `openapi.yaml` and the apps' TypeScript types are generated from them. SQL is written by hand and checked by [sqlc](https://sqlc.dev)
- **Jobs and live updates:** [River](https://riverqueue.com) (a queue in Postgres) for background work and schedules; Postgres `NOTIFY` and a small WebSocket hub for live updates
- **Light by design:** the first screen of each app has a size budget (`pnpm bundle-size`); heavy parts load only when opened; a benchmark runs on every release at 20× CPU slowdown and Slow 4G (`pnpm bench`)

## How it is built and shipped

- **Every change is a PR into `staging`**, squash merged. CI runs lint, types, unit and integration tests, end-to-end tests against a throwaway Postgres, a migrations dry run, and a preview of each app
- **A merge deploys staging** in order: Railway config → database migrations → the Go services at that exact commit → the apps → end-to-end tests against the deployed staging
- **A release is a PR `staging` → `main`**, merged with a merge commit and tagged `YYYY.MM.N`; production migrations wait for the owner's approval
- Every PR and deploy reports on its PR as a comment: what passed, and what to do if something broke
- Infrastructure is code: Railway services in `.railway/railway.ts`, GitHub rulesets in `.github/rulesets/`

## Running it

The apps and the API read their secrets from [Infisical](https://infisical.com), so a full local run needs access to the project. With it:

```bash
corepack enable        # pnpm comes from package.json
pnpm install
pnpm backoffice        # local Go and Tea-Office, on the staging database
pnpm seller            # the same for Tea-POS
```

Without it, the checks run anywhere:

```bash
pnpm lint
pnpm typecheck
pnpm test
```

Go's integration tests need a local Postgres 17:

```bash
TEST_DATABASE_URL=postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable \
  pnpm --filter @tea-pos/api test:integration
```

## The repository

```
api/            Go: cmd/api, cmd/worker, cmd/realtime; internal/ (contract, handlers, jobs, chat events, auth)
apps/seller     Tea-POS
apps/backoffice Tea-Office
packages/       ui, shell, chat, api-client, i18n, format, config, edge
supabase/       database migrations
.github/        CI, deploys, releases, rulesets
.railway/       Railway as code
```

How the code is organised and the rules it follows are in [`CLAUDE.md`](CLAUDE.md); each build step's plan is in `.claude/tasks/`.
