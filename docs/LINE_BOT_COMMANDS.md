# MyExpense LINE Bot Commands

Status: Implemented. Commands use saved account data; they do not return sample data. Supported response languages: English (`en`), Thai (`th`), and Lao (`lo`).

Related specification: [API_SPEC.md](API_SPEC.md).

## Connect your account

Connect LINE Login once in MyExpense → Profile, then add the official bot as a friend and use its private chat. LINE Login and Messaging channels must belong to the same LINE provider. No linking code is needed. Group and room messages are ignored. Unlinked users can read `/help`; private data and setting changes require an active linked account.

## Command reference

Square brackets indicate optional arguments. Alternatives are separated by `|`.

| Command | Example | Behavior |
|---|---|---|
| `/help` | `/help` | Show commands and examples. |
| `/settings` | `/settings` | Show saved language, default currency, and timezone. |
| `/language CODE` | `/language lo` | Save `en`, `th`, or `lo`; acknowledge in the selected language. |
| `/currency CODE` | `/currency LAK` | Save THB, LAK, USD, EUR, JPY, or SGD as the default for future entries. |
| `/timezone ZONE` | `/timezone Asia/Vientiane` | Save a valid IANA timezone, including Asia/Bangkok or UTC. |
| `/diary TEXT` | `/diary ข้าว 50 กาแฟ 60` | Parse and immediately save complete expenses, up to 10 per message. |
| `/add TEXT` | `/add ข้าว 50` | Alias for `/diary`. |
| Plain expense text | `ກາເຟ 20000 ກີບ` | Same expense flow without a command. |
| `/income-report [YYYY-MM] [CURRENCY]` | `/income-report 2026-11 THB` | Show saved income, spending, net change, and up to ten income sources; no currency conversion. |
| `/income TEXT` | `/income เงินเดือน 30000 THB` | Save income separately, including its source, amount, currency, and date. |
| Income aliases | `รายรับ เงินเดือน 30000 THB` | `income`, `รายรับ`, and `ລາຍຮັບ` also identify income. |
| `/recent` | `/recent` | Show the five most recent expenses with links to edit or delete on the website. |
| `/categories` | `/categories` | Show available categories and parent relationships; long lists continue on the website. |
| `/today` | `/today` | Show today's spending in the saved timezone. |
| `/details DATE` or `/details START END [PAGE]` | `/details 2026-11-22` | List each saved expense with description, original currency/amount, category, and local date/time. Ten per page; More expenses continues in chat. |
| `/day DATE` | `/day 2026-11-10` | Show a specific day's spending. |
| `/week [OFFSET or DATE]` | `/week -1` or `/week 2026-10-14` | Show a calendar week, Monday through Sunday. |
| `/month [OFFSET or YYYY-MM]` | `/month -1` or `/month 2026-11` | Show a calendar month. |
| `/year [OFFSET or YYYY]` | `/year -1` or `/year 2026` | Show a calendar year. |
| `/summary START END` | `/summary 2026-11-01 2026-11-23` | Show an inclusive custom date range, up to 3,660 calendar days. |
| `/budget [YYYY-MM]` | `/budget 2026-11` | Show saved overall/category budgets, spending, and remaining amounts for the month. |
| `/undo` | `/undo` | Show the latest eligible LINE expense or income save with its specific Cancel button. Press Cancel to remove that batch. |

## Saving and editing

Complete expense and income entries save immediately. The saved message includes **Cancel** (available for ten minutes) and **Edit** links to the website. Income requires a source and an amount. Missing or invalid values save nothing and return instructions to complete the entry. Expense drafts can be completed on the website. The website's AI parser retains its separate review/confirm flow.

Buttons are bound to the specific account and batch. Duplicate webhook delivery and retries do not create duplicate financial records. Cancel removes only that message's saved records; unrelated expenses and income remain unchanged. Old or expired buttons cannot cancel another batch. `/undo` redisplays the latest eligible batch for review; it does not delete on receipt of the text command. Use the original saved message to cancel a different eligible batch.

`/confirm` and `/cancel` are legacy guidance commands: they explain immediate saving and specific Cancel/Edit buttons. They do not act on an unspecified pending draft. `/link` directs users to Profile; it does not accept linking codes. There is no standalone bot delete command: edit/delete links open the website, where deletion requires confirmation.

Expense/income extraction requires the configured Alibaba Cloud Model Studio provider. Reports, budgets, categories, and settings commands query backend services directly and do not invoke AI.

## Period selection

- Without arguments, `/week`, `/month`, and `/year` choose the current period in the saved timezone, based on the incoming message timestamp.
- Offsets are relative to that current period. `-1` means previous, `-2` means two periods ago, `+1` means next, and `0` means current. Use an explicit sign for nonzero offsets; supported offsets range from -1,000 to +1,000 within valid years.
- Dates use `YYYY-MM-DD`, months `YYYY-MM`, years `YYYY`. Invalid dates, reversed ranges, excessive ranges, and extra arguments return usage guidance without changing data.
- Weeks begin on Monday. `/week 2026-10-14` selects October 12–18, 2026.
- All report date boundaries use the saved IANA timezone. Local calendar arithmetic handles daylight-saving transitions rather than assuming every day is 24 hours.
- **Previous** and **Next** buttons send commands containing absolute dates for the displayed period. They move from that displayed period, even when the message is old. Custom ranges move by the same number of calendar days without overlap.
- **Choose period** displays `/help` with date/month/year/custom-range syntax. **Open website** opens the full Reports page.
- Empty periods clearly state that no expenses match; future periods never invent spending.

## Report and budget responses

Spending summaries show the exact dates, timezone, transaction counts, original-currency totals, and every category per currency. Long summaries are split into multiple LINE messages. If more than five messages are needed, use More categories / Earlier categories to continue in chat; no rows are discarded. Continuation buttons retain the period type, for example `/month 2026-11 2` or `/summary START END PAGE` (page numbers start at 1). The six supported currencies are queried separately and never added together or converted. Full category breakdowns remain available on the website. PostgreSQL computes decimal totals; AI does not calculate reports. Income is excluded from spending totals.

`/budget` reads persisted monthly budgets, including All categories budgets and category budgets. Each plan's existing saved timezone and original currency determine progress. Budgets with different scopes can overlap; the bot does not sum them into a new budget total. Up to eight budgets appear in chat; the website shows the full list. Budget months must be between 1900-01 and 2100-12.

`/recent` lists five expenses. `/categories` lists up to twenty categories. Long descriptions are shortened for chat, while saved records remain unchanged. Names, descriptions, and income sources retain their original language.

## Preferences and errors

Currency changes affect defaults for future entries and do not convert or rewrite historical amounts. Timezone changes affect future command period selection. Language changes apply to bot responses and the website. Validation is shared with the website; invalid arguments do not change saved preferences.

Unknown commands return a short `/help` suggestion. Private data is scoped to the linked internal user and active LINE account. Disconnected or mismatched bindings cannot query data, modify preferences, or use undo actions. Provider errors never expose credentials or internal details.

## Verification

Unit tests cover date selection, explicit periods, relative offsets, leap years, invalid arguments, navigation, and daylight-saving calendar arithmetic. PostgreSQL integration tests process signed webhooks through the worker and verify saved summaries, currency separation, monthly budget progress, settings changes, recent expenses, category listing, undo selection/expiry, and account isolation. Test messages use isolated schemas and a mock AI provider; they do not send live LINE messages.
Spending summaries include **View expenses** to list individual saved records for the displayed dates inside LINE. Details include all original currencies without combining them. Example: /day 2026-11-22 → View expenses, or send /details 2026-11-22 directly. Empty days show no expenses.

## Natural conversation

Ordinary English, Thai, and Lao messages are interpreted by the configured Alibaba provider before choosing a backend operation. Explicit slash commands bypass interpretation and remain available when conversational AI is unavailable. `/diary`, `/add`, and `/income` retain their existing dedicated parsers and immediate-save flow.

| Message | Behavior |
|---|---|
| `can we talk` | A conversational reply; no financial record is created. |
| `เดือนนี้ใช้ไปเท่าไร` | Run the backend monthly spending report. |
| `วันนี้มีค่าใช้จ่ายอะไรบ้าง` | List today's saved expenses in chat. |
| `แล้วเดือนก่อนล่ะ` | Use the previous report context to select an absolute previous month. |
| `กาแฟ 60 บาท` | Parse the original current message and save a complete expense with Cancel/Edit. |
| `ได้เงินเดือน 30000 บาท` | Parse the original current message and save income separately. |
| `เดือนนี้ได้รายรับจากอะไรบ้าง` | Run the backend income report, including saved source totals. |
| `เปลี่ยนภาษาเป็นลาว` | Validate and save the explicitly requested preference. |
| `ลบอันนั้น` | Ask the user to choose and confirm via Review last save, Recent expenses, or Income. Never delete from an ambiguous text request. |

The model selects an allowlisted command; it never executes SQL, arbitrary URLs, or financial calculations. Report replies come from backend services and PostgreSQL decimal totals. Clear financial writes require an amount in the current message, high routing confidence, and the existing parser's complete validation. Generated commands cannot create expenses/income. Missing fields, unsupported filters, hypotheticals, unclear requests, and low-confidence routes ask for clarification. For missing amount/source/description, resend the complete entry together; the bot does not silently combine amounts from older conversation into a new financial write.

Context is scoped to the active user and LINE account, retains up to six short conversation messages and the last report command, expires after thirty minutes, and is removed on unlink. Older input cannot overwrite newer context. Routing decisions are persisted against the webhook for retry stability; existing atomic expense/income receipts prevent duplicate financial writes. These routing receipts follow the webhook's existing thirty-day cleanup, while conversational history has its separate thirty-minute expiry. Up to twelve new natural-language interpretations per minute are allowed, in addition to the existing financial parsing limit. AI failures return a short command fallback; they never fall back to saving chat as expenses.

Automated tests cover conversational replies without writes, report routing and exact backend data, source summaries, natural expense/income entry, explicit-command bypass, multilingual replies, context follow-ups/expiry/ownership, invalid model responses, blocked commands, ambiguous management requests, provider failure, and stable crash recovery. An opt-in live-provider probe uses only neutral synthetic chat messages and an isolated empty account; it never sends a LINE message.
## Category-filtered chat reports

Spending commands `/today`, `/day`, `/week`, `/month`, `/year`, `/summary`, and `/details` accept an optional `category=UUID` filter. The backend validates category access and queries the exact category, without descendants. For example: `/details 2026-11-01 2026-11-30 category=CATEGORY_UUID`.

Natural requests such as `อื่นๆ มีอะไรบ้าง` resolve Other as a specific saved category, not all expenses. Category names/aliases are supplied to the router from accessible categories; the backend also binds an explicitly mentioned category itself, so a model response that omits or contradicts it cannot silently broaden the query. A short confirmation such as `ใช่` preserves the category mentioned in the preceding clarification. Active filters persist across follow-ups, dates, pagination, summary buttons, and item-detail buttons. Explicit `ทุกหมวด` / `all categories` clears the filter. Replies identify the selected category as well as the dates and timezone. Read-only category lookups with a clear period execute directly, without an unnecessary confirmation step.

Regression tests reproduce Other → clarification → yes with a deliberately unfiltered model response and verify only four Other records totaling THB 919 are returned, excluding Food, Transport, and another user's records. They also cover filtered totals, navigation, pagination, explicit clearing, invalid/foreign category IDs, and live-provider Thai category/confirmation routing using an isolated account.