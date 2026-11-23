# MyExpense LINE Bot Commands

Status: Proposed command specification. This document describes intended behavior; it does not indicate that the commands are implemented.

Related specification: [API_SPEC.md](API_SPEC.md).

## Command reference

Square brackets indicate optional arguments. `|` separates alternatives.

| Command | Example | Result |
|---|---|---|
| `/help` | `/help` | Show available commands and examples. |
| `/link CODE` | `/link A8X29B` | Connect LINE to an existing MyExpense account using a short-lived linking code. |
| `/settings` | `/settings` | Show the current language, default currency, and timezone. |
| `/language th\|en` | `/language th` | Set the preferred language to Thai or English. |
| `/currency CODE` | `/currency THB` | Set the default currency for new expenses without changing historical transactions. |
| `/timezone ZONE` | `/timezone Asia/Bangkok` | Set a valid IANA timezone. |
| `/add TEXT` | `/add ข้าว 50 กาแฟ 60` | Parse one or more expenses into drafts for review. |
| `/confirm` | `/confirm` | Confirm and save the pending expense draft. |
| `/cancel` | `/cancel` | Discard the pending expense draft. |
| `/recent` | `/recent` | Show recent expenses with detail, edit, and delete buttons. |
| `/undo` | `/undo` | Undo the latest eligible operation. |
| `/categories` | `/categories` | Show the available expense categories. |
| `/today` | `/today` | Show today's spending in the user's timezone. |
| `/day DATE` | `/day 2026-11-10` | Show spending for a specific date. |
| `/week [OFFSET\|DATE]` | `/week -1` or `/week 2026-10-14` | Show the current week, a relative week, or the week containing a date. |
| `/month [OFFSET\|YYYY-MM]` | `/month -1` or `/month 2026-09` | Show the current month, a relative month, or a specific month. |
| `/year [OFFSET\|YYYY]` | `/year -1` or `/year 2025` | Show the current year, a relative year, or a specific year. |
| `/summary START END` | `/summary 2026-09-01 2026-10-15` | Show spending for an inclusive custom date range. |
| `/budget [YYYY-MM]` | `/budget 2026-11` | Show monthly budgets and progress. **Phase 2.** |

## Period selection

- `/week`, `/month`, and `/year` without an argument select the current calendar period.
- Relative offsets are measured from the current period, not from a previously viewed summary.
- `-1` means the previous period, `-2` means two periods ago, and `+1` means the next period. `0` means the current period.
- Dates use `YYYY-MM-DD`, months use `YYYY-MM`, and years use `YYYY`. Use an explicit `+` or `-` for nonzero offsets to distinguish them from years.
- Weeks run from Monday through Sunday.
- `/week DATE` selects the Monday–Sunday week containing that date.
- All date boundaries use the user's configured IANA timezone. The default is `Asia/Bangkok`.
- Custom ranges include both the start date and the end date. Reject an end date earlier than the start date.
- For database queries, convert local boundaries to UTC and use an inclusive start and exclusive start of the following day. Do not assume every local day is exactly 24 hours.
- A future or empty period returns a clear no-expenses state rather than invented spending.

### Examples

| Input | Selected period |
|---|---|
| `/week` | Current Monday–Sunday week. |
| `/week -1` | Previous Monday–Sunday week. |
| `/week 2026-10-14` | October 12–18, 2026. |
| `/month` | Current calendar month. |
| `/month -2` | Two calendar months before the current month. |
| `/month 2026-09` | September 1–30, 2026. |
| `/year` | Current calendar year. |
| `/year -1` | Previous calendar year. |
| `/year 2025` | January 1–December 31, 2025. |
| `/summary 2026-09-01 2026-10-15` | September 1–October 15, 2026, inclusive. |

## Summary responses

Every spending summary must show:

- The exact date range and timezone.
- Spending totals, separated by original currency.
- The number of expenses.
- A category breakdown where available.
- A clear message when no expenses match the selected period.

Provide **Previous**, **Next**, and **Choose period** buttons. Previous and Next move relative to the period displayed in that message. Choose period allows a date, month, year, or custom range. For custom ranges, Previous and Next move by the same number of local calendar days without overlapping the displayed range.

Financial calculations must be performed by the backend/database, not by AI. Preserve original transaction amounts and currencies. Do not combine different currencies into one total until a defined currency-conversion feature is implemented.

## Expense entry and confirmation

- Support natural-language expense messages without a command, for example `ข้าว 50 กาแฟ 60`.
- Keep `/diary TEXT` as an alias for `/add TEXT`.
- Parsing creates editable drafts; it never saves financial records automatically.
- Show the description, amount, currency, category, and expense date before confirmation.
- Missing or ambiguous values require clarification or user edits. Do not invent amounts, dates, or currencies.
- Prefer **Confirm**, **Cancel**, **Edit**, and **Delete** buttons over requiring users to remember commands.
- `/confirm` and `/cancel` refer to the user's pending draft. If no draft exists or it has expired, return a clear message.
- Button actions identify the specific draft or expense and validate ownership. An old message must not confirm a different, newer draft.
- Validate draft ownership, expiration, and every expense before saving. Save a batch atomically.
- Repeated confirmations, duplicate webhook deliveries, and retries must not create duplicate expenses.
- Destructive actions require confirmation.

## Account linking and preferences

- Users sign into MyExpense on the web before generating a LINE linking code.
- Link codes expire after five minutes and must be single-use. An invalid or expired code returns instructions to generate another code.
- LINE Login and LINE Messaging are separate integrations. Do not assume their user identifiers are interchangeable.
- All commands involving settings, financial data, or account changes require a linked internal MyExpense user.
- Unlinked users can access `/help` and `/link`; other commands return linking instructions without exposing financial data.
- `/language` accepts `th` and `en`.
- `/currency` accepts supported ISO currency codes. Changing the default currency does not rewrite past expenses.
- `/timezone` accepts supported IANA timezone identifiers.
- Confirm preference changes by showing the new value. `/settings` displays the current saved values.

## Recent expenses and undo

- `/recent` displays recent expenses with buttons for details, editing, and deletion.
- Edits are reviewed and validated before saving. Deletion requires explicit confirmation.
- `/undo` identifies the operation and affected expense or expenses before applying the reversal.
- Offer an **Undo** button when an operation is eligible and state its expiration.
- If the operation cannot be reversed or its undo window has expired, explain that clearly.
- Undo eligibility, expiration, authorization, and idempotency are enforced by the backend.

## Errors and unavailable features

- Unknown commands return a short explanation and a `/help` suggestion.
- Invalid arguments return a concise usage example without changing data.
- Invalid dates, unsupported currencies, invalid timezones, and invalid ranges return actionable validation messages.
- Provider failures return a controlled error without exposing credentials or internal details.
- Until Phase 2 is available, `/budget` returns an unavailable-feature message rather than fabricated budget data.

## Implementation decisions still required

- Maximum expenses per draft and draft expiration.
- Whether a new parse replaces the pending draft or requires explicitly resolving the existing one.
- Which operations support undo and the length of the undo window.
- Default `/recent` page size and pagination behavior.
- Supported currencies and maximum report date range.
- The yearly summary contract; the current API specification lists daily, weekly, monthly, and custom-period report endpoints but no dedicated yearly endpoint.

These decisions must be defined before production implementation. The command set does not require an additional website navigation page for each bot feature.
