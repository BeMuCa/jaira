# Conventions

**Errors.** Answers of the desk are `desk.Error` values with a kind and a code.
Codes are part of the API: add new ones, never change or reuse old ones, and list
them in `api.md`. Validation errors are `model.FieldError` values that name the
JSON field. Everything else is wrapped with `fmt.Errorf("...: %w", err)`. Messages
are lower case, without a full stop, and tell the reader what to do if it is not
obvious.

**Time.** Never call `time.Now` outside `internal/clock`. Times are stored in UTC
with whole seconds.

**Days.** A due day is a `model.Date`, not a time. Convert with `model.DateOf` and
the zone of the library. Do calculations with days on `model.Date`.

**Money.** Amounts are `int64` cents, in JSON with the suffix `_cents`. No floating
point. `model.FormatMoney` and `model.ParseMoney` are the only way to and from
text; CSV files contain amounts like `12.50`.

**State.** Every change is an event, see `journal.md` for the rules. Nothing but
`apply` changes the state. A new kind of change gets an event type of its own in
`internal/journal/catalogue.go`; webhooks, `hooks events` and the table in `api.md`
follow from there.

**Names in the journal.** A change is made with the desk of whoever makes it,
`desk.As(name)`, so that the event says who it was.

**Personal data.** What identifies a member is only shown to the roles `desk` and
`admin`. Records that contain it have a method `Public` that returns them the way
the role `read` may see them, see `internal/httpapi/personal.go`.

**Output.** Commands that list or show something have `--json` and print the same
fields and values as the API, from the same types.

**Dependencies.** Standard library only. The program must build without network.

**Pages.** Pages work without JavaScript. Forms that change something are POST and
carry the `csrf` field. IDs and classes in the tables are documented in `api.md`
because people use them in scripts; do not rename them.

**Texts.** No page contains a text of its own. Texts are in the catalogues in
`internal/i18n`, one file per language, and every key is in all of them; templates
use `t`, `date`, `time` and `money`. An error code of the desk has its text there
as `error.<code>`. Command line, API and log are in English.

**Tests.** `go test ./...` runs in a few seconds and must pass with `-race`. Tests
set the time with `clock.Manual`, never sleep for a due time and never use a fixed
port.

**Documentation.** Every change a user can notice gets a line in `CHANGELOG.md`
under Unreleased. New or changed commands, flags and settings are described in
`README.md`, endpoints, pages, error codes and event types in `api.md`, files and
formats in `journal.md`.

**Style.** `gofmt` and `go vet` are clean (`make lint`). Comments say why, not
what.
