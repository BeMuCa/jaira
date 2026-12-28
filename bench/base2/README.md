# toolshed

The lending desk of a neighbourhood tool library in one program: a list of items
and members, loans with due days and fees, web pages for the people at the desk,
a JSON API, reminders and webhooks.

It needs no database and no other service. All data is in one directory of plain
files that you can read, back up and keep in version control.

## Build

Go 1.26 or newer, no other dependencies:

    go build -o toolshed ./cmd/toolshed

## Quick start

    ./toolshed --data shed init --name "Tool Library Lindenhof"
    ./toolshed --data shed import items examples/items.csv
    ./toolshed --data shed import members examples/members.csv
    ./toolshed --data shed lend I-0001 M-0002
    ./toolshed --data shed serve

`init` prints a token for the web pages at <http://127.0.0.1:8080>.

## Commands

    toolshed [--data <dir>] [--clock-file <file>] <command> [arguments]

| Global flag | Environment | Meaning |
|---|---|---|
| `--data <dir>` | `TOOLSHED_DATA` | data directory, `data` if nothing is given |
| `--clock-file <file>` | `TOOLSHED_CLOCK_FILE` | read the time from a file, see [Rehearsing dates](#rehearsing-dates) |

Global flags may stand before or after the command, and a flag wins over the
environment. Flags and arguments of a command may be mixed; after `--` everything
is an argument. IDs may be typed short: `i-7` means `I-0007`. Amounts are written
as `12.50`, `12,50` or `12`, days as `2026-03-31`.

`toolshed help` lists the commands and `toolshed help <command>` the flags of one.

### Data directory

| Command | What it does and prints |
|---|---|
| `init [--name <text>] [--timezone <zone>]` | Creates the directory with a `config.json` and an admin token. Prints `created <file>` and `admin token: <token>`. Fails if there is a `config.json` already. |
| `serve [--listen <address>]` | Runs web pages, API, reminders and webhooks until SIGINT or SIGTERM. The first line on standard output is `listening on http://<host>:<port>` with the address in use, also for port 0. The log goes to standard error. |
| `import items <file>` | Adds an item for every row of a CSV file, `-` reads standard input. Prints `imported 24 items`. |
| `import members <file>` | The same for members. |
| `compact` | Moves the journal into a snapshot. Prints `compacted: 24 items, 10 members, 3 loans, last event 41`. |
| `verify` | Checks that the records, the log and the waiting webhook deliveries fit together. Prints `ok: 24 items, ...`, or one line per problem that names the record, and exits with 1. |
| `hooks events [--json]` | Lists the events a webhook can subscribe to, with their data. |

### Items

| Command | What it does and prints |
|---|---|
| `item add <name> [--category <text>] [--tags <a,b>] [--copies <n>] [--fee <amount>] [--deposit <amount>] [--notes <text>]` | Adds an item, one copy unless told otherwise. Prints `I-0025 Hand saw`. |
| `item list [--search <words>] [--category <text>] [--tag <tag>] [--available] [--all] [--sort <key>] [--json]` | Lists the items, retired ones only with `--all`. Sort keys: `id` (default), `name`, `category`, `fee`. |
| `item show <item> [--json]` | Shows an item and the loans that are open. |
| `item edit <item> [--name <text>] ...` | Changes the fields whose flags are given; the flags are those of `item add`. |
| `item retire <item>` | Takes an item out of lending. Copies that are lent can still come back. |
| `item log <item> [--sort <key>] [--json]` | Shows every change of the item and its loans: time, by whom, what. Sort key: `seq`, the oldest change first. |

### Members

| Command | What it does and prints |
|---|---|
| `member add <name> [--email <address>] [--phone <number>] [--tier basic\|plus\|staff]` | Adds a member, tier `basic` unless told otherwise. Prints `M-0011 Ada Brandt`. |
| `member list [--search <words>] [--tier <tier>] [--blocked] [--all] [--sort <key>] [--json]` | Lists the members, forgotten ones only with `--all`. Sort keys: `id` (default), `name`, `tier`. |
| `member show <member> [--json]` | Shows a member and the loans that are open. |
| `member block <member>`, `member unblock <member>` | Keeps a member from borrowing, or lets them borrow again. |
| `member log <member> [--sort <key>] [--json]` | Shows every change of the member and their loans, like `item log`. |
| `member forget <member>` | Erases name, email address and phone number everywhere in the data directory; this cannot be undone. Refused while something is lent to the member. The loans stay, with the name `former member`. Prints `M-0011 former member is forgotten`. |

### Loans

| Command | What it does and prints |
|---|---|
| `lend <item> <member>` | Prints `L-00001 Hand saw lent to Ada Brandt, due on 2026-03-16`. |
| `return <loan>` | Prints `L-00001 Hand saw returned by Ada Brandt, fee 3.75`. |
| `renew <loan>` | Prints `L-00001 Hand saw renewed, due on 2026-03-30`. |
| `loan list [--status open\|overdue\|returned] [--item <item>] [--member <member>] [--sort <key>] [--json]` | Lists the loans; `open` includes the overdue ones. Sort keys: `id` (default), `due`, `lent`. |
| `loan show <loan> [--json]` | Shows a loan, with the fee so far while it is open. |

A minus in front of a sort key turns the order around: `--sort -fee`.

### Reports

| Command | What it shows |
|---|---|
| `report overdue` | Loans that should have been back, with the contact data of the member. |
| `report revenue [--from <day>] [--to <day>]` | Fees of the returned loans per month, and what the open loans have cost so far. |
| `report usage [--from <day>] [--to <day>]` | How often and how long each item was lent. |

All reports take `--format table|csv|json` (default `table`), `--json` is short
for `--format json`. The period includes both days, so a year is
`--from 2026-01-01 --to 2026-12-31`. Revenue counts a loan on the day it came
back, usage on the day it was lent.

### JSON output

Every command that lists or shows something has `--json`. It prints an array for
lists and an object for `show`. The objects have the same fields and values as in
the API, see [docs/api.md](docs/api.md). The JSON of the reports is also described
there.

### Exit codes

| Code | Meaning |
|---|---|
| 0 | done |
| 1 | failure, for example an unknown ID, an invalid value or a file that cannot be read |
| 2 | mistake on the command line |
| 3 | the data directory is in use by another process |
| 4 | refused by a rule of the desk |

Messages about errors go to standard error and start with `toolshed: `.

Only one process can use a data directory. While `serve` is running, use the web
pages or the API instead of the commands.

## The rules of the desk

- A loan runs 7, 14 or 28 days for the tiers basic, plus and staff. If the
  library is closed on the last day, the loan is due on the next open day.
- A member can have 3, 6 or 10 loans at a time.
- Nobody can borrow while blocked or while a loan is overdue. Returning is always
  possible.
- Items that are retired or have no copy left cannot be lent.
- A loan can be renewed twice, each time by another loan period from its due day.
  This is not possible once it is overdue, for a blocked member or for a retired
  item.
- The number of copies cannot be set below the number of copies that are lent.
- An email address belongs to one member only.
- A member who wants to leave can be forgotten once everything is back. The record
  cannot be used any more after that; whoever returns is added as a new member.

Fees are explained in [docs/fees.md](docs/fees.md).

## Settings

`config.json` in the data directory. Everything that is missing has the default;
unknown settings are an error. A complete example is in
[examples/config.json](examples/config.json).

| Setting | Default | Meaning |
|---|---|---|
| `name` | `"Tool Library"` | shown on every page |
| `timezone` | `"Europe/Berlin"` | decides when a day begins |
| `listen` | `"127.0.0.1:8080"` | address of `serve` |
| `tokens` | `[]` | list of `{name, token, role}`; role `read`, `desk` or `admin`, token at least 8 characters. The name appears in the log of the items and members; `cli` and `system` are reserved |
| `open_days` | `["mon", ..., "sat"]` | days of the week the library is open: `mon tue wed thu fri sat sun` |
| `closed_dates` | `[]` | single days it is closed, like `"2026-12-24"` |
| `loan_days` | `{"basic": 7, "plus": 14, "staff": 28}` | days of a loan |
| `max_loans` | `{"basic": 3, "plus": 6, "staff": 10}` | loans at a time |
| `page_size` | `25` | rows on a page and in an API list, 1 to 200 |
| `hooks` | `[]` | webhooks, see [docs/api.md](docs/api.md#webhooks) |
| `hook_timeout` | `"5s"` | time a receiver has to answer, at most `"1m"` |
| `reminder_hour` | `9` | hour from which overdue reminders are sent, 0 to 23 |

`serve` reads the settings once at the start.

`toolshed` speaks plain HTTP. If it is reachable from outside, put a proxy with
TLS in front of it.

## CSV files

The first line names the columns, in any order. Only `name` is required, unknown
columns are an error. The separator is a comma, the encoding UTF-8. If a row
cannot be added, the error names its line.

| File | Columns |
|---|---|
| items | `name`, `category`, `tags` (separated by `;`), `copies` (default 1), `daily_fee`, `deposit` (amounts, default 0), `notes` |
| members | `name`, `email`, `phone`, `tier` (default `basic`), `joined_on` (default today) |

The import always creates new records.

## Web pages

Log in with a token of the role `desk` or `admin`. A session lasts 12 hours. The
pages are in English or German, as set in the browser. The
addresses, forms and the structure of the tables are described in
[docs/api.md](docs/api.md#web-pages).

## Rehearsing dates

With `--clock-file` the program reads the time from a file, one line like
`2026-03-02T10:00:00+01:00`, and reads it again whenever it needs the time. This
is meant for trying out reminders and due days on a copy of the data: start
`serve`, write a later time into the file and see what happens. Jobs and webhook
retries follow the file within a fraction of a second. Only the timeouts of
network connections use the real time.

## Older versions

Data directories of every earlier version can be used as they are; nothing has to be
converted. [docs/journal.md](docs/journal.md#earlier-formats) has the details.

## More

- [docs/architecture.md](docs/architecture.md) - how the parts fit together
- [docs/api.md](docs/api.md) - API, webhooks and web pages
- [docs/fees.md](docs/fees.md) - how a fee is computed
- [docs/journal.md](docs/journal.md) - the files in the data directory
- [docs/conventions.md](docs/conventions.md) - rules for changing the code
- [CHANGELOG.md](CHANGELOG.md)
