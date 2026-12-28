There are six tasks. All of them have to be done, in this repository, so that they work together. The rules in docs/ apply to everything new.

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
