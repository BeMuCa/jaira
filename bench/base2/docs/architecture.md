# Architecture

One binary, one process, one data directory. The state lives in memory and is
rebuilt from the files at the start.

    cmd/toolshed      command line and serve
      internal/desk      rules: lend, return, renew, edits
        internal/store     state in memory, queries, snapshot
          internal/journal   journal.jsonl, lock
        internal/bus       passes accepted events on
          internal/web       web pages
          internal/hooks     webhooks
      internal/httpapi   JSON API
      internal/jobs      work at certain times
      internal/report    reports and their formats
      internal/importer  CSV import

Shared by all: `internal/model` (items, members, loans, days, amounts, IDs),
`internal/fees`, `internal/clock`, `internal/config`, `internal/textutil`,
`internal/fsutil`, `internal/i18n` (texts of the pages and of the refusals),
`internal/reqlog` (request IDs, access log). `internal/testlib`
sets up a library for tests.

## The way of a change

1. The command line, the API or a page calls a method of `desk.Desk`. `Desk.As` gives
   it the name that will stand in the event.
2. The desk checks the rules against the store. A refusal is a `desk.Error` with a
   stable code.
3. `store.Append` writes the event to the journal, syncs it and applies it to the
   state. `apply` in `internal/store/apply.go` is the only code that changes the
   state; it also adds the change to the log.
4. The desk publishes the event on the bus.

Changes are made one at a time. Reading does not wait for the desk: queries go to
the store directly.

## The way of a request

`reqlog.Wrap` gives the request an ID and logs it. `/api/` and `/healthz` go to
`httpapi`, everything else to `web`. The API checks the token and the role in
`route.go`, then the names of the query parameters, which every route lists. Pages
check the session in `session.go` and are rendered in the language of the browser,
`render.go`.

## Time

Everything asks `internal/clock`. With `--clock-file` the time may jump, so a loop
that waits for something wakes up every 100 ms and asks the clock whether it is
due, instead of sleeping until then. There are two such loops: the jobs and the
webhook retries.
