# MyExpense

Project foundation for the MVP described in [API_SPEC.md](docs/API_SPEC.md).

## Included

- Go + Echo API with `/api/v1/health`, JSON response envelopes, CORS, security middleware, and graceful shutdown.
- Google and LINE OAuth login, verified provider identities, account linking/unlinking, and rotating access/refresh sessions. See [OAuth setup](docs/OAUTH_SETUP.md).
- Persisted profile reads/updates and account deletion requests with typed confirmation, pending-deletion status, and atomic revocation of all account sessions.
- Persisted currency, IANA timezone, language, and date-format settings with validation, partial updates, saved-format previews, and English/Thai/Lao interfaces across all pages.
- Persisted categories/subcategories with private ownership, immutable shared defaults, partial updates, concurrent cycle prevention, and deletion guards for linked expenses and children.
- Responsive React + TypeScript login page with Google and LINE sign-in links and an illustrative spending preview.
- Frontend demo dashboard at `/dashboard` with period filters, spending charts, category filtering, search, and session-only expense creation, editing, and deletion. In demo mode quick entry uses a local parser. Signed-in quick entry calls Alibaba, then requires review and atomic confirmation before saving real expenses. Signed-in dashboard summaries, charts and recent expenses use saved data; only explicit demo mode uses sample records.
- Shared frontend workspace with expenses/details, categories, reports, profile, preferences, connected accounts, and persisted monthly budgets and recurring plans. Internal navigation preserves sample changes until reload.
- PostgreSQL migrations for users, OAuth identities, settings, categories, expenses, expiring AI drafts, refresh sessions, messaging accounts, and webhook deduplication.
- pgx and Redis connection helpers, sqlc configuration and ownership-scoped starter queries.
- Alibaba Cloud Model Studio provider adapter with server-only credentials, validated responses, bounded retries, a total request timeout, and authenticated configuration/connection checks. Docker Compose, Nginx, and OpenAPI documentation.

OAuth, session, profile/account, settings, category, expense CRUD/filter, and report endpoints are implemented. The signed-in dashboard uses saved expense reports and recent transactions. Overall monthly and category budgets, income with source breakdowns, and recurring plans are persisted, with opt-in automatic recurring expense generation. AI financial queries remain unimplemented. Account deletion requests disable access and revoke all sessions; final data-erasure processing and retention policy are not implemented. Category ownership, cycle prevention, and default-category protection are enforced. Expense ownership and exact-decimal filtering are enforced. AI drafts expire after ten minutes; reviewed batch confirmation is atomic and replay-protected. PostgreSQL and Redis connectivity are checked at API startup; the health endpoint checks process liveness only.

## Prerequisites

- Go 1.24+
- Node.js 22.12+ with npm
- Docker Engine with Compose for the container stack

## Run everything with Docker

From the project root in PowerShell:

```powershell
if (-not (Test-Path .env)) { Copy-Item .env.example .env }
docker compose up --build
```

Open http://localhost:8080. API health: http://localhost:8000/api/v1/health.
Compose applies database migrations before starting the API. Database data persists in a named volume. The included database credentials and loopback bindings are for local development.

## Local development

Start supporting services and apply migrations:

```powershell
docker compose up -d postgres redis
docker compose run --rm migrate
```

Run the backend in one terminal:

```powershell
cd backend
go mod download
go run .
```

Run the frontend in another:

```powershell
cd frontend
npm ci
npm run dev
```

Open http://localhost:5173. For this mode, set the API process environment `FRONTEND_URL=http://localhost:5173` along with `DATABASE_URL`, `REDIS_URL`, and provider credentials. The login page starts the backend OAuth flow; callbacks exchange a one-time code and restore the signed-in user's profile and linked OAuth accounts. The explicit demo entry keeps sample data; signed-in dashboard data comes from the API. Vite forwards `/api` to port 8000. If changing the API port, update the proxy in `frontend/vite.config.ts` too. The backend reads process environment variables; it does not automatically load `.env`. Docker Compose loads `.env` for the API container. See [OAuth setup](docs/OAUTH_SETUP.md) for local/production callback URLs and Google/LINE console settings.

## Checks and code generation

```powershell
cd backend
go test ./...
go vet ./...
go build -o bin/api.exe .
# With sqlc installed:
sqlc generate
```

```powershell
cd frontend
npm run build
```

Migration files use golang-migrate naming. Use the Compose migration service or a locally installed migrate CLI. Generated sqlc code belongs in `backend/internal/repositories/db`.

## Frontend pages

The workspace adapts to desktop, tablet, and phone screens. Above 760px it uses sidebar navigation and expense tables. At 760px and below it uses a bottom navigation bar, an all-pages menu sheet, touch-friendly expense cards, single-column forms, and bottom-sheet dialogs. Shared buttons have visible keyboard focus, and dialogs restore focus and prevent background scrolling. Mobile layouts include safe-area spacing and 16px form inputs.

| Route | Preview behavior |
|---|---|
| `/`, `/login` | Google and LINE OAuth login, readable error states, and explicit demo workspace entry |
| `/dashboard` | Saved spending summaries, charts and recent expenses with date/category/currency filters; explicit demo mode uses samples |
| `/expenses`, `/expenses/:id` | Search, dates, amount/category filters, sorting, pagination, details, notes, saved create/edit/delete; undo is demo-only |
| `/categories` | Default read-only categories, custom categories and subcategories, cycle and reference guards |
| `/reports` | Saved daily, weekly, monthly, and summary reports with currency/category/date filters; demo mode uses sample data |
| `/profile` | Persisted name/avatar editing, read-only OAuth email, account metadata, Google/LINE linking, and typed account-deletion requests; persisted private LINE bot linking and unlinking |
| `/settings` | Persisted currency, timezone, language and date-format preferences, EN/TH/LO Settings UI, saved-format previews, retry and discard |
| `/connections` | Legacy URL; redirects to `/profile`, which contains all connected-account controls |
| `/budgets` | Overall or category monthly budgets with actual original-currency spending progress |
| `/income` | Persisted income CRUD, monthly received/spent/net totals and source breakdown; LINE supports explicit /income commands |
| `/recurring-expenses` | Persisted recurring plans; opt-in scheduler creates due expenses without duplicating dates |
| `/auth/callback` | Browser-bound application-code exchange; token held only in memory; redirect to dashboard or linked-account profile |

Google/LINE Login sessions, OAuth account linking, signed-in profile edits, saved settings, categories/subcategories, and account deletion requests are real. Signed-in expense CRUD and filtering are also real. Signed-in dashboard calculations, budgets, and recurring expenses use saved data. Recurring automation is off by default and must be enabled per plan. LINE Messaging supports real private account linking, signed webhooks, and immediate expense saving with Cancel/Edit when configured. See [Messaging setup](docs/OAUTH_SETUP.md#line-messaging-expense-bot). Signed-in reports use saved expenses. In explicit demo mode, profile edits, settings, categories, expenses, and deletion confirmations are simulations. Demo connections do not connect to a real bot. Sample expenses and calculations remain in THB with Asia/Bangkok date boundaries; profile timestamps use the saved timezone and date format. All pages follow the saved English/Thai/Lao language, including forms, dialogs, dates, and sample labels. User-entered names and notes stay unchanged. Reloading clears demo changes; real sessions, preferences, categories, and expenses are restored from the backend. Unknown routes display a not-found page.

## Structure

```text
backend/main.go                 API entry point
backend/internal/config/        Environment configuration
backend/internal/database/      PostgreSQL and Redis connection initialization
backend/internal/handlers/      HTTP routes, handlers, and responses
backend/internal/models/        Domain entities
backend/internal/repositories/  Data access adapters and generated sqlc queries
backend/internal/services/      Business use cases and dependency interfaces
backend/internal/utils/         Shared stateless helpers
backend/migrations/             Versioned SQL schema
backend/queries/                sqlc SQL inputs
frontend/src/                   React application
docs/openapi.yaml               Implemented HTTP contract
```

Keep AI and OAuth secrets on the backend. `.env` and `aiKey.txt` are ignored by Git. Configure Alibaba through the environment variables in `.env.example`; signed-in AI parsing and explicit connection checks make provider calls. Monetary API values must remain decimal strings and financial calculations belong in the backend/database.

## Alibaba Cloud Model Studio

The backend uses OpenAI-compatible Chat Completions and supports Alibaba, Gemini, and OpenAI. For OpenAI, configure `AI_PROVIDER=openai`, `AI_BASE_URL=https://api.openai.com/v1`, `AI_API_KEY` with an OpenAI API key, and `AI_MODEL` with an enabled model (for example, `gpt-4o-mini`) in `.env` for Docker Compose or process environment variables for a direct Go run. Keep the key on the backend. `AI_TIMEOUT_SECONDS` defaults to a total 30-second budget; `AI_MAX_RETRIES` defaults to two additional attempts. `AI_ENABLE_THINKING` is Alibaba-only and defaults to false. Missing a key or model disables the provider without disabling expense CRUD.

With a signed-in bearer token, GET /api/v1/ai/status checks configuration without a provider call. POST /api/v1/ai/check requires the configured frontend Origin and makes a small, potentially billable connection probe. It does not send expense data or change records. Its response contains no raw model output or credentials. See docs/openapi.yaml and section 8 of docs/API_SPEC.md for limits and error codes.

The provider adapter, connection checks, expense parsing, ten-minute review drafts, atomic confirmation, and signed-in quick entry are implemented. Financial queries remain pending. Demo quick entry stays local. Parsing saves no expenses; confirmation revalidates all rows and categories, and saves the complete batch once. Draft ownership, expiry, and concurrent replay checks are enforced in PostgreSQL. Official protocol: https://www.alibabacloud.com/help/en/model-studio/qwen-api-via-openai-chat-completions

LINE bot commands support saved settings, EN/TH/LO preferences, expense/income entry, recent expenses, categories, calendar/custom summaries with navigation, monthly budgets, and undo review. See [LINE bot commands](docs/LINE_BOT_COMMANDS.md) for syntax and limits.

LINE also supports natural English/Thai/Lao conversation, account-scoped thirty-minute follow-up context, validated intent routing to backend reports/preferences, immediate expense/income entry, and explicit review controls for edit/delete requests. Commands bypass conversational interpretation. See the natural conversation section in docs/LINE_BOT_COMMANDS.md.

Production deployment for https://myexpense.since-kid.site uses compose.production.yaml, the ignored .env.production, and host Nginx TLS configuration. See [server deployment](docs/DEPLOYMENT.md) for setup, certificates, OAuth callbacks, and updates.
