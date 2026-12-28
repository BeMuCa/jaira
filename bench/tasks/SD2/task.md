There are twelve tasks. All of them have to be done, in this repository, so that they work together. The rules in docs/ apply to everything new.

## Task 1

title: Filter the item list on the web by category and availability
goal: At the desk you narrow the web item list down to one category and to items that can be borrowed right now, and keep that view while searching, sorting and paging.
context: The desk has about 900 items. The web item list only has the text search. People scroll through pages of drills that are all lent out. The desk pins filtered views as bookmarks on the shared tablet.
done when:
- The item list page has a select named `category` (empty value: all; otherwise every category that has at least one item that is not retired) and a checkbox named `available` (value `1`: only items that could be lent out at this moment).
- Results, number of results, pager and sort links follow the filter, whatever characters a category contains. What happened at the desk or through the API a moment ago is taken into account.
- No match, also for an unknown category, shows a sentence saying so (element with class `empty`) and a link that clears all filters.

## Task 2

title: Idempotency-Key for lending through the API
goal: A kiosk that repeats a lending request because the network dropped the answer never creates a second loan.
context: The kiosk in the entrance hall uses POST /api/v1/loans over a poor wireless link. When the answer gets lost it sends the request again, sometimes seconds later, sometimes after the nightly restart, and the desk ends up with two loans for one drill.
done when:
- POST /api/v1/loans accepts the optional header `Idempotency-Key` (1 to 128 printable ASCII characters, anything else is 400 `invalid_idempotency_key`).
- For 24 hours the same key with the same content (the same JSON values, however written) gets the status and body of the first answer and the header `Idempotent-Replay: true`, and nothing else happens. The same key with different content is 422 `idempotency_key_reused`.
- A refused request is not remembered: the same key may succeed later. Every token has its own keys.
- After 24 hours a key is forgotten, also in the data directory, whether or not anybody ever runs `compact`.

## Task 3

title: Reservations with a waiting list
goal: A member can queue for an item that is lent out, and gets it before anybody else once it comes back.
context: Popular items (the floor sander, the big ladder) are lent out all the time. Today the desk keeps a paper list. It gets lost, and whoever stands there first when an item comes back takes it.
done when:
- `POST /api/v1/items/{id}/reservations` with `{"member_id": "..."}` puts the member at the end of the waiting list and answers 201 with the reservation: `id` (like `R-0001`), `item_id`, `member_id`, `created_at`, `status` (`waiting`, `ready`, `fulfilled`, `cancelled`, `expired`), `position` (1 is next; 0 once it is not waiting any more), `hold_until` (RFC 3339, null unless ready). `GET /api/v1/items/{id}/reservations` lists the open ones under `reservations`, ready first, then waiting in order; `DELETE /api/v1/reservations/{id}` cancels one (204). Roles as for lending.
- Refused with 409: `copy_available` when a copy could be lent to anybody right now, `already_reserved` when the member has an open reservation for the item, `already_borrowed` when the member has it on loan. Blocked member and retired item as for lending.
- When a copy comes back, the first one waiting becomes `ready` and holds that copy for 48 hours: only that member can borrow it, whatever way it is lent; anybody else is refused with `held_for_reservation`. Lending it to that member makes the reservation `fulfilled`. Several copies hold for several members. The same happens when a copy becomes free in any other way.
- A hold that is not used in time becomes `expired` by itself, and the copy goes to the next one waiting. Cancelling a ready reservation passes the copy on at once. A member who may no longer borrow does not keep anybody waiting: the hold passes to the next one when that member is blocked.
- A loan cannot be renewed while somebody is waiting for the item (`reserved_by_others`). A held copy is not available, wherever availability is shown or used.
- The event `reservation.ready` is sent once per reservation that becomes ready.
- Command line: `toolshed reserve <item> <member>`, `toolshed reservation list [--item <id>] [--member <id>]`, `toolshed reservation cancel <id>`. The web item page shows the open reservations (table with id `reservations`).

## Task 4

title: Import items again without creating duplicates
goal: The yearly inventory spreadsheet can be imported again and again: known items are updated, new ones are added, and a file with a mistake changes nothing.
context: Items are maintained in a spreadsheet once a year and exported as CSV. `toolshed import items` only ever creates, so the second import doubled the whole catalogue. And when a line in the middle was wrong, everything above it was already created. The spreadsheet program writes what it likes: byte order mark, semicolons (then with amounts like `12,50`), Windows line ends, cells with line breaks.
done when:
- `toolshed import items <file> --mode upsert` matches lines to existing items by the column `id`: a known id updates the item, an empty id adds one, an unknown id is an error. `--mode create` stays the default and behaves as today for a correct file.
- Only columns that are in the file are updated. An empty cell clears an optional value and is an error for a required one. `copies` cannot go below the number of copies that are lent out or held for somebody.
- All or nothing, in both modes and for `import members` as well, whatever happens while it runs: if any line has a mistake nothing is changed, all mistakes are printed, each with the line in the file where that record starts and the column, and the exit code is 1. The same id twice in one file is a mistake that names both lines.
- The summary of `--mode upsert` is one line on stdout: `added 3, updated 2, unchanged 40`. An item whose values do not change is unchanged and leaves no trace. `--dry-run` prints the same summary or mistakes and changes nothing.

## Task 5

title: Webhooks arrive twice and a slow receiver blocks the desk
goal: Webhooks are delivered reliably without ever holding up the desk or one another.
context: Reports from the last weeks. (1) After the machine was switched off hard, the bookkeeping got yesterday's `loan.returned` calls again, dozens of them, that it had answered with 200 long ago. (2) On Tuesday the bookkeeping server was very slow, and lending at the desk took ten seconds per item. (3) When the bookkeeping server is down, the door display, which is a second receiver, gets nothing either until the first one is back. (4) An event that had failed several times started again with fast retries after a restart, instead of going on with the long pauses. Nobody has looked for the causes yet.
done when:
- What a receiver answered with 2xx is not sent to it again, whatever happens to the program in between (a repeat is only acceptable for a call that was under way at the moment of a hard kill). What the desk accepted is delivered in the end, also after a hard kill; every try of the same event carries the same X-Toolshed-Delivery.
- The desk never waits for a receiver. Receivers do not wait for one another. One receiver gets its events in the order they happened: a later one is not sent before the earlier one was delivered or given up.
- Tries made so far and the time of the next one survive a restart; pauses and number of tries stay as documented.
- Removing a receiver from the configuration drops its open deliveries; a new receiver gets only events from then on.
- For each cause found there is a test that fails without the fix.

## Task 6

title: One place that works out the fee
goal: Everybody sees the same fee for a loan, wherever they look, and days on which the desk is closed cost nothing.
context: A member paid 14.00 at the desk after the member page had said 12.50 the minute before, and the revenue report showed a third number. The rules are written down in docs/fees.md. The board of the association also decided a new rule: days on which the desk is closed are free.
done when:
- The fee of a loan, open or returned, is the same everywhere it is shown, sent or summed up, follows docs/fees.md, and is worked out in one place in the code.
- New rule: closed days (weekdays that are not open days, and closed dates) are not charged, neither in the normal nor in the late part. A loan that would then cost nothing costs one day.
- Loans returned before this change keep the fee that was charged then.
- docs/fees.md contains the new rule with a worked example.

## Task 7

title: Undo a change
goal: A slip at the desk is put right in one step, and afterwards nothing counts that should not count.
context: Somebody scans the wrong drill, or takes back the wrong loan. Today the desk lends and returns again until it looks right. The member then has a fee that nobody understands, and the reports count loans that never happened.
done when:
- `POST /api/v1/log/{seq}/undo` (no body; role `desk` for loans, `admin` for items and members) and `toolshed undo <seq>` take back the change with this number of the log. They answer 200 with, or print with `--json`, the log entry of the undoing. It can be done for `loan.lent`, `loan.returned`, `loan.renewed`, `item.edited`, `item.retired`, `member.blocked` and `member.unblocked`; anything else is refused with 409 `cannot_undo`, an unknown number is 404.
- Afterwards everything is as if the change had not been made: due day, fee, availability, counters, reports, lists and pages. Only the log still has it, together with the undoing; answers that are remembered for an `Idempotency-Key` stay as they are. A loan whose lending was undone has the status `undone` and the fee 0, counts nowhere, is found with `status=undone` and is not in the list otherwise.
- Refused with 409 `cannot_undo`, and nothing changes: when the change is older than 24 hours, when it was already undone, when the loan, or the same field of the item or member, has been changed again since, and when the undoing would break a rule about copies (the copy that came back is out again or was fetched by the one who had it reserved; fewer copies than are lent).
- Reservations follow: a copy that becomes free by undoing goes to the first one waiting; when a return is undone, the reservation that became ready through it waits again at its old place.
- The web member page and the web item page have a button for undoing next to the open loans, for the lending itself or its last renewal, whichever was later, as long as it is possible.

## Task 8

title: Take in what the kiosk did while the network was down
goal: What was lent and returned at the kiosk during an outage is entered afterwards, once, with the time at which it happened.
context: The network of the entrance hall was down for a whole Saturday. The kiosk let people take and bring back tools and kept a list. On Monday somebody typed forty lines, with Monday's date, so everybody paid two days more.
done when:
- `POST /api/v1/sync` (role `desk`) takes `{"changes":[{"key","at","type","item_id","member_id","loan_id","loan_key"}, ...]}`, 1 to 500 changes (the body may be up to 1 MiB here), `type` `lend` (`item_id`, `member_id`) or `return` (`loan_id`, or `loan_key`: the key of an earlier `lend` in this or an earlier request). `key` has 1 to 128 printable ASCII characters. `at` is not in the future and not more than 7 days ago. A request with a mistake in its form is refused as a whole and changes nothing.
- It answers 200 with `results` in the same order: `key`, `status` (`applied`, `duplicate`, `refused`), `loan_id`, and for a refused one `error` like everywhere. The changes are worked through in the order of `at`, those with the same time in the order of the list. One that is refused does not stop the others.
- A change counts from `at`: due day, days late, fee, months in reports, `lent_at`, `returned_at`. The log shows the time at which it happened in `at` and has `recorded_at` as well, the time it was entered.
- A key that was applied before is a `duplicate` with the same `loan_id` and changes nothing, also after a restart, for 30 days. Keys belong to the token, and have nothing to do with `Idempotency-Key`.
- The tool has already left the house: a `lend` is applied although the member is blocked, has an overdue loan or too many loans, or the copy is held for somebody else; the result then has `warning` with the code that a lending at the desk would have been refused with. If the copy was held, the reservation waits again at its old place. Without a copy on the shelf, for a retired item, for a forgotten or unknown member it is refused. A return before the time of the lending is refused with `return_before_lending`, one with an unknown `loan_key` with `not_found`.

## Task 9

title: A second server that follows the first
goal: When the machine at the desk breaks, another one has everything and takes over; until then it answers questions.
context: The old laptop at the desk died in the middle of a Saturday. The backup was from Thursday.
done when:
- `toolshed serve --follow <url>` in a data directory of its own (new, or one that followed the same server before) copies everything from the server at that address and keeps up with it, normally within a second. The token (role `admin` on the first server) is in the environment variable `TOOLSHED_FOLLOW_TOKEN`; the program does not write this variable to a file, the log or a page (the settings that are copied from the first server contain its tokens as before). A directory that has data from somewhere else is refused with exit code 1.
- The follower answers all GET requests and web pages like the first server. Everything that changes something is refused with 403 `read_only`; the web pages show no forms for it. It sends no webhooks and no reminders.
- `/healthz` of the follower has `following` (the address) and `behind` (number of changes it still has to take over, `null` while the first server cannot be reached). When the first server is away or restarted the follower goes on answering, and catches up by itself later, also after either of them ran `compact`, and after its own restart or hard kill.
- A member who is forgotten on the first server is forgotten on the follower too, in all its files.
- `toolshed promote`, on the directory of a follower that is not running, makes it an ordinary data directory: `serve` then goes on with the next number, and sends the reminders and webhooks that the first server had not sent as far as the follower knew. Settings and tokens come along with the copy; a change of the first server's settings reaches the follower at its next start.

## Task 10

title: Tokens that only see their own categories
goal: The repair workshop gets a token that sees and lends its own tools, and nothing else.
context: The workshop and the garden group manage their own shelves in our library. Today a token sees and does everything its role allows.
done when:
- A token in `config.json` may have `categories: ["Garden", ...]`, compared as in the filter of the API. For such a token only items of these categories exist, with their loans, reservations and log entries. Anything else is answered as if it was not there: missing in lists, totals, search, select fields, reports, CSV files and pages, and `not_found` when it is asked for by ID. Without `categories` a token works as today; an empty list is an error in the settings.
- Members are visible as the role allows. Their numbers of loans, loan lists, logs and pages only count what the token may see. The rules of the desk (loan limit, overdue, already borrowed) still look at all loans; the refusal does not tell which loan is the reason.
- A token with `admin` and `categories` can add and change only items inside its categories, and cannot move an item to another one (403 `forbidden`). What concerns the whole library is refused with 403 `forbidden`: forgetting, blocking and unblocking members, and the endpoints a follower uses.
- When the category of an item changes, it moves with its whole history to the tokens of the new category at once.
- A hook may have `categories` too, and then gets only events of these items; events about members only are not sent to it.

## Task 11

title: Kits: things that are lent together
goal: The party set (one tent, four benches, two tables) is lent and returned with one step, completely or not at all.
context: Sets are lent by hand today, item by item. Often the last table turns out to be missing when the tent is already in the car.
done when:
- `POST /api/v1/kits` (role `admin`) with `name` and `parts` (`[{"item_id":"I-0004","copies":4}, ...]`, 1 to 20 different items that exist) creates a kit: `id` (like `K-0001`), `name`, `parts`, `available` (how many complete kits could be lent to anybody now), `retired`. `GET /api/v1/kits`, `GET /api/v1/kits/{id}`, `DELETE /api/v1/kits/{id}` (retires it, 204). Command line: `toolshed kit add <name> --part I-0004=4 ...`, `kit list`, `kit show`, `kit retire`.
- `POST /api/v1/kits/{id}/loans` with `member_id` (role `desk`), `toolshed kit lend <kit> <member>` and a form on the web page `/kits/{id}`, which shows the name, the parts and `available`, lend all copies as one change: one loan per copy, all or none, also when the program is killed or two people ask at the same moment. It answers 201 with `{"kit_id":..., "loans":[...]}`; each loan has `kit_id`. The rules are those for lending each copy; a refusal names the item in the message. Copies held for this member are used first.
- The loans of a kit are ordinary loans: they can be returned one by one, and each counts. Only the limit counts a kit as one loan as long as something of it is out.
- A kit costs 20 percent less: the fee of each of its loans is worked out as usual and then reduced, rounded to the nearest cent. This applies only if all loans of the kit came back on the same day of the library; until then the loans show the fee without it, and when the last one comes back in time all of them change. docs/fees.md describes it.
- Retired parts or too few copies: `available` is 0, lending is refused with the code of that part. An item that is in a kit can be retired.

## Task 12

title: A search that can say what is meant
goal: One line in the search field finds exactly what the desk is looking for.
context: 900 items. "saw" finds the see-saw, and there is no way to ask for cheap power tools that were added this year.
done when:
- `q` for items understands, on the web, in the API and with `--search`: words as today; `"two words"` for words that stand directly behind each other in one field; `-word` for not; `OR` between two terms, which binds tighter than the spaces that mean "and"; parentheses; `name:`, `category:`, `tag:`, `notes:` in front of a word or a quoted text; `fee`, `deposit`, `copies`, `available` and `added` with `:`, `<`, `<=`, `>`, `>=` and an amount, a number or a day (`fee<=5`, `added>=2026-01-01`; days in the library's time zone).
- Searches that work today and use none of the new signs find the same as before. That includes words with a colon in front of or behind which there is no known field, words with dashes inside, and the word `or` in small letters.
- A search that cannot be understood (a quotation mark or parenthesis that is not closed, an `OR` without a term on both sides, a comparison without a valid value) is refused in the API with 400 `bad_query` and `field` `q`, on the command line with exit code 2, and on the web page with a sentence (element with class `error`) and without results. The message names the position of the mistake, counted in characters from 1.
- However deeply something is nested or however long it is, the program neither crashes nor hangs.
- README.md describes the search with examples.
