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
| `/today` | `/today` | Show today's dated spending totals and saved expense items immediately in the saved timezone. |
| `/details DATE` or `/details START END [PAGE]` | `/details 2026-11-22` | List each saved expense with description, original currency/amount, category, and local date/time. Ten per page; More expenses continues in chat. |
| `/day DATE` | `/day 2026-11-10` | Show a specific day's totals and individual expenses immediately. |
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
## Clear response cards

Structured responses use native LINE Flex cards: a purple MyExpense header, a white content area, readable amounts, muted dates/timezones, separated transaction sections, label/value rows, and buttons inside the footer. Normal single-line conversational replies stay as ordinary text. English, Thai and Lao content is preserved, with localized report/detail/income headings.

Edit and View expenses actions are prominent; Cancel remains secondary. Every original message/postback/URI action is retained, including account-bound cancellation tokens, expiry, category filters, and pagination commands. Only presentation changed; no new financial records, calculations or save steps are introduced. Redundant trailing zeros are reduced to two displayed decimal places while meaningful extra decimal places remain intact; money is never converted to floating point. Alternative text is included for notifications and fallback display.

Local payload/action/size/precision tests live under the ignored tests/line-cards folder and run through a Go overlay, so no _test.go files are added outside tests/. Desktop/mobile layout previews are saved there too. These previews approximate LINE rendering; validate delivery by requesting a new read-only report in your own LINE chat. Existing messages are not restyled retroactively.

Protocol reference: [LINE Flex Message blocks and components](https://developers.line.biz/en/docs/messaging-api/flex-message-elements/).
## One-day answers include the items

`/today`, `/day DATE`, and `/summary DATE DATE` (same start/end date) now use the detailed daily response automatically. The card includes the exact date/timezone, saved totals separated by original currency, and the first ten actual expenses with description, amount, category, and local timestamp. The user does not need to press View expenses to find out what a transaction count refers to. More expenses continues the list if needed. Previous day / Next day query the adjacent calendar date and retain the category filter. Empty days/categories show a clear empty state without unrelated entries. Natural-language single-day queries receive this same behavior even if the router chose a summary command.
A new category request overrides the previous category: `อยากดูค่าใช้จ่ายซื้อของ` maps to Shopping, including after an Other report. Shopping aliases include ซื้อของ, ช้อปปิ้ง, ช็อปปิ้ง and Lao equivalents. Longer specific category names are matched before generic shorter aliases. The router receives the current explicit category separately from the active historical category. A validated model category can resolve a new paraphrase such as retail purchases; previous context cannot overwrite it. Simple confirmations/date/detail follow-ups retain the existing category, and an explicit all-categories request clears it. This changes report filtering only; saved expenses are not reclassified.
## Item/topic spending queries

Report and detail commands support `search=KEYWORD` (URL-encode spaces), independently of a category. For example, `/month 2026-11 search=@gaming` returns saved game-related spending totals AND matching item details, rather than the full Shopping category. Keywords are matched literally and case-insensitively against descriptions and notes; PostgreSQL calculates the totals with the same search filter used by the item list. Currency totals remain separate, and dates/ownership/category filters still apply.

The named topic `@gaming` matches explicit game top-up/item terms such as เติมเกม, สกินวาโล, Valorant, Roblox, Steam and equivalent Lao top-up terms. The response labels the scope as game top-ups/game items and displays the matching saved descriptions, so the user can inspect what contributed to the total. Generic skincare is not included merely because it mentions skin. No amount is inferred from a category total.

A new topic query clears an old inherited category unless the current message explicitly asks to keep that category. More expenses and date follow-ups preserve the search. No matches produce an empty result with the search scope visible; the bot does not broaden the query to the whole category. Income totals and budgets are unchanged. Report APIs also accept the optional search parameter; existing requests without search retain their previous behavior.
Item searches preserve current-message wording instead of inventing a new spelling. The named topic `@seven-rice` groups known 7-Eleven rice variants (`ข้าวเซเว่น`, `ข้าวเซเวน`, `ข้าวเซเว็น`, the model misspelling `ข้าวเซเวน์`, and the legacy diary typo `ข้าเซเว่น`, plus rice-specific 7-11 spellings). These aliases affect matching only; stored descriptions stay unchanged. Unrelated 7-Eleven products such as milk are excluded. The card shows the matching purchases, exact spending total, and recorded purchase count. A count of expense records is not presented as boxes: the historical entries lack per-record box quantities, so the reply states that limitation rather than inferring units from price or transaction count. Regression coverage includes eight dated purchase records totaling THB 124, duplicate same-date legitimate entries, the legacy typo, isolation, and literal spelling equivalence.
All expense rows retain their individual bold titles and large purple amount styling, including rows 6–10. The renderer no longer flattens later financial entries after an arbitrary component threshold; only adjacent ordinary text with identical styling may be combined. Existing report/detail chunking and pagination still handle long responses. Local regression checks cover eight- and ten-item cards and their JSON size.

### Remaining monthly budget

Natural questions such as เดือนนี้เหลือเท่าไหร่ or how much is left this month use /budget YYYY-MM in the saved timezone. Replies show each saved plan’s limit, spending and remaining budget separately. This is a budget remainder, not a bank balance. An unrelated previous category or item search is not carried into this overall-budget request.

### Item purchase history

Known tissue spellings (ทิชชู่, ทิชชู, ทิศซู่) resolve to search=@tissue without modifying saved descriptions. Item-history questions without an explicit date use the last displayed report period, or the current month when no report period exists. Explicit dates remain unchanged. Replies list matching purchases and distinguish recorded purchase counts from unknown piece/pack quantities.

### General spelling suggestions

When a literal item search returns no matches, the backend compares it with up to 256 recent distinct saved descriptions belonging to the active account. Unicode edit distance ranks up to three nearby spellings; select a suggestion to search it with the same dates and category. Suggestions do not change totals or saved records. Very short queries and named topic tokens are excluded. This is spelling support, not general semantic or synonym matching. Saved descriptions remain inside the backend and are not added to AI prompts.

### AI retrieval for item meaning

For natural-language literal item searches, the router calls a bounded saved-name lookup and a second Alibaba model request. Following the user's authorization, this request contains only the question, search phrase and up to 256 recent distinct description names for that account; it excludes amounts, dates and notes. The model may select up to three existing name indexes. The backend validates indexes and converts them to exact description selectors; SQL calculates original-currency totals and lists the underlying records. Ambiguous matches ask for clarification. No match keeps the original search and local spelling suggestions; provider failures report unavailability. Existing named topic searches and resolved follow-up selectors bypass another matching call. This bounded vocabulary can miss older descriptions and does not guarantee semantic accuracy. Transaction counts are never treated as physical quantities. Explicit slash commands remain deterministic and do not invoke this step.

Only recognized topic tokens (@gaming, @tissue, @seven-rice) and structurally valid saved-name selectors bypass semantic matching. An invented token such as @ราดหน้า is normalized into a plain keyword and goes through saved-name retrieval. This normalization also repairs stale search context from earlier failed messages.

### Dated multiline diaries and Lao kip

Send up to 30 expenses in 4000 characters, with DD/MM/YYYY headings such as ____27/11/2026. Each heading applies to the following lines. Amount-first dated diaries bypass ordinary chat routing. In this diary convention an unlabelled space-grouped leading amount such as 150 000 means 150000 LAK. Explicit currency always takes priority; ordinary unlabelled amounts use the saved default currency, and dollar signs mean USD. No currency conversion occurs. The parser must return every dated diary entry or the batch is rejected. Ambiguous price multipliers require review. Large saved receipts are split into messages and retain one Cancel action for the complete batch plus a web editing link.

### Quantity multiplication and historical conversion

The diary convention unit price * quantity is calculated exactly in the backend, e.g. 16000กีบ เบียร์*2 becomes 32000 LAK and 10000กีบ *2brt becomes 20000 LAK. Multiplication is not an exchange-rate conversion. Existing unresolved, unexpired drafts can prefill an amount from their original multiplier notes when reopened. Saved entries are never rewritten. Unsupported fractional, zero or multiple multipliers still require review.

Web Reports enables conversion by default and lets the user turn it off for original-currency filtering. Reports and LINE show an indicative converted total in the selected/saved default currency. Daily rates come from https://github.com/fawazahmed0/exchange-api using the expense date in the saved timezone, with jsDelivr and Cloudflare fallback. Only the date is requested from the public source; no ledger content is sent. Quotes must match the requested date exactly and are cached persistently by migration 11. No latest-rate substitution. Calculations use rational decimal arithmetic, round each converted transaction to four places, then aggregate. Original amounts and currencies stay intact. Web reports expose the exact date, currency pair and source used; LINE retains original-currency breakdowns. Missing rates stop converted reports with a clear error; switch off conversion to see originals. Conversion is bounded to 10000 expenses and 366 foreign-currency dates per request, with a 25-second retrieval budget. It is an estimate and does not include bank fees or actual card exchange rates. Dashboard/budget balances continue using their original-currency accounting.

### Deterministic dated-diary parsing

DD/MM/YYYY headed, amount-first diaries now extract amounts, dates and currencies directly in Go, including space-grouped LAK amounts and unit-price multipliers. AI only suggests categories and cannot change financial fields or drop entries. Invalid AI category output does not block an otherwise valid batch; unresolved categories fall back to the system Other category if available. Malformed headings, conflicting currencies and unsupported amount syntax stop the batch rather than silently skipping lines. Natural-language unstructured entries still use the AI extractor. The 27-entry screenshot is covered end to end with AI disabled or returning invalid category JSON, and expected original totals THB 386, LAK 653000, USD 10.90.

### Monthly diary blocks

Structured diaries support MM/YYYY headers, DD/MM/YYYY subheadings, section labels (Fix cost or dashed text headings), leading amounts without a space such as 30ซักผ้า, and trailing amounts such as ค่าไฟ 512. Entries following MM/YYYY before a day heading use the first day of that month. Section headings do not become expenses. Currency and quantity rules stay the same. The batch limit is now 50 expenses within 4000 characters; the draft confirmation, atomic database transaction, LINE receipt splitting, and cancellation use the same limit. The December example is tested as 37 entries with original-currency totals THB 6205, LAK 135000, USD 2.99 when THB is the saved default. The isolated fixed-cost block is four entries totaling THB 4412, dated 1 December.
