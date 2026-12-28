# Changelog

Every change a user can notice has a line here. New lines go under Unreleased.

## Unreleased

- `item list` and the API can filter by tag.
- The journal says who made a change, in the new field `by`. `item log` and
  `member log`, and `/log` below an item or a member in the API, show all changes.
  The token names `cli` and `system` are reserved for this.
- `member forget`, and `POST /api/v1/members/{id}/forget`, erase the personal data of
  a member. New event type `member.forgotten`, new field `forgotten`, new error codes
  `member_forgotten` and `open_loans`.
- The role `read` no longer gets email addresses, phone numbers and full names.
- The API refuses unknown query parameters with `unknown_parameter`.
- `GET /api/v1/loans/{id}` contains `fee_so_far_cents` while the loan is open.
- `verify` also checks days, fees, IDs, the log and `outbox.json`.
- `hooks events` lists the events for webhooks.
- The web pages are also in German, with dates and amounts as usual there.
- `snapshot.json` has a new format, which older versions cannot read. Data of older
  versions is still loaded.

## 0.9.0 - 2026-01-18

- Reports can be written as CSV, on the command line and through the API.
- The period of `report revenue` and `report usage` can be limited with `--from`
  and `--to`.
- `config.json` with an unknown setting is now an error that names the setting.

## 0.8.0 - 2025-09-07

- Webhooks: other programs can subscribe to events, with signed deliveries and
  retries.
- Overdue reminders as the event `loan.overdue`, once per loan and day.
- `--clock-file` for rehearsing dates.

## 0.7.0 - 2025-04-26

- Loans can be renewed twice.
- The due day moves to the next open day (`open_days`, `closed_dates`).
- Items can be retired.

## 0.6.0 - 2024-11-10

- Web pages for the desk with login, item and member lists and the loans page.
- Lists are sorted the way people count: "Ladder 2" comes before "Ladder 10".

## 0.5.0 - 2024-06-15

- JSON API under `/api/v1` with tokens and roles.
- `compact` moves the journal into a snapshot.

## 0.4.0 - 2024-02-03

- Deposits. The fee of a loan never exceeds the deposit.
- `import members`.

## 0.3.0 - 2023-08-20

- First version used at the desk: items, members, loans, `import items`.
