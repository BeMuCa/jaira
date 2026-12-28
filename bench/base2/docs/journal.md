# The data directory

| File | Content |
|---|---|
| `config.json` | settings, written by people |
| `journal.jsonl` | every change since the last snapshot, one JSON event per line |
| `snapshot.json` | the state at the last `compact` |
| `outbox.json` | webhook deliveries that are still to be made |
| `LOCK` | held by the process that uses the directory, contains its process ID |

A `LOCK` file that is left over does no harm, the lock itself ends with the
process.

## Events

    {"seq":17,"at":"2026-03-02T09:00:00Z","by":"front desk","type":"loan.lent","data":{...}}

`seq` counts without gaps and goes on after a `compact`. `at` is in UTC. `by` says
who made the change: the name of the token for the API and the web pages, `cli` for
the command line, `system` for the jobs. A change is confirmed to the user after its
line has been synced to the disk.

`data` is the whole record for `item.added`, `item.edited`, `member.added` and
`loan.lent`, and only the ID and what is new for the others. All types and their
fields are in [api.md](api.md#events).

## Loading

The state is the snapshot plus the events of the journal. If the last line of the
journal is not complete, the program was stopped while writing it; the line is cut
off with a warning. A broken line anywhere else, or a gap in `seq`, is an error
that names the line, because then somebody has to look at the file.

`toolshed compact` writes the state to `snapshot.json` and empties the journal. It
replaces the old snapshot in one step. The log of the items and members is part of
the state and stays complete.

`toolshed verify` compares all of this: the records with each other, the numbers
that are kept along with them, the log with the records, and the deliveries in
`outbox.json` with the journal. Every kind of record has its checks there, against
each kind it refers to or is counted in.

## Forgetting a member

`toolshed member forget` removes the name, email address and phone number of a
member from the data directory. This is the only case in which lines of the journal
are written again. The steps are:

1. The event `member.forgotten` is appended and synced. From here on the member is
   forgotten.
2. `snapshot.json` is replaced by one without the personal data.
3. `journal.jsonl` is replaced by one in which `data` of the events of this member
   has the name `former member` and empty contact data. `seq`, `at`, `by` and all
   other lines stay as they are.
4. The deliveries in `outbox.json` are changed in the same way.

Each file is replaced in one step. If the program is stopped in between, the next
command that opens the directory finds the event and finishes the remaining steps;
it also deletes temporary files that were left behind.

The record itself stays with its ID, so that the loans still belong to somebody.
Copies of the directory, notes of items and the names in `config.json` are not
touched; delete old backups yourself.

A file or an event that holds personal data needs its place in these steps. For
events it is the table in `internal/journal/personal.go`.

## Earlier formats

| | Since | Difference |
|---|---|---|
| Journal 1 | 0.3 | events without `by`; items may lack `retired`, loans may lack `renewals` |
| Journal 2 | 0.10 | every new event has `by` |
| Snapshot 1 | 0.5 | without the log |
| Snapshot 2 | 0.10 | `log` with the changes up to the snapshot |

The number of the snapshot format is in its field `version`. A journal has no
number, and one file may contain lines of both formats: old lines are not changed,
new ones are appended behind them. A snapshot is written in the new format by the
next `compact`.

[examples/old](../examples/old) has a data directory of version 0.6 with a journal
of format 1, and one of version 0.9 with a snapshot of format 1, a journal and an
outbox. The tests load them and go on working with them. A change of the format
adds a directory of the version before it.

## Rules for changing the format

- Old journals must always load. There are libraries that never compact.
- Never change what an event type means and never rename it or its fields. Add a
  new type instead, or a new field that may be missing.
- Every new event type needs support in the snapshot: what it adds to the state
  must be there after `compact`, and in the log of the item and the member it
  concerns.
- An older version refuses types it does not know. Mention new types in the
  changelog.
