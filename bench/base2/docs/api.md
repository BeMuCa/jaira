# API, webhooks and web pages

- [Basics](#basics)
- [Items](#items)
- [Members](#members)
- [Loans](#loans)
- [Log](#log)
- [Reports](#reports)
- [Health](#health)
- [Error codes](#error-codes)
- [Webhooks](#webhooks)
- [Web pages](#web-pages)

## Basics

All endpoints are below `/api/v1` and speak JSON in UTF-8. Send the token in the
header `Authorization: Bearer <token>`.

| Role | May |
|---|---|
| `read` | all GET endpoints |
| `desk` | also create members, lend, return and renew |
| `admin` | also create items and forget members |

Times are RFC 3339 in UTC with whole seconds, days are `YYYY-MM-DD`, amounts are
whole cents. IDs must be written in full (`I-0007`).

A request body is one JSON object of at most 64 KiB. Unknown fields are refused.
HEAD works wherever GET does.

Every answer has the header `X-Request-Id`. A request may bring its own ID there
(up to 64 letters, digits, `.`, `_`, `-`); it also appears in the log.

### Personal data

Name, email address and phone number of a member are personal data. The role `read`
does not get them: `email` and `phone` are missing in its answers, and a name is
shortened to the first name and an initial, `Ada B.`. This holds for every answer
that is about a member or names one, in JSON and in CSV, and for searching too: `q`
does not match what the role cannot see.

### Errors

    HTTP/1.1 409 Conflict

    {"error":{"code":"no_copy_left","message":"no copy of I-0003 is left, copies: 1","field":""}}

`code` is stable, `message` is for people and may change. `field` is the name of
the JSON field or query parameter at fault, or `""`.

### Lists

    {"data":[...],"total":31,"next_cursor":"bmFtZXxJLTAwMjU"}

| Parameter | Meaning |
|---|---|
| `limit` | rows per page, 1 to 200; default is `page_size` from the settings |
| `cursor` | the `next_cursor` of the page before, with the same `sort` |
| `sort` | sort key of the list, `-` in front turns the order around; default is by ID |

`total` counts all rows that match the filters. `next_cursor` is `""` on the last
page. Treat the cursor as opaque. Rows with an equal sort key are ordered by ID.
Every endpoint that answers with a list works like this.

### Unknown parameters

A query parameter that an endpoint does not know is refused with 400
`unknown_parameter`, and `field` names it. The parameters of an endpoint are the
ones listed here, for a list also `limit`, `cursor` and `sort`.

## Items

    {"id":"I-0003","name":"Circular saw","category":"Power tools","tags":["saw","wood"],
     "copies":1,"daily_fee_cents":575,"deposit_cents":9000,"notes":"","retired":false,
     "added_at":"2026-03-02T09:00:00Z","out":0,"available":1}

`out` is the number of copies that are lent, `available` the number that can be
borrowed now. It is 0 for a retired item.

### GET /api/v1/items

Sort keys `id`, `name`, `category`, `fee`. Filters:

| Parameter | Meaning |
|---|---|
| `q` | words that must all occur in ID, name, category, tags or notes, ignoring case and accents |
| `category` | exact category, ignoring case |
| `tag` | one tag |
| `available` | `true`: at least one copy can be borrowed; `false`: none |
| `retired` | `false` (default), `true` or `all` |

### GET /api/v1/items/{id}

Answers 200 with the item and an `ETag` header, or 404.

### POST /api/v1/items

Role `admin`. Answers 201 with the item and its address in `Location`.

| Field | Type | |
|---|---|---|
| `name` | string | required, at most 120 characters |
| `category` | string | |
| `tags` | array of strings | stored in lower case with dashes, at most 12 |
| `copies` | number | 1 to 999, default 1 |
| `daily_fee_cents` | number | default 0 |
| `deposit_cents` | number | default 0 |
| `notes` | string | at most 2000 characters |

## Members

    {"id":"M-0001","name":"Ada Brandt","email":"ada.brandt@example.org","phone":"030 5550101",
     "tier":"plus","joined_at":"2023-04-14T22:00:00Z","blocked":false,"forgotten":false,
     "open_loans":2,"overdue_loans":0}

`open_loans` includes the overdue ones. For the role `read` see
[Personal data](#personal-data).

### GET /api/v1/members

Sort keys `id`, `name`, `tier`. Filters: `q` (words in ID, name, email or phone),
`tier` (`basic`, `plus`, `staff`), `blocked` (`true` or `false`), `forgotten`
(`false` (default), `true` or `all`).

### GET /api/v1/members/{id}

Answers 200 with the member, or 404.

### POST /api/v1/members

Role `desk`. Fields `name` (required), `email`, `phone`, `tier` (default `basic`).
Answers 201 with the member and `Location`; 409 `email_taken` if another member has
the address.

### POST /api/v1/members/{id}/forget

Role `admin`, no body. Erases the personal data of a member, see
[journal.md](journal.md#forgetting-a-member). Answers 200 with what is left: the
name is `former member`, `email` and `phone` are `""` and `forgotten` is `true`.
Loans keep their `member_id` and show the name `former member`. 404 for an unknown
ID, 409 `open_loans` while something is lent to the member, 409 `member_forgotten`
the second time.

## Loans

    {"id":"L-00001","item_id":"I-0003","member_id":"M-0002","lent_at":"2026-03-02T09:00:00Z",
     "due_on":"2026-03-09","returned_at":"2026-03-05T16:20:11Z","fee_cents":1725,"renewals":0,
     "item_name":"Circular saw","member_name":"Bela Moreno","status":"returned"}

`status` is `open`, `overdue` or `returned`. While a loan is not returned,
`returned_at` is missing and `fee_cents` is 0. The name of the member is shortened
for the role `read`, see [Personal data](#personal-data).

### GET /api/v1/loans

Sort keys `id`, `due`, `lent`. Filters: `status` (`open`, which includes overdue
loans, `overdue` or `returned`), `item` and `member` (an ID).

### GET /api/v1/loans/{id}

Answers 200 with the loan, or 404. While the loan is not returned there is also
`fee_so_far_cents`, the fee if it came back now.

### POST /api/v1/loans

Role `desk`. Fields `item_id` and `member_id`, both required. Answers 201 with the
loan and `Location`. An unknown ID is 404 with `field` naming which one.
Refusals, all 409, in the order they are checked: `member_forgotten`, `member_blocked`,
`member_overdue`, `loan_limit`, `item_retired`, `no_copy_left`.

### POST /api/v1/loans/{id}/return

Role `desk`, no body. Answers 200 with the loan and its fee, 404, or 409
`already_returned`.

### POST /api/v1/loans/{id}/renew

Role `desk`, no body. Answers 200 with the loan, 404, or 409 with, in this order,
`already_returned`, `member_blocked`, `item_retired`, `loan_overdue` or
`renewal_limit`.

## Log

    {"seq":17,"at":"2026-03-02T09:00:00Z","by":"front desk","type":"loan.lent","item_id":"I-0003",
     "member_id":"M-0002","loan_id":"L-00001","changes":{"due_on":"2026-03-09"}}

An entry is one change: when it was made, by whom and what is different since then.
`by` is the name of the token, `cli` for the command line and `system` for what the
program does by itself; it is `""` for a change made before version 0.10. `type` is
the [event type](#events). IDs that do not play a part are missing.

| Type | `changes` |
|---|---|
| `item.edited` | the fields that were changed, with the new values |
| `item.retired` | `retired` |
| `member.blocked`, `member.unblocked` | `blocked` |
| `member.forgotten` | `forgotten` |
| `loan.lent`, `loan.renewed` | `due_on` |
| `loan.returned` | `fee_cents` |
| all others | nothing, `{}` |

The log contains no personal data. Changes that were already in a snapshot of
version 0.9 or older are not in it.

### GET /api/v1/items/{id}/log

Every change of the item and of its loans, as a [list](#lists). Sort key `seq`, the
oldest change comes first; no filters. 404 for an unknown item.

### GET /api/v1/members/{id}/log

The same for a member.

## Reports

`format=csv` answers with a CSV file instead of JSON. `from` and `to` limit the
period, both days included; without them it is open on that side. Reports are not
divided into pages.

### GET /api/v1/reports/overdue

    {"today":"2026-03-12","loans":[{"loan_id":"L-00001","item_id":"I-0003","item_name":"Circular saw",
     "member_id":"M-0002","member_name":"Bela Moreno","email":"bela@example.org","phone":"030 5550102",
     "due_on":"2026-03-09","days_late":3,"fee_so_far_cents":6612}]}

The oldest due day comes first. CSV columns: `loan_id`, `item_id`, `item_name`,
`member_id`, `member_name`, `email`, `phone`, `due_on`, `days_late`, `fee_so_far`.
For the role `read` the fields and columns `email` and `phone` are missing.

### GET /api/v1/reports/revenue

Parameters `from`, `to`.

    {"from":"2026-01-01","to":"","months":[{"month":"2026-03","returns":4,"fee_cents":5100}],
     "returns":4,"fee_cents":5100,"open_loans":2,"open_fee_cents":1450}

Months without a return are left out. `open_loans` and `open_fee_cents` describe
the loans that are open now and do not depend on the period. CSV columns: `month`,
`returns`, `fees`.

### GET /api/v1/reports/usage

Parameters `from`, `to`.

    {"from":"","to":"","items":[{"item_id":"I-0003","name":"Circular saw","category":"Power tools",
     "lent":3,"renewals":1,"days_out":19,"last_lent_on":"2026-03-02"}]}

The item lent most often comes first. Items that were never lent have zeros and an
empty `last_lent_on`; retired items are only listed if they were lent. CSV columns
are the same names. Amounts in CSV files are written like `12.50`.

## Health

`GET /healthz` needs no token and answers `{"seq":41,"status":"ok"}`; `seq` is the
number of the last event.

## Error codes

| Status | Code | Meaning |
|---|---|---|
| 400 | `bad_json` | the body is empty, no JSON object, or has an unknown field or a wrong type |
| 400 | `bad_query` | a query parameter has a wrong value |
| 400 | `unknown_parameter` | the endpoint does not know the query parameter |
| 401 | `unauthorized` | no token or an unknown one |
| 403 | `forbidden` | the role of the token is not sufficient |
| 404 | `not_found` | no such record or endpoint |
| 405 | `method_not_allowed` | see the header `Allow` |
| 409 | `member_forgotten` | the personal data of the member was erased, the record is closed |
| 409 | `open_loans` | the member cannot be forgotten before everything is back |
| 409 | `member_blocked` | the member is blocked |
| 409 | `member_overdue` | the member has an overdue loan |
| 409 | `loan_limit` | the member has the maximum number of loans |
| 409 | `item_retired` | the item is retired |
| 409 | `no_copy_left` | all copies are lent |
| 409 | `email_taken` | another member has this address |
| 409 | `already_returned` | the loan was returned before |
| 409 | `loan_overdue` | an overdue loan cannot be renewed |
| 409 | `renewal_limit` | the loan was renewed twice |
| 413 | `body_too_large` | more than 64 KiB |
| 422 | `invalid` | a field has a value that is not allowed |
| 500 | `internal` | a failure of the program, details are in the log |

On the command line there is also `copies_in_use`: the number of copies cannot be
set below the number that is lent.

## Webhooks

An entry in `hooks` in `config.json` subscribes a program to events:

    {"name": "mailer", "url": "http://127.0.0.1:9090/toolshed", "secret": "change-me-hook",
     "events": ["loan.overdue", "item.*"]}

`events` lists event types, groups like `loan.*`, or `*` for all. A name that no
event has is an error in the settings.

### Events

Every kind of change has an event of its own, and there is no change without one.
`toolshed hooks events` prints this table.

| Type | Sent when | Fields of `data` |
|---|---|---|
| `item.added` | an item was added | `id`, `name`, `category`, `tags`, `copies`, `daily_fee_cents`, `deposit_cents`, `notes`, `retired`, `added_at` |
| `item.edited` | an item was changed | `id`, `name`, `category`, `tags`, `copies`, `daily_fee_cents`, `deposit_cents`, `notes`, `retired`, `added_at` |
| `item.retired` | an item was taken out of lending | `id` |
| `member.added` | a member was added | `id`, `name`, `email`, `phone`, `tier`, `joined_at`, `blocked`, `forgotten` |
| `member.blocked` | a member was blocked | `id` |
| `member.unblocked` | a member may borrow again | `id` |
| `member.forgotten` | the personal data of a member was erased | `id` |
| `loan.lent` | an item was lent | `id`, `item_id`, `member_id`, `lent_at`, `due_on`, `fee_cents`, `renewals` |
| `loan.renewed` | a loan was renewed | `id`, `due_on` |
| `loan.returned` | an item came back | `id`, `returned_at`, `fee_cents` |
| `loan.overdue` | a loan is overdue, once per loan and day | `id`, `item_id`, `member_id`, `due_on`, `day` |

`loan.overdue` is sent from `reminder_hour` on. The fields mean the same as in the
answers of the API.

### Deliveries

A delivery is a POST with the body

    {"id":"evt-000017","type":"loan.lent","at":"2026-03-02T09:00:00Z","data":{...}}

where `data` has the fields of the table above, and these headers:

| Header | Content |
|---|---|
| `X-Toolshed-Event` | the event type |
| `X-Toolshed-Delivery` | ID of the delivery: event ID and name of the hook, the same for every attempt |
| `X-Toolshed-Signature` | `sha256=` and the HMAC-SHA256 of the body with the secret, in lower case hex |

Every answer with a status of 2xx within `hook_timeout` counts as delivered.
Redirects are not followed. After a failure the delivery is tried again after 1 s,
5 s, 30 s, 2 min and 10 min, then it is given up. Receivers should use the
delivery ID to recognise a repeated delivery.

Webhooks are sent by `serve`. Changes made on the command line do not cause any.

A delivery that is still to be made when a member is forgotten is sent without the
personal data.

## Web pages

All pages but the login need a session. Without one, a GET is redirected (303) to
`/login?next=<path>`, a POST to `/login`. The session is kept in the cookie
`toolshed_session`.

| Address | Content |
|---|---|
| `GET /` | redirects to `/items` |
| `GET /login` | form `#login` |
| `GET /items` | table `#items`; parameters `q`, `sort` (`id`, `name`, `category`, `fee`), `page` |
| `GET /items/{id}` | details `dl#item`, open loans in table `#item-loans` |
| `GET /members` | table `#members`; parameters `q`, `sort` (`id`, `name`, `tier`), `page` |
| `GET /members/{id}` | details `dl#member`, open loans in table `#member-loans` |
| `GET /loans` | forms `#lend` and `#return`, open loans in table `#loans`; parameter `page`; `item` and `member` fill the form |

Lists are sorted by name, the open loans by due day; `-` in front of a sort key
turns the order around. A page has `page_size` rows. Retired items are not in the
item list, forgotten members not in the member list. An unknown record or address is 404, an unknown sort key 400.

### Language

Pages are in English or German. The browser decides with `Accept-Language`; English
is used if it asks for neither. The answer names the language in `Content-Language`
and in `<html lang>`.

| | English | German |
|---|---|---|
| Day | `2026-03-09` | `09.03.2026` |
| Time | `2026-03-02 15:04` | `02.03.2026 15:04` |
| Amount | `12.50` | `12,50` |

Addresses, IDs, classes, `data-id` and `data-code` are the same in every language.
The texts below are the English ones. The API always answers in English.

### Forms

| Address | Fields | Answer |
|---|---|---|
| `POST /login` | `token`, `next` (optional path) | 303 to `next` or `/items`; 401 for an unknown token, 403 for the role `read` |
| `POST /logout` | `csrf` | 303 to `/login` |
| `POST /loans/lend` | `csrf`, `item_id`, `member_id` | 303 to `/loans?done=<loan>`; 404 or 409 with the page and the error |
| `POST /loans/return` | `csrf`, `loan_id` | the same |

IDs may be typed short here. `csrf` is the value of the hidden field `csrf` that
every page has in its logout form; a missing or wrong value is answered with 403.

### Structure

Every row has the ID of its record in `data-id` and a class on every cell:

| Table | Row | Cells |
|---|---|---|
| `#items` | `tr.item#item-I-0003` | `id`, `name`, `category`, `fee`, `available` |
| `#members` | `tr.member#member-M-0002` | `id`, `name`, `tier`, `loans`, `status` |
| `#loans` | `tr.loan#loan-L-00001` | `id`, `item`, `member`, `lent`, `due`, `status`, `action` |
| `#item-loans` | `tr.loan#loan-L-00001` | `id`, `member`, `lent`, `due`, `status` |
| `#member-loans` | `tr.loan#loan-L-00001` | `id`, `item`, `lent`, `due`, `renewals`, `status`, `fee` |

- `available` reads `2 of 3`, amounts read `12.50`.
- The row of a loan also has the class `open` or `overdue`.
- The status of a member is `active`, `overdue` or `blocked`, on the page of a
  former member `forgotten`.
- `fee` in `#member-loans` is the fee so far.
- `dl#item` has `dd` elements with the classes `id`, `category`, `tags`,
  `available`, `fee`, `deposit`, `added`, `status` (`active` or `retired`) and
  `notes`; the name is the `h1`.
- `dl#member` has `id`, `email`, `phone`, `tier`, `joined` and `status`.
- An empty table is replaced by `p.empty`.
- `nav.pager` contains `a.prev`, `span.page` (`Page 1 of 3`), `span.total`
  (`31 in total`) and `a.next`; the links are missing at the ends of the list.
- `p.notice` confirms what was done. `p.error` says what went wrong; for a refusal
  of the desk it has the error code in `data-code`.
