# Google and LINE OAuth login

Google and LINE Login use server-side Authorization Code Flow with PKCE S256 and OIDC nonce verification. Provider credentials and tokens stay on the backend. LINE Messaging remains a separate integration.

## Local Docker setup

The frontend is served at `http://localhost:8080`, and the API at `http://localhost:8000`. The public frontend also proxies `/api/` to the API container.

Configure the ignored root `.env` file:

```env
APP_ENV=development
FRONTEND_URL=http://localhost:8080

GOOGLE_CLIENT_ID=<Google web client ID>
GOOGLE_CLIENT_SECRET=<Google client secret>
GOOGLE_REDIRECT_URI=http://localhost:8000/api/v1/auth/oauth/google/callback

LINE_LOGIN_CHANNEL_ID=<LINE Login channel ID>
LINE_LOGIN_CHANNEL_SECRET=<LINE Login channel secret>
LINE_LOGIN_REDIRECT_URI=http://localhost:8000/api/v1/auth/oauth/line/callback
LINE_LOGIN_EMAIL_SCOPE=false
```

Use LINE **Login** credentials, not the LINE Messaging channel credentials. Request the LINE email scope only after the Login channel has email permission. LINE login does not require an email address.

Start/rebuild the application:

```bash
docker compose up -d --build
```

The migration service applies pending migrations before the API starts, including `000002_session_families` and `000003_user_deletion_requests`. PostgreSQL and Redis must be available; the API verifies both connections at startup. These migrations are additive and preserve existing users and expenses.

If running Vite directly, set `FRONTEND_URL=http://localhost:5173`, restart the API, and open the Vite URL. Use the same hostname for frontend and callback (for example, `localhost` everywhere, not a mix of `localhost` and `127.0.0.1`). Origin checks accept the single configured frontend origin, not both local modes simultaneously.

The backend reads process environment variables. Docker Compose loads `.env`; `go run .` does not automatically load that file.

## Google console

Create a **Web application** OAuth client for local development. Register this redirect URI exactly:

```text
http://localhost:8000/api/v1/auth/oauth/google/callback
```

The backend uses redirects, so JavaScript origins are not required for this flow. If configuring them, use `http://localhost:8080` for Docker or `http://localhost:5173` for Vite. Do not add callback paths to JavaScript origins.

Configure the consent screen and add test users if the app is in testing. Login requests only `openid profile email`.

## LINE Messaging expense bot

Messaging is separate from LINE Login. In `.env`, set `LINE_MESSAGING_ACCESS_TOKEN` and `LINE_MESSAGING_SECRET` from the **Messaging API channel**, plus `LINE_BOT_BASIC_ID=@164ersso` for the Profile Add Friend button. Keep these credentials on the backend. Both messaging credentials are required; otherwise linking is disabled with a clear message while the rest of the app remains available.

Set the Messaging channel webhook to `https://myexpense.since-kid.site/api/v1/webhooks/line`, enable **Use webhook** and webhook redelivery, and disable default auto-reply/greeting messages if they duplicate the app's guidance. For localhost, use an HTTPS tunnel pointing to the local web port 8080 (or API port 8000), preserving `/api/v1/webhooks/line`; LINE cannot reach your localhost directly. The webhook accepts signed empty verification events without sending a message.

Run `docker compose run --rm migrate` and `docker compose up -d --build api web` after configuration. Put the LINE Login and Messaging channels under the same LINE Developers provider. Sign in to your existing MyExpense account, connect LINE Login in Profile once, then add the bot as a friend. If already friends, send a private message. The signed event connects the matching verified LINE identity automatically; Profile refreshes its status. No linking code is needed. After manually disconnecting the bot, add/unblock it again to reconnect. Unknown identities receive LINE Login instructions; no separate bot account is created. Send an expense: complete batches save immediately, followed by Cancel (undo that message’s entries within ten minutes) and Edit links. Incomplete batches require web editing and save nothing until completed. Website AI parsing keeps its review/confirm flow. Group/room input is ignored. Bot replies use push messages and count toward LINE quotas. Signed-in bot connections are persisted; explicit demo connections remain simulations. Live delivery requires valid credentials, an enabled public HTTPS webhook, and a user who can receive bot messages.

## LINE Developers console

Create or select a **LINE Login** channel with web login enabled. Register:

```text
http://localhost:8000/api/v1/auth/oauth/line/callback
```

Use the channel's configured callback URL exactly. If LINE requires HTTPS for your channel or test setup, use an HTTPS development domain or tunnel and configure both the frontend and callback on that same hostname. In development mode, ensure the signing-in LINE account has permission to test the channel, or publish the channel when ready.

The default scopes are `openid profile`. Set `LINE_LOGIN_EMAIL_SCOPE=true` only when email permission is approved.

## Production

Create separate production OAuth clients/channels and use HTTPS:

```env
APP_ENV=production
FRONTEND_URL=https://myexpense.since-kid.site
GOOGLE_REDIRECT_URI=https://myexpense.since-kid.site/api/v1/auth/oauth/google/callback
LINE_LOGIN_REDIRECT_URI=https://myexpense.since-kid.site/api/v1/auth/oauth/line/callback
```

Register those exact callback URLs with the respective providers. Terminate TLS at the public reverse proxy and forward `/api/` to this application's API. Production configuration rejects HTTP frontend/callback URLs. Cookies are Secure for HTTPS frontends; insecure cookies are permitted only for local development.

Keep secrets outside source control. Rotate any client secret previously shared in chat and update `.env` before production use.

## Session behavior

1. `/auth/oauth/{provider}/authorize` creates a ten-minute Redis transaction containing state, nonce, PKCE verifier, and a hash of a browser-binding cookie.
2. The callback consumes state once, checks the browser binding, exchanges the provider code, and verifies the identity token.
3. Google identities are verified against Google's signing keys, issuer, audience, expiration, and nonce. LINE identities are verified using LINE's ID-token verification endpoint and checked for issuer, audience, expiration, subject, and nonce.
4. Accounts are identified by `(provider, provider_subject)`. Matching emails never merge accounts. New users receive settings; the migration's shared system categories are available without duplicating category records.
5. The backend redirects to `/auth/callback#code=...` with a single-use application code valid for one minute. No provider access or refresh token is exposed to the frontend.
6. The frontend removes the fragment and exchanges the application code, bound to the same browser, for a session.
7. Opaque access tokens are stored only in frontend memory and as hashes in Redis for 15 minutes. Refresh tokens are stored as hashes in PostgreSQL and delivered in host-only, HttpOnly, SameSite=Lax cookies for 30 days.
8. Refresh rotates the token transactionally. Reuse of a revoked refresh token revokes its whole session family, including active access sessions. Logout revokes the current family and clears its cookie.

Cookie-mutating POST/DELETE endpoints require the exact configured `Origin`. Auth endpoints have request-size limits, no-store responses, and rate limiting. Rate limiting uses direct peer IPs to avoid trusting arbitrary forwarded headers; deployments with a shared reverse proxy should configure trusted proxy extraction and a shared rate-limit store before scaling beyond one API instance.

## Linking and unlinking

Signed-in users manage real OAuth identities under **Profile → Connected accounts**. Linking requires the original authenticated session to remain active. Identities already owned by another user cannot be linked. Unlinking cannot remove the last sign-in method.

OAuth login, linked Google/LINE Login accounts, signed-in profile edits, saved regional preferences, categories/subcategories, and account deletion requests are real. Signed-in expense CRUD/filtering uses saved data; signed-in reports use saved expenses, and the signed-in dashboard and plans use saved data. LINE Messaging supports persisted private linking, verified webhooks, and immediate saving with Cancel/Edit. All frontend pages support English/Thai/Lao, and profile timestamps follow the saved timezone/date format. Only explicit demo mode uses sample financial screens in THB and Asia/Bangkok. Account deletion marks the user pending deletion and revokes every session; it does not run a final erasure job. Pending-deletion users cannot sign in again. The explicit demo entry remains available, never creates a real session, and keeps profile/settings/deletion changes simulated.

## Validation

```bash
cd backend
go test ./...
go vet ./...
```

To include PostgreSQL/Redis integration tests, provide `AUTH_INTEGRATION_DATABASE_URL` and `AUTH_INTEGRATION_REDIS_URL`. Database tests create uniquely named temporary schemas, apply the migrations inside them, and remove them afterward. Use a test database account allowed to create schemas. Redis tests use uniquely named keys with short TTLs and remove their keys.

Interactive sign-in must also be tested with an allowed Google account and an allowed LINE account. Automated tests verify signed-token validation and error cases with mock provider endpoints; they do not impersonate a user or submit real Google/LINE credentials.

## Provider references

- [Google web-server OAuth](https://developers.google.com/identity/protocols/oauth2/web-server)
- [Google OpenID Connect](https://developers.google.com/identity/openid-connect/openid-connect)
- [LINE PKCE](https://developers.line.biz/en/docs/line-login/integrate-pkce/)
- [LINE Login API reference](https://developers.line.biz/en/reference/line-login/)
