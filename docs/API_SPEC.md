# MyExpense — Final API Specification

**Version:** 1.2  
**Status:** MVP Technical Blueprint

## 1. Technology Stack

| Component | Technology |
|---|---|
| Backend | Go + Echo |
| Frontend | React + TypeScript |
| Database | PostgreSQL |
| Database Access | pgx + sqlc |
| Cache | Redis |
| AI Provider | Alibaba Cloud Model Studio |
| AI Protocol | OpenAI-compatible API |
| Authentication | Google OAuth 2.0 / OIDC + LINE Login |
| Messaging | LINE Messaging API |
| API Documentation | OpenAPI 3.x |
| Architecture | Clean Architecture |
| Deployment | Docker + Nginx |

### AI Provider Configuration

| Configuration | Value |
|---|---|
| Provider | Alibaba Cloud Model Studio |
| Region | Singapore |
| Base URL | `https://ws-gye7286dcn658fcf.ap-southeast-1.maas.aliyuncs.com/compatible-mode/v1` |
| API Endpoint | `/chat/completions` |
| Authentication | Bearer API Key |
| Model | Configurable through environment variables |

The backend must communicate with Alibaba Cloud Model Studio using its OpenAI-compatible API. Do not integrate the OpenAI API directly.

### Environment Variables

```env
# Application
APP_NAME=MyExpense
APP_ENV=development
API_PORT=8000

# Database
DATABASE_URL=postgres://user:password@postgres:5432/myexpense

# Redis
REDIS_URL=redis://redis:6379

# AI - Alibaba Cloud Model Studio
AI_PROVIDER=alibaba
AI_BASE_URL=https://ws-gye7286dcn658fcf.ap-southeast-1.maas.aliyuncs.com/compatible-mode/v1
AI_API_KEY=
AI_MODEL=
AI_TIMEOUT_SECONDS=30
AI_MAX_RETRIES=2
AI_ENABLE_THINKING=false

# Google OAuth
GOOGLE_CLIENT_ID=
GOOGLE_CLIENT_SECRET=
GOOGLE_REDIRECT_URI=

# LINE Login OAuth
LINE_LOGIN_CHANNEL_ID=
LINE_LOGIN_CHANNEL_SECRET=
LINE_LOGIN_REDIRECT_URI=

# LINE Messaging API
LINE_MESSAGING_CHANNEL_ID=
LINE_MESSAGING_ACCESS_TOKEN=
LINE_MESSAGING_SECRET=

# Frontend
FRONTEND_URL=http://localhost:5173
```

Never expose AI or OAuth secrets to the frontend.

`AI_MODEL` must contain the exact model identifier enabled for the Alibaba Cloud workspace.

---

## 2. General API Standards

Base path: `/api/v1`

- JSON request and response.
- UTC timestamps in storage.
- User-facing dates follow configured IANA timezone.
- Monetary values use decimal strings, never floating-point numbers.
- All user-owned records must be scoped to authenticated `user_id`.
- Use PostgreSQL transactions for multi-record operations.
- Support idempotency for operations that may be retried.
- Validate resource ownership on every user-specific endpoint.
- Document endpoints through OpenAPI 3.x.

### Standard Success Response

```json
{
  "success": true,
  "message": "Operation successful",
  "data": {},
  "errors": null
}
```

### Standard Error Response

```json
{
  "success": false,
  "message": "Validation failed",
  "data": null,
  "errors": [
    {
      "field": "amount",
      "code": "INVALID_AMOUNT",
      "message": "Amount must be greater than zero"
    }
  ]
}
```

---

## 3. Authentication — OAuth Only

MyExpense supports two authentication methods:

1. Google OAuth / OpenID Connect
2. LINE Login

There is no email/password registration or login in the MVP.

### OAuth Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/auth/oauth/{provider}/authorize` | Start OAuth login |
| GET | `/auth/oauth/{provider}/callback` | Provider callback |
| POST | `/auth/oauth/exchange` | Exchange one-time authorization code |
| POST | `/auth/refresh` | Refresh access token |
| POST | `/auth/logout` | Logout |
| GET | `/auth/me` | Get authenticated user |

Supported providers: `google`, `line`.

### Registration and Login Flow

1. User chooses Google or LINE.
2. Backend redirects to the selected OAuth provider.
3. Provider authenticates the user.
4. Backend validates OAuth state and identity token.
5. Backend looks up `provider + provider_subject`.
6. If the identity exists, log in the existing MyExpense account.
7. If it does not exist, automatically create a new MyExpense user and OAuth identity.
8. Initialize default settings and categories for new users.
9. Return a one-time authorization code to the frontend.
10. Frontend exchanges the code for a MyExpense session.

No separate registration form is required for OAuth users.

### Security

- Authorization Code Flow.
- PKCE S256.
- Validate OAuth state and OIDC nonce.
- Validate issuer, audience, signature and expiration.
- Store temporary OAuth transactions in Redis.
- One-time authorization codes with short expiration.
- Refresh token stored as a hash and rotated.
- Refresh token delivered through Secure, HttpOnly cookie.
- Never automatically merge accounts based on matching email.
- Linking another provider requires an authenticated existing session.

### Token Configuration

| Token | Lifetime |
|---|---|
| Access token | 15 minutes |
| Refresh token | 30 days |

### Additional Authentication Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/users/me/oauth-accounts` | List linked OAuth accounts |
| POST | `/users/me/oauth-accounts/{provider}/authorize` | Start linking another provider |
| DELETE | `/users/me/oauth-accounts/{provider}` | Unlink provider, subject to account recovery safeguards |

---

## 4. User Management

All endpoints require authentication.

| Method | Endpoint | Description |
|---|---|---|
| GET | `/users/me` | Get profile |
| PATCH | `/users/me` | Update profile |
| DELETE | `/users/me` | Request account deletion |

User fields include:

- `id`
- `display_name`
- `email`
- `avatar_url`
- `status`
- `created_at`
- `updated_at`

### Implemented Profile and Account Contract

`GET /users/me` returns the authenticated account's profile in the standard response envelope. It never accepts a user ID from the client.

`PATCH /users/me` accepts either or both editable fields:

```json
{
  "display_name": "My name",
  "avatar_url": "https://example.com/avatar.png"
}
```

- Display names are trimmed, must contain 1–80 Unicode characters, and must not contain control characters.
- Avatar URLs must be HTTPS URLs of at most 2048 characters without embedded credentials or a fragment. An empty string clears the avatar.
- Email is supplied by OAuth and is read-only. Account ID, status, and timestamps are also read-only.
- Unknown fields, malformed JSON, and empty updates return field-level validation errors.
- Successful updates return HTTP 200 with the persisted profile and updated `updated_at`. Later OAuth sign-ins preserve user-edited display names and avatars.

`DELETE /users/me` requests account deletion with explicit confirmation:

```json
{
  "confirmation": "DELETE"
}
```

- A successful request returns HTTP 202 and its `user_id`, `status: pending_deletion`, and `requested_at` in `data`.
- The account status and deletion-request timestamp are persisted, and every refresh session is revoked in one transaction. The current refresh cookie is cleared.
- Access tokens, refresh tokens, and future OAuth sign-ins cannot access a pending-deletion account. Other users remain unaffected.
- This endpoint requests deletion; it does not immediately erase financial records or OAuth identities. Final erasure processing and retention policy are outside this module.
- Profile/account mutations require the authenticated bearer token and an exact allowed frontend Origin.

---

## 5. User Settings

| Method | Endpoint | Description |
|---|---|---|
| GET | `/settings` | Get settings |
| PATCH | `/settings` | Update settings |

Example:

```json
{
  "currency": "THB",
  "timezone": "Asia/Bangkok",
  "language": "en",
  "date_format": "DD/MM/YYYY"
}
```

Rules:

- Default timezone: `Asia/Bangkok`.
- Default currency: `THB`.
- Default language: `en`.
- Currency changes must not rewrite historical transactions.
- Preserve original transaction currency and amount.

### Implemented Settings Contract

- `GET /settings` returns the authenticated user's saved settings. Defaults are THB, Asia/Bangkok, English (`en`), and `DD/MM/YYYY`. A missing settings row is initialized for an existing active account.
- `PATCH /settings` accepts any nonempty subset of `currency`, `timezone`, `language`, and `date_format`. Unknown fields and invalid JSON are rejected. All fields are validated before saving; an invalid field prevents the entire update.
- Supported currencies are `THB`, `LAK` (Lao kip), `USD`, `EUR`, `JPY`, and `SGD`. Currency codes are trimmed and normalized to uppercase.
- Timezones are validated against IANA timezone data, including `UTC`. Empty values, invalid identifiers, and the host-dependent `Local` value are rejected.
- Languages are `en`, `th`, and `lo`, normalized to lowercase. All frontend pages, forms, dialogs, dates, and sample labels follow the saved English/Thai/Lao language. User-entered names and notes stay unchanged.
- Date formats are `DD/MM/YYYY`, `MM/DD/YYYY`, and `YYYY-MM-DD`. Frontend date previews and profile timestamps use the saved timezone, format, and Gregorian calendar.
- Successful updates return HTTP 200 with the complete persisted settings in the standard response envelope. Other users' settings and all historical expenses remain untouched.
- GET requires authentication. PATCH also requires the exact configured frontend Origin. Pending-deletion or disabled accounts cannot access or update settings.
- The frontend restores saved settings after reload, offers discard/retry behavior, and keeps demo-mode changes separate from real accounts.

---

## 6. Expense Management

| Method | Endpoint | Description |
|---|---|---|
| POST | `/expenses` | Create expense |
| GET | `/expenses` | List expenses |
| GET | `/expenses/{id}` | Get expense |
| PATCH | `/expenses/{id}` | Update expense |
| DELETE | `/expenses/{id}` | Delete expense |
| POST | `/expenses/undo` | Planned; server-side undo is not implemented |

### Create Expense

`POST /expenses`

```json
{
  "amount": "120.50",
  "currency": "THB",
  "description": "Lunch",
  "category_id": "uuid",
  "expense_date": "2026-11-05T12:30:00+07:00",
  "notes": "Lunch with colleagues"
}
```

### List Expenses

`GET /expenses`

Query parameters:

| Parameter | Description |
|---|---|
| `page` | Page number |
| `limit` | Page size |
| `start_date` | Start date |
| `end_date` | End date |
| `category_id` | Category filter |
| `currency` | Currency filter |
| `min_amount` | Minimum amount |
| `max_amount` | Maximum amount |
| `search` | Description and notes search |
| `sort_by` | Date or amount |
| `sort_order` | ASC or DESC |

---

### Implemented Expense Rules

- Signed-in Expenses list/detail pages and CRUD endpoints use PostgreSQL. Demo mode remains session-only. The signed-in dashboard, budgets, and recurring plans use saved data. Only explicit demo mode uses sample previews.
- Every read and mutation is scoped to the authenticated owner; foreign or malformed expense IDs return 404. Shared/default categories or owned categories can be assigned.
- Amounts are positive decimal strings with up to 16 integer digits and 4 decimal places. They are stored and filtered exactly; no floating-point calculations or automatic currency conversion. Supported currencies include LAK.
- Description is trimmed and contains 1–200 characters; notes allow up to 2000 characters. PATCH preserves omitted fields; empty notes clears them.
- Dates accept RFC3339 timestamps with a timezone or YYYY-MM-DD, which resolves to midnight in the saved timezone. Editing unrelated fields in the frontend preserves the original timestamp.
- GET returns data.items, data.total, data.page, and data.limit. Page defaults to 1; limit defaults to 20 and is capped at 100.
- Filters combine with AND. Category filtering matches the exact category ID. Date bounds are inclusive calendar dates in the saved timezone, including daylight-saving changes. Min/max amounts are inclusive. Search matches a literal case-insensitive substring of description and notes.
- Sort by date (default) or amount, ASC or DESC (default); the expense ID provides a stable tie-breaker. Unknown/malformed/duplicate query parameters return 400.
- Delete is permanent and requires frontend confirmation. Saved expenses do not expose the demo Undo action; server-side undo remains planned.

---

## 7. Category Management

Support parent categories and subcategories.

| Method | Endpoint | Description |
|---|---|---|
| GET | `/categories` | List categories |
| POST | `/categories` | Create category |
| GET | `/categories/{id}` | Get category |
| PATCH | `/categories/{id}` | Update category |
| DELETE | `/categories/{id}` | Delete category |

Example:

```json
{
  "name": "Food",
  "parent_id": null,
  "icon": "utensils",
  "color": "#F59E0B"
}
```

Rules:

- Users can manage their own categories.
- Default system categories are read-only.
- Prevent circular category relationships, including concurrent changes.
- Category names contain 1–50 characters and are unique ignoring case across the current user’s categories and shared defaults.
- Lists contain only shared defaults and the authenticated user’s categories. Foreign category IDs return 404.
- PATCH accepts a nonempty subset of `name`, `parent_id`, `icon`, and `color`. Omitted fields are preserved; explicit `parent_id: null` moves a category to the root.
- Colors use six-digit hex notation; icons use lowercase letters, numbers, and hyphens (maximum 40 characters).
- Deletion returns 409 if expenses or child categories reference the category. Reassign them first; no cascading deletion.
- These category endpoints and signed-in category screens are implemented with PostgreSQL persistence. Demo mode remains session-only.
- Do not delete categories referenced by expenses without reassignment or an explicit deletion policy.

---

## 8. AI Integration — Alibaba Cloud Model Studio

### 8.1 Provider Configuration

MyExpense uses Alibaba Cloud Model Studio as its AI provider.

| Property | Configuration |
|---|---|
| Provider | Alibaba Cloud Model Studio |
| Region | Singapore (`ap-southeast-1`) |
| API Base URL | `https://ws-gye7286dcn658fcf.ap-southeast-1.maas.aliyuncs.com/compatible-mode/v1` |
| API Protocol | OpenAI-compatible |
| API Endpoint | `/chat/completions` |
| Authentication | Bearer API Key |
| Model | Configurable via `AI_MODEL` |

Full endpoint:

```http
POST https://ws-gye7286dcn658fcf.ap-southeast-1.maas.aliyuncs.com/compatible-mode/v1/chat/completions
```

Headers:

```http
Authorization: Bearer {AI_API_KEY}
Content-Type: application/json
```

### 8.2 Backend Integration Requirements

- Use the OpenAI-compatible Chat Completions interface.
- Use the configured `AI_BASE_URL`.
- Use `AI_API_KEY` for authentication.
- Use `AI_MODEL` for model selection.
- Keep API credentials exclusively on the backend.
- Configure timeout and retry limits.
- Validate all model responses before using them.
- Do not couple business logic directly to Alibaba SDK types.

### Implemented Provider Integration

- The Alibaba adapter implements the internal Provider interface in repositories/alibaba_provider.go; services do not import vendor SDK types.
- AI_API_KEY and AI_MODEL must both be set to enable the provider. Missing either leaves AI disabled while the rest of the app runs. Invalid provider, URL, timeout, retry, or thinking settings fail configuration validation without exposing values.
- AI_BASE_URL must use HTTPS on an Alibaba workspace or supported DashScope host, with the /compatible-mode/v1 path. Redirects are never followed.
- AI_TIMEOUT_SECONDS is the total budget across requests, retries, and backoff (1–120 seconds; default 30). AI_MAX_RETRIES is the number of additional attempts (0–5; default 2).
- Retry transient transport failures, HTTP 408/429/500/502/503/504 with exponential backoff and jitter. Respect Retry-After within the request budget; delays over 120 seconds return the upstream failure immediately. Configuration and authentication failures are not retried.
- AI_ENABLE_THINKING defaults to false. JSON-object mode requires a JSON instruction and disabled thinking; unsupported combinations are rejected before calling Alibaba.
- Requests are limited to 32 messages, 64 KiB of text, and at most 8192 output tokens (4096 by default). Responses are limited to 1 MiB and one nonempty assistant completion with finish_reason stop. Truncated output, refusals, tool calls, and malformed output are rejected. JSON-object mode also validates the returned JSON object; business-schema validation belongs to the parser service.
- Authenticated GET /ai/status reports configuration only without calling Alibaba. Authenticated POST /ai/check makes a potentially billable fixed minimal probe, validates its response, and returns only connection success. It requires the configured Origin and has a separate local rate limit. Neither endpoint accepts an arbitrary user prompt or changes expenses.
- API errors use AI_CONFIGURATION_ERROR, AI_UNAVAILABLE, AI_RATE_LIMITED, AI_TIMEOUT, or AI_INVALID_RESPONSE; provider error bodies, credentials, and prompt contents are never returned or logged.
- Expense parsing, expiring review drafts, atomic confirmation, and signed-in frontend quick entry are implemented. Only explicitly confirmed and revalidated rows are saved; AI does not write expense records directly. Financial query interpretation remains pending.
- Protocol reference: [Alibaba OpenAI-compatible Chat](https://www.alibabacloud.com/help/en/model-studio/qwen-api-via-openai-chat-completions).

### 8.3 Internal AI Architecture

```text
internal/
  application/
    ai/
      parse_expense.go
      interpret_query.go

  infrastructure/
    ai/
      provider.go
      alibaba/
        client.go
        expense_parser.go
        query_interpreter.go
```

Define an internal provider interface:

```go
type AIProvider interface {
    ChatCompletion(
        ctx context.Context,
        request ChatRequest,
    ) (*ChatResponse, error)
}
```

Expense parsing and query interpretation must depend on this internal interface.

This allows future provider replacement without rewriting business logic.

### 8.4 AI Features

| Feature | Description |
|---|---|
| Expense Parsing | Extract expense information from natural language |
| Multiple Expense Parsing | Extract multiple transactions from one message |
| Category Suggestion | Suggest an existing expense category |
| Financial Query Interpretation | Interpret financial questions |
| Chat Assistant | Explain expense summaries and trends |

### 8.5 AI Expense Parsing Flow

```text
User Message
     |
     v
Backend /ai/parse
     |
     v
Alibaba Cloud Model Studio
     |
     v
Structured AI Response
     |
     v
Backend Validation
     |
     v
Match User Categories
     |
     v
Expense Draft
     |
     v
User Confirmation
     |
     v
PostgreSQL Transaction
     |
     v
Saved Expenses
```

AI must never directly insert, update or delete financial records.

### 8.6 Expected AI Output

```json
{
  "expenses": [
    {
      "description": "Lunch",
      "amount": "80.00",
      "currency": "THB",
      "category_name": "Food",
      "expense_date": "2026-11-05"
    },
    {
      "description": "Coffee",
      "amount": "60.00",
      "currency": "THB",
      "category_name": "Food",
      "expense_date": "2026-11-05"
    },
    {
      "description": "Taxi",
      "amount": "120.00",
      "currency": "THB",
      "category_name": "Transport",
      "expense_date": "2026-11-05"
    }
  ]
}
```

### 8.7 AI Validation Rules

Backend must validate:

- JSON structure and required fields.
- Positive monetary amounts.
- Decimal precision.
- ISO currency codes supported by the application.
- Valid expense dates.
- Category existence and ownership.
- Missing or ambiguous values.
- Maximum number of expenses per request.

If information is ambiguous, return a draft with unresolved fields or ask the user for clarification.

Do not invent amounts, dates or currencies.

### 8.8 AI Error Handling

| Error | Backend Behavior |
|---|---|
| Invalid API key | Return AI provider configuration error |
| Model unavailable | Retry within configured limits |
| Rate limit | Exponential backoff |
| Timeout | Return AI timeout error |
| Invalid JSON | Reject response and optionally retry |
| Invalid structured output | Reject response |
| Provider unavailable | Return controlled service error |

Do not expose provider credentials or raw internal errors to clients.

### 8.9 AI Financial Safety

AI is responsible for language understanding and data extraction only.

PostgreSQL/backend is responsible for:

- Expense totals.
- Daily, weekly and monthly calculations.
- Category totals.
- Budget calculations.
- Currency conversion.
- Financial comparisons.

AI may interpret a financial question, but the backend must execute the query and calculate authoritative results.

Never allow unrestricted SQL generated by AI.

---

## 9. AI API Endpoints

These endpoints are part of MyExpense's own backend API. They do not expose Alibaba Cloud credentials or provider endpoints to the frontend.

| Method | Endpoint | Description |
|---|---|---|
| POST | `/ai/parse` | Parse expense text |
| POST | `/ai/confirm` | Confirm and save expense drafts |
| POST | `/ai/query` | Planned: interpret financial questions |

### POST `/ai/parse`

Request:

```json
{
  "message": "Lunch 80, coffee 60 and taxi 120",
  "source": "web"
}
```

Response:

```json
{
  "success": true,
  "message": "Expenses parsed successfully",
  "data": {
    "draft_id": "uuid",
    "expenses": [
      {
        "description": "Lunch",
        "amount": "80.00",
        "currency": "THB",
        "suggested_category": "Food",
        "expense_date": "2026-11-05"
      },
      {
        "description": "Coffee",
        "amount": "60.00",
        "currency": "THB",
        "suggested_category": "Food",
        "expense_date": "2026-11-05"
      },
      {
        "description": "Taxi",
        "amount": "120.00",
        "currency": "THB",
        "suggested_category": "Transport",
        "expense_date": "2026-11-05"
      }
    ],
    "requires_confirmation": true
  },
  "errors": null
}
```

### Implemented Parse and Review Rules

- POST /ai/parse accepts message (1–4000 characters) and optional source: web. Source is metadata only; session authentication controls ownership.
- The backend supplies the user's default currency, timezone, current local date, and up to 200 visible category names. If currency/date is omitted, the model is instructed to use those defaults. Missing or ambiguous values remain null, not invented.
- Returns one to ten draft rows with nullable fields, resolved category_id when matched, unresolved_fields, expires_at, timezone, and requires_confirmation: true. No financial records are inserted by parse.
- Every model row must contain exactly description, amount, currency, suggested_category, expense_date, and notes, with string or null values. Decimal amounts retain their exact string precision. Malformed output and invalid supplied fields are rejected.
- Signed-in quick entry on Dashboard and Expenses calls Alibaba and opens an editable review dialog. Missing fields must be completed before confirmation; unwanted rows may be removed. Demo mode keeps its local parser and never calls AI.
- Drafts are stored in PostgreSQL by migration 000004_ai_expense_drafts and are valid for ten minutes. Source messages are not stored in drafts. Draft rows are logically expired at that time; on each parse, up to 100 drafts expired for more than a day are purged opportunistically. This is not a scheduled retention job.
- Confirmation requires one to ten complete rows, no more than the original count. Users may correct all fields. Backend validation is shared with normal expense CRUD.
- Date-only confirmation values use the draft's captured timezone. Every category must still be shared or owned by the authenticated user.
- Inserts and marking the draft confirmed happen in one transaction. Invalid fields or categories, SQL failures, expiry during confirmation, and concurrent confirmations cannot leave partial or duplicate expense batches.
- Missing or foreign drafts return 404; expired drafts return 410; already-confirmed drafts return 409. After a lost response, retrying confirmation cannot duplicate records; refresh the saved expenses list.
- Parse has a separate per-process/IP limit (burst three; one token every ten seconds), and confirmation uses the existing mutation rate limit. Both require a valid session and the configured frontend Origin. Confirmation does not call the AI provider.

### POST `/ai/confirm`

Request:

```json
{
  "draft_id": "uuid",
  "expenses": [
    {
      "description": "Lunch",
      "amount": "80.00",
      "currency": "THB",
      "category_id": "uuid",
      "expense_date": "2026-11-05"
    },
    {
      "description": "Coffee",
      "amount": "60.00",
      "currency": "THB",
      "category_id": "uuid",
      "expense_date": "2026-11-05"
    }
  ]
}
```

Backend responsibilities:

1. Validate draft ownership and expiration.
2. Validate all fields.
3. Validate category ownership.
4. Save all expenses in one database transaction.
5. Prevent duplicate confirmation.
6. Return saved records.

If one expense fails validation, do not partially save the batch.

### POST `/ai/query`

Request:

```json
{
  "message": "How much did I spend on food this month?"
}
```

The AI interprets the question into a structured query intent. Backend executes the query and calculates the financial result.

---

## 10. Dashboard

| Method | Endpoint | Description |
|---|---|---|
| GET | `/dashboard/overview` | Dashboard summary |

Supported parameters:

- `period`: today, week, month, custom
- `start_date`
- `end_date`

Return:

- Total spending.
- Number of transactions.
- Spending by category.
- Daily spending trend.
- Recent expenses.
- Previous-period comparison.

All financial calculations must be performed by PostgreSQL/backend.

---

## 11. Reports

| Method | Endpoint | Description |
|---|---|---|
| GET | `/reports/daily` | Daily report |
| GET | `/reports/weekly` | Weekly report |
| GET | `/reports/monthly` | Monthly report |
| GET | `/reports/summary` | Custom-period summary |

Common query parameters:

- `start_date`
- `end_date`
- `currency`
- `category_id`

Reports use the user's timezone and consistent date boundaries.

### Implemented Report Rules

- All four report endpoints and the signed-in Reports page use saved expenses. Explicit demo mode keeps its session-only sample reports. The Dashboard remains a sample preview.
- Every report is scoped to the authenticated active account. Totals, counts, averages, category breakdowns, and period buckets come from one PostgreSQL read-only repeatable-read transaction.
- Each report shows one original currency. Currency defaults to the saved user preference and can be selected explicitly; currencies are never added together or converted. Supported values include LAK.
- Dates default independently to the first day of the current local month and today. Explicit YYYY-MM-DD bounds are inclusive local calendar dates, including DST transitions.
- Daily ranges support at most 366 calendar days; weekly, monthly, and summary ranges support at most 3660. This includes a full leap year for daily reports.
- Weekly buckets begin Monday, including across calendar/ISO-year boundaries. Monthly buckets begin on the first day. Empty calendar buckets show zero totals/counts/averages. Summary returns one row for the selected range.
- Bucket labels use full calendar periods; partial marks boundary weeks/months when only selected dates contribute. Filtering by category_id matches the exact category, not descendants.
- total, average, row totals/averages, category totals, and percentages are decimal strings. Amount sums are exact PostgreSQL numeric values; averages round to four decimal places and category percentages to two. Empty reports return zero totals and an empty category list.
- Responses include period, start_date, end_date, timezone, currency, category_id, total, count, average, rows, and categories. The frontend formats the returned amounts without computing financial aggregates.
- Unknown/malformed/duplicate filters, unsupported currency or category ID syntax, reversed ranges, and excessive ranges return 400. Foreign category filters expose no records or names.
- No AI calls are involved in reports. Authenticated GET requests require no mutation Origin header. Provider failures do not disable reports.

---

## 12. LINE Messaging Integration

LINE Login OAuth and LINE Messaging API are separate integrations.

- LINE Login authenticates users.
- LINE Messaging API connects users to the MyExpense expense bot.

### Platform Account Endpoints

| Method | Endpoint | Description |
|---|---|---|
| GET | `/platform-accounts` | List messaging accounts |
| POST | `/platform-accounts/link-code` | Generate linking code |
| POST | `/platform-accounts/link` | Poll authenticated link verification status |
| GET | `/platform-accounts/line/status` | Messaging configuration readiness and public Add Friend URL |
| DELETE | `/platform-accounts/{id}` | Disconnect messaging account |

### Automatic connection through LINE Login

Sign in to the existing MyExpense account and connect LINE Login in Profile once. Add the official bot as a friend, or send a private message if already friends. A signed follow or message event matches the verified LINE OAuth subject and creates a messaging connection to that same account. The first complete expense message saves directly to the existing account; it does not create a new app user. Profile refreshes the connection automatically. No linking codes or browser-submitted LINE identities are used; the old link-code/link endpoints have been removed.

The LINE Login and Messaging channels must belong to the **same LINE Developers provider**. Subject values from different providers do not identify the same person. Unmatched users receive instructions to connect LINE Login; email and display names never establish a match. Groups, stale events, and postbacks cannot enroll an account. Existing messaging connections are never silently moved between owners.

Disconnecting stops incoming messages from automatically reconnecting. Adding/unblocking the bot again generates a new follow event and reconnects the verified account. An old follow replay cannot undo a newer disconnect. Saved expenses and OAuth sign-in methods are preserved. Account responses expose only id, platform, and created_at.

### Webhook

| Method | Endpoint | Description |
|---|---|---|
| POST | `/webhooks/line` | Receive LINE webhook events |

Requirements:

- Verify LINE signature.
- Deduplicate webhook events.
- Store event processing status.
- Resolve messaging account to internal `user_id`.
- Handle webhook retries safely.
- Process longer AI operations asynchronously where appropriate.

LINE messages containing expenses can use the same internal AI parsing service described in Section 8.

Implemented webhook behavior: verify the raw-body HMAC signature before decoding, accept empty verification events, persist deduplicated events, and acknowledge before asynchronous processing. Only private user chats can link or parse; groups and rooms are ignored. A linked private text message or `/diary message` parses and immediately saves the entire batch when all required fields are valid. The response says Saved and offers Cancel plus Edit links to each saved `/expenses/{id}`. There is no second Save button. Saving uses the shared validation and atomic confirmation transaction. A receipt stored in that same transaction lets a worker resume after a crash without repeating the AI call or inserting duplicates. Cancel is an opaque, account-bound postback that atomically removes only that message’s saved expenses within ten minutes of parsing; repeated Cancel is harmless, and unrelated expenses are preserved. Unlinked users and expired actions cannot undo a batch. Incomplete or invalid batches save nothing and offer Cancel plus Edit on web via `/expenses?draft=UUID`. Authenticated GET `/ai/drafts/{id}` loads only an owned active draft. The regular website AI parser still uses explicit review and confirmation.

Unlinking revokes bot actions and queued private notifications while preserving saved expenses and OAuth identities. Queue jobs retain the account binding captured at receipt, so old input cannot move to a newly linked account. Workers use bounded retries and scrub completed/failed payloads; deduplication tombstones expire after 30 days. Responses use LINE push messages with a persistent UUID retry key (up to five attempts within 23 hours), which consume the account's messaging quota. Accepted delivery does not guarantee the user receives it. LINE commands now support saved settings and preference updates, expense/income entry, recent expenses, categories, daily/weekly/monthly/yearly/custom spending summaries with period navigation, saved monthly budgets, and account-bound undo review. See [LINE bot commands](LINE_BOT_COMMANDS.md) for exact syntax and limits. See [LINE Messaging setup](OAUTH_SETUP.md#line-messaging-expense-bot).

---

## 13. Plans APIs

### Budgets

| Method | Endpoint |
|---|---|
| GET | `/budgets` |
| POST | `/budgets` |
| GET | `/budgets/{id}` |
| PATCH | `/budgets/{id}` |
| DELETE | `/budgets/{id}` |
| GET | `/budgets/{id}/progress` |

Implemented budgets use authenticated owner-scoped PostgreSQL records. Plan fields: name, amount (positive decimal string, up to 16 integer and 4 fractional digits), currency, category_id, date, frequency, enabled. Currency defaults to the saved preference. Budget dates normalize to the first day of the month. An empty or omitted category_id on creation selects All categories (stored as SQL NULL); PATCH category_id: "" switches an existing category budget to overall. One overall budget is allowed per owner/currency/month, alongside one budget per category/currency/month. Overall progress counts every saved expense, including subcategories, exactly once. Category-specific budgets match that exact category. Both scopes use original currency and the plan’s local month. Income never contributes to spending. Each plan retains the timezone captured at creation. No currency conversion is performed. Budget automation is always off. PATCH may supply a subset of fields. At most 500 plans are permitted per account. Categories in use by a plan cannot be deleted. Deleting a plan preserves existing expenses.

### Recurring Expenses

| Method | Endpoint |
|---|---|
| GET | `/recurring-expenses` |
| POST | `/recurring-expenses` |
| GET | `/recurring-expenses/{id}` |
| PATCH | `/recurring-expenses/{id}` |
| DELETE | `/recurring-expenses/{id}` |

### Export

| Method | Endpoint |
|---|---|
| POST | `/exports/expenses` |
| GET | `/exports/{id}` |

Recurring plans persist name, amount, currency, category_id, next due date (date), frequency (daily/weekly/monthly/yearly), and enabled. Automation defaults to false; enable it explicitly to create actual expenses. New dates and dates supplied when enabling must be today or later in the plan timezone. A backend worker runs each minute, processing at most 100 due occurrences per pass. Enabled schedules catch up missed dates after downtime. Transactional owner/plan locking, an occurrence key (plan ID + due date), expense insertion and date advancement prevent duplicate generation across retries or multiple API instances. Month-end and leap-day schedules retain the original day when possible (Jan 31 → Feb 28 → Mar 31). Pausing/disabling or deleting a plan preserves already generated expenses. These operations never change historical currencies or amounts.

### Exchange Rates

| Method | Endpoint |
|---|---|
| GET | `/exchange-rates` |
| GET | `/exchange-rates/{base}/{target}` |

---

## 14. Phase 3 — Additional Messaging Platforms

| Method | Endpoint | Description |
|---|---|---|
| POST | `/webhooks/telegram` | Telegram webhook |
| GET | `/webhooks/whatsapp` | WhatsApp verification |
| POST | `/webhooks/whatsapp` | WhatsApp webhook |

All platforms must map to the same internal user and expense service.

---

## 15. Database Requirements

| Table | Purpose |
|---|---|
| `users` | Internal MyExpense users |
| `user_oauth_accounts` | Google and LINE Login identities |
| `user_settings` | Currency, timezone and language |
| `categories` | Parent and child categories |
| `expenses` | Expense transactions |
| `user_platform_accounts` | LINE Messaging and future messaging identities |
| `webhook_events` | Webhook event deduplication |
| `chat_messages` | Messaging history, if needed |
| `plans` | Owner-scoped monthly budgets and recurring schedules |
| `recurring_occurrences` | Idempotent generated expense occurrence receipts |
| `exchange_rates` | Currency conversion rates |
| `refresh_token_sessions` | Refresh token sessions |

### OAuth Identity Table

`user_oauth_accounts`

| Column | Type |
|---|---|
| id | UUID |
| user_id | UUID FK |
| provider | VARCHAR |
| provider_subject | VARCHAR |
| provider_email | VARCHAR, nullable |
| email_verified | BOOLEAN, nullable |
| display_name | VARCHAR, nullable |
| avatar_url | TEXT, nullable |
| created_at | TIMESTAMPTZ |
| updated_at | TIMESTAMPTZ |

Unique constraint: `(provider, provider_subject)`.

### Identity Separation

- `user_oauth_accounts`: Google and LINE Login authentication.
- `user_platform_accounts`: LINE Messaging API, Telegram and WhatsApp identities.

One MyExpense user may have multiple authentication identities and messaging connections.

---

## 16. Security Requirements

1. OAuth Authorization Code Flow with PKCE.
2. Validate OAuth state and OIDC nonce.
3. Verify provider identity tokens.
4. Never automatically merge accounts based on email.
5. Require authentication before linking another OAuth provider.
6. Use short-lived access tokens.
7. Rotate and revoke refresh tokens.
8. Use Secure, HttpOnly refresh cookies.
9. Validate ownership for all user-specific resources.
10. Validate LINE webhook signatures.
11. Deduplicate webhook events.
12. Keep AI API keys and OAuth secrets on the backend.
13. Rate-limit authentication and AI endpoints.
14. Do not log credentials or sensitive financial information.
15. Never trust AI output without backend validation.

---

## 17. MVP Implementation Priority

| Priority | Module | Scope |
|---|---|---|
| P0 | Authentication | Google + LINE OAuth |
| P0 | User Management | Profile and account |
| P0 | Settings | Currency, timezone, language |
| P0 | Categories | Parent and subcategories |
| P0 | Expenses | CRUD and filtering |
| P0 | AI Integration | Alibaba Cloud Model Studio |
| P0 | AI Parser | Parse, draft and confirm |
| P0 | Dashboard | Spending overview |
| P0 | Reports | Daily, weekly and monthly |
| P0 | LINE Integration | Account linking and webhook |
| P1 | Budgets | Monthly budgets |
| P1 | Recurring Expenses | Automated recurring records |
| P1 | Export | CSV / Excel |
| P2 | Telegram | Messaging integration |
| P2 | WhatsApp | Messaging integration |

### Explicitly Excluded from MVP

- Email/password registration.
- Email/password login.
- Password reset.
- Forgot password.
- Direct OpenAI API integration.
- Automatic AI expense saving without confirmation.

---

## 18. Final Architecture Principles

1. MyExpense owns all user accounts and financial data.
2. Google and LINE OAuth are the only MVP authentication methods.
3. Alibaba Cloud Model Studio handles natural-language understanding and expense extraction.
4. AI integration is provider-independent through an internal interface.
5. Backend and PostgreSQL remain authoritative for all financial calculations.
6. Every expense belongs to an internal MyExpense user.
7. LINE Login and LINE Messaging API identities remain separate.
8. Users must confirm AI-generated expense drafts before saving.
9. Preserve original transaction currency and historical amounts.
10. Keep the architecture extensible for future messaging platforms and AI providers.

### Signed-in dashboard data

The signed-in dashboard reads saved daily reports, the preceding equal-length summary period, and five recent saved expenses through authenticated APIs. Today/week/month/custom filters use the saved timezone (weeks start Monday); currency and category filters apply to totals, charts, previous period, and recent rows. Graph geometry uses floating-point values only for drawing; monetary labels use exact server decimal strings. Custom dashboard ranges are limited to 366 days. Data refreshes every 30 seconds while visible and on return to the tab; CRUD changes also refresh the dashboard. A zero-record account has zero totals and no sample transactions. Explicit demo mode retains session-only sample data. Settings amount/date examples are formatting specimens, not expense records.

### Interface languages

Saved settings accept `en` (English), `th` (Thai), and `lo` (Lao). The selected language applies to navigation, forms, dialogs, report labels, system categories, and linked LINE bot replies. Lao uses the `lo-LA` locale and a Lao-capable font. Language changes do not change the saved currency, timezone, dates, descriptions, notes, or monetary values. Settings format previews are localized separately from stored transaction data.

## Income tracking

Income is stored separately from expenses, with a positive exact-decimal amount, supported original currency, required source (1–100 characters), income_date (YYYY-MM-DD in the saved timezone or RFC3339), optional description and notes. An empty description uses the source. CRUD is authenticated and owner-scoped; writes require the frontend Origin. User-entered sources and descriptions are preserved in their original language.

| Method | Endpoint | Behavior |
|---|---|---|
| GET | `/incomes` | Paginated records plus exact income received, expenses spent, net change, and income totals grouped by source |
| POST | `/incomes` | Create income; currency defaults to the saved preference |
| GET | `/incomes/{id}` | Read an owned income record |
| PATCH | `/incomes/{id}` | Update any nonempty subset of income fields |
| DELETE | `/incomes/{id}` | Delete owned income without changing expenses |

List filters accept month=YYYY-MM or start_date/end_date (not both forms), currency, page and limit (1–100). Summary totals and source groups cover the full filtered period, independent of pagination. Date boundaries use the saved timezone; currencies are never combined or converted. Net change means recorded income minus recorded expenses, not a bank balance or budget remaining. Dashboard income/net cards use the selected range and currency and are hidden when a category-only spending filter is selected.

### LINE income

Use `/income salary 30000 THB`, `รายรับ เงินเดือน 30000 บาท`, or `ລາຍຮັບ ເງິນເດືອນ 30000 ບາດ` in a linked private chat. The explicit income prefix separates money received from expense messages. AI extracts up to ten income records, preserving the source/description language. Omitted dates and currencies use the message-local date and saved default. Missing source/amount or invalid fields prevent the entire batch from saving. Complete batches save immediately with account-bound Cancel (ten-minute undo of only that message’s income) and Edit links to `/income?edit=UUID`. Editing requires normal website authentication and ownership. Financial insertion and a per-webhook income receipt commit atomically; retries resume the receipt without repeating the AI call or adding duplicate income. Cancel cannot affect expenses or unrelated income. Unknown groups, foreign actors, expired tokens and disconnected accounts cannot undo records. The existing expense AI prompt excludes income-only messages; plain salary text without an income prefix is not an income-recording command.

LINE natural conversation routes ordinary EN/TH/LO messages through the configured Alibaba provider into validated chat, clarification, allowlisted backend command, expense, income, or management intents. Backend services answer financial queries; original current text is required for financial writes. A thirty-minute account-scoped context supports follow-ups, and per-webhook persisted intent decisions preserve retry behavior. Explicit commands bypass conversational interpretation. See docs/LINE_BOT_COMMANDS.md for supported actions and retention limits.
