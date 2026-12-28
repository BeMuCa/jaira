# Web board design

Status: foundation ticket HQD6AT. Every other web-board ticket points here.
Language: English (D4). The whole page, the tickets and this spec.

## Purpose

`jaira web` becomes a board in the browser with everything the terminal board
shows and does, plus drag and drop. It replaces today's epic-only portal (D1);
the TUI stays. One server serves every repository of the project list, so a
person with five repos opens one address and switches between them.

What the page shows comes from the same code and files the CLI and the TUI
read. There is no second data model, no second JSON shape and no database. The
page holds no state a `git pull` could not rebuild.

## Decisions

The person decided these on 2026-12-19. They are not open.

| # | Decision |
|---|----------|
| D1 | The new board replaces `jaira web`. The TUI stays. |
| D2 | Svelte 5 + Vite + TypeScript stay (`core/web/ui`). `dist` is committed and CI checks it does not differ from a fresh build. |
| D3 | Dark and light theme. The default follows the OS; System, Light or Dark in settings overrides it. |
| D4 | Spec, tickets and the page are English. |
| D5 | One server for all repos `core/project.Load` returns, on the fixed default port 4747 (4242 is Kanzo's). `--port` overrides, `--port 0` picks a free one. A second `jaira web` on a live jaira server POSTs its own root to `/api/repos` (the project list skips a temp-dir board and maps a worktree to its main checkout, so the rescan alone never learns it) and opens the browser; a hub from before the endpoint answers 404/405, and the second one says to restart it. Added roots live in memory until the hub stops or their directory is gone. A remote added or removed while the hub runs is noticed by the 2 s rescan through one stat of the clone's git config, and the repo's handle (store, syncer, fetch loop, watcher) is reopened. |
| D6 | An empty lane draws as a thin strip (like TUI `z`) and still accepts drops. The board scrolls horizontally. |
| D7 | No manual ordering inside a lane. Cards sort by `updated_at`, newest first, ties by id, as the TUI does. No new frontmatter field. |
| D8 | TUI parity plus inline extras: notes, DoD / plan / after-done ticks with proof, tags, milestones, epic, markdown body, claim and release, restore, file away. |
| D9 | Epics are a separate view, a port of the old portal (`core/web/ui`). The board can filter by epic. |
| D10 | Multi-select drag (Ctrl/Cmd-click). Every ticket is gated on its own; the result lists moved and refused tickets with the reason for each. |
| D11 | Installable PWA: manifest, icon, minimal service worker. |
| D12 | Background service: `jaira web --install-service` / `--uninstall-service` (systemd user unit, launchd agent, `schtasks`). `jaira self upgrade` restarts it. |
| D13 | Browser notifications while the tab or PWA is open. Off by default. They fire when a ticket enters a lane that needs a person, or gets a question. |

Two further decisions of this ticket (HQD6AT):

- **Repo key** (`{repo}` in every path): a slug of the directory name plus the
  first six hex digits of the SHA-256 of the `core/project.Canonical` path,
  e.g. `jaira-3f9a1c`. Readable, stable across restarts, and unique when two
  checkouts share a name. `web.RepoKey` computes it.
- **Epic endpoints** (`epics`, `unassigned`, `lanes`, `sync` and the epic
  writes) are mounted under `/api/repos/{repo}/` only. The root `/api/epics`
  family of the old portal was removed with the Epics view (F1KZNF); nothing
  outside the old page called it. `GET /api/repos/{repo}/tickets/{id}` answers
  the full ticket (the `jaira show --json` shape) plus `epics`, the names of the
  epics that count it; board cards carry `epics` as well.

## Rules that hold for every endpoint

- Loopback only: the server binds `127.0.0.1`, and every request must name a
  loopback `Host` (DNS rebinding). A write with an `Origin` must have a loopback
  origin.
- A write (any method but GET and HEAD) must carry `Content-Type:
  application/json`, else 415. A cross-site form cannot send that without a
  preflight.
- A web write is a person's write: `ByPerson` is true and the actor is the
  identity of that repo (`core/identity.Current(root)`), re-read on every write.
  The rule that an agent cannot move work out of a human lane is unchanged.
- ONE write path. Validation that sits in `internal/cli` moves into `core` so
  CLI, TUI and web share it. The web adds no rule of its own. (The moves belong
  to the write-API tickets; this ticket adds no write endpoint.)
- Nothing process-global on the web path. One process serves several repos, so
  each has its own `ticket.Store`, ref syncer, identity and people list. The CLI
  keeps `g.dir`, `refs`, `peopleCache` and `openedStore` for its own commands.
- Errors are `{"error": "<text>"}` with 400 invalid, 404 unknown, 409 does not
  apply or exists, 415 wrong content type, 503 repo cannot be opened, 500 else.
- After a write, the repo's pending ref writes are pushed at once; a failed push
  stays queued and is reported as `push_error` in the answer. Every minute each
  repo with a usable remote runs `jaira fetch`. A repo without a remote has
  neither.

## API

Status: **built** is in HQD6AT, **planned** belongs to a later ticket. All
paths are under one origin, `http://127.0.0.1:4747`.

### Server and repos

| Method, path | Status | Answer |
|---|---|---|
| `GET /api/hello` | built | `{"app":"jaira-web","version","pid"}`. How a second `jaira web` tells a jaira server from anything else on the port. |
| `POST /api/repos` | built | `{"root": abs path}` serves one more repository until the hub stops. Behind the usual write guard plus a loopback peer check; body at most 64 KiB (413). Relative path or malformed body 400, a root that is not a jaira board 422 (not kept, not listed). Answers the `RepoInfo`; a listed root adds nothing. |
| `GET /api/repos` | built | `[{key, name, root, open, start?, hidden?, error?}]` in project-list order. `open` is the open-ticket count; `start` is true on the repo `jaira web` was started in. A repo that cannot be opened is listed with `error`; the others serve. Before it answers, it scans again the open repositories listed with an error and waits 1 s at most. A start repo the project list does not hold (a linked worktree) is appended last with `start` and `hidden`, so the UI knows it; the UI never lists or selects it. |
| `GET /api/events` | built | Server-sent events, below. |
| `GET /api/search?q=` | built (YWGZM3) | The board filter (`core/filter`) over every ticket of every listed repository: all boards, refs, logbook, archive, and rejected tickets that lie on no board. `place` is `board`, `ref`, `logbook`, `archive` or `rejected`. `{results[{repo, repo_name, board, id, handle, title, lane, place, updated_at}], more, errors[{repo, error}]}`, newest first, at most 50 per repository (`more` says one had more). A repository that cannot be opened, or takes over 5 s, is named in `errors` and the others still answer. An empty `q` finds nothing. |

The list is the project list plus the repo `jaira web` was started in
(remembered with `project.Remember`), reconciled every 2 s: a repo added to or
removed from the list appears or disappears within one rescan, and a repo that
failed to open is retried on each.

### Board and ticket

| Method, path | Status | Answer |
|---|---|---|
| `GET /api/repos/{repo}/board?board=&q=` | built | `{board, boards, lanes[{id,name,kind,agentic?,default?}], marks[{field,text}], tickets{<lane>: [...]}, tags{name: ansi256}, milestones[{id,name,colour,status,members}], sessions, unsent[ids], warnings}`. `kind` is `work`, `human`, `terminal` or `parking`. Tickets per lane are the `jaira list --json` objects, sorted `updated_at` newest first. `q` is the terminal board's filter, evaluated by `core/filter`: the answer stays whole, a ticket or logbook card that does not match carries `card.hidden`, and `marks` lists the words a card may highlight (`field` empty for anywhere, else title, goal, id, assignee). Unknown board: 404. |
| `GET /api/repos/{repo}/tickets/{id}` | built | The ticket as `jaira show --json` prints it, found wherever it lies (board, ref, logbook, archive), every key unchanged plus `version` and `assignee_names` (every name of the assignee, YWGZM3), plus one key, `panel`: `{notes[{at,author,text}], rest, waiting (answer\|sign-off\|""), owed{field: lane}, sources{field: [lane]}, lane_fields[{field,value}], missing[], commits{shas, source, stat}, links{<kind>: [...]}, accept_to (terminal lane of the ticket's own board, only in a human-exit lane), accept_confirms (that lane demands the definition of done), follow_up{title, context, assignee} (null outside a human-exit lane), claim{by, live, mine}, terminal, unknown_lane, lanes[{id,name,kind,agentic?,requires_question?,requires_human_exit?}] (the ticket's own board, in board order)}` - the pieces the TUI detail and sign-off screens derive, computed by the same core helpers (`gitrepo.Stat`, `gate.LaneFields`, `validate.Missing`, `gate.OwedBy`, `ticket.DropLeadingTitle`/`StripChecklistSections`/`StripNotes`). `stat` is empty when git cannot produce it. Unknown id: 404. |
| `GET /api/repos/{repo}/logbook` | built (JSB4P0) | `{tickets[{id, handle, title, place, day, by, kind, why}]}`: every ticket off the board, newest `day` (`YYYY-MM-DD`) first, one without a day last, `[]` when none. `place` is `logbook` or `archive` (where the file lies), `ref` (rejected on its ref, no file here) or `board` (rejected, its file still in `.jaira/tickets/`); the last two have no restore. `day` and `by`: a logged ticket takes the folder's date and `updated_by`, a rejected one `rejected-at` and `rejected-by` (with `kind` and `why`), an archived one `updated_at` and `updated_by`. A ticket the board shows, a filed milestone and a file that does not parse are not listed. |

### Writes (`GET tags` planned; `move` built in 94ZZ46, the rest in V5CF3Y)

All under `/api/repos/{repo}/`. Each maps to the CLI command named and calls the
same core function (`core/edit`). Every write answers with the ticket as `jaira show --json` prints it, plus `push_error` when the remote could not be reached. Every ticket and milestone write that is saved but cannot be queued for the remote answers 200 all the same: `not_queued` says what could not be queued, why and what to do, `queued` lists the ticket or milestone IDs that were queued and `unqueued` maps each ID that was not to its text; `push_error` holds `not_queued` too, joined to the push's own failure by `; `, and nothing sends it later. A write that changes nothing may name no ID. The page keeps such a warning until it is dismissed or that ID is queued. A create whose later step failed answers 200 and says so in `not_queued` too. That ticket is read before the push, and for create, `PATCH` and the item `PATCH` it is the one the write itself returned (7VBM68): its fields and `version` are the state the write left, not what another writer did meanwhile. A malformed body or a refusal of usage is 400, a ticket or milestone that is not there 404, a rule of the board or a stale file 409. Every ticket write also reaches a ticket with no current file here, one only on its ref or with a file older than it: it is written on the ref (6WAKAA for `move` and `notes`, 58SY0H for the rest). Bodies are JSON, at most 1 MiB, unknown keys refused.

| Method, path | CLI equivalent |
|---|---|
| `POST tickets/{id}/move` `{to, from?, force?, question?, reason?, note?, what?, why?, resolves?, answers?, shown?, version?, confirm?}` | `jaira move` as a person makes it; **built** (94ZZ46). Same gates and `move.Move` as the terminal board: a person's move (claims an unassigned ticket, a send-back is the person's), and a forward move out of a human-exit lane into the terminal lane is the board's accept. `question`, `reason` and the outcome are staged before the gate and kept by a refused move, as the CLI does. A refusal is 409 `{error, refused[{code, field, message}], force_allowed, needs[]}`, with `not_queued`, `queued` and `unqueued` beside it when text the move had saved was recorded; `needs` names the fields (`question`, `reason`, `note`, `what`, `why`, `resolves`) that would satisfy it. A send-back out of a person's lane without `note` is refused with `needs: [note]` and `force_allowed: false`; an unknown lane is 400 and cannot be forced; a move to the lane the ticket is in writes nothing. The move hook and plugins fire as for the CLI. `from` is the lane the client showed the ticket in: it is checked inside the write, under the ticket's lock, and a ticket that is elsewhere is 409 `{error}` naming its lane, with nothing written, no question, reason or note either. `force` does not override it, since it overrides gates and not another session's move; without `from` nothing is checked. `answers` as on `notes`, emptied in the move's own write. A move out of a lane that requires a question empties `question` whoever makes it, unless the target requires one too or the move brings a new one, and keeps the text as `Question was: <question on one line>` at the end of the move's note. `shown` is the question the page showed when the person acted, `""` for none: that move empties no other question, and one it did not show stays with no note. The page sends it with every move but an answer, whose `answers` names the question; `POST tickets/move` takes it per ticket, `shown: {<id>: <question>}`, beside `from`. A client that leaves it out, like `jaira move`, empties the question read when the move starts. The terminal board does the same as the page: the question on screen at `m`, at the open ticket or at the sign-off accept. The answer of a landed move carries `overrode[]` (what force switched off), `dod_unticked` (the size of a definition of done with no item ticked) and `trim_error` (the lane's trim or logbook filing failed after the write), each only when set. Any local request that reaches the page is a person: a bare JSON POST to loopback accepts signoff into done (decided, pinned by `TestWebAcceptIsAnyLocalRequests`). `version` as on `PATCH`, checked inside the write. A ticket with no current file here is refused 409 without `version` (in a bulk move the map below). A ticket that is only on its ref, or whose file here is older than its ref, is judged as the page shows it and written on its ref (`edit.Write`, `refsync.Rewrite`; 6WAKAA): one fetch, one check, one push under the lease of what was read; no file comes here and an old one is left byte for byte; same gates, commits and bug hunt read in the ticket's own worktree when there is one; a move that takes a card up claims it when it is nobody's, as with a file, while a decision (a move out of a lane a question or a person holds, `answers`, Accept) keeps the assignee (7BHXAN); a refused move writes nothing, not even the staged fields; a doorway or capped lane passes over such a ticket. A file with a write still queued that the ref has moved past is refused a move or an answer (409). **Branches** (2YEXWV): before a move into a lane that requires commits or a person's exit, the board fetches the remote-tracking branches of its remote and of the one the served branch tracks (`gitref.FetchBranches`; no other ref, no file, no prune), waiting 15 s at most; a fetch still running is joined by the next press and after 10 minutes is ended with every process it started (SIGTERM first, so that git removes its lock files). Commits and the bug hunt are then read in the served checkout, each worktree of the ticket and the remote-tracking branches (left out: snapshot commits, told by their whole message on a branch of any name, commits scoped only to other tickets, and a copy of a patch already listed; patches are compared with whitespace, `git patch-id --verbatim`, and a git before 2.39 treats every commit as its own), for a current file as well. A fetch that fails is told as `fetch_error`, and in the text of a commits or hunt refusal; with no answer a ticket with no current file here is refused at once. `confirm: [{n, text}]` ticks those definition-of-done items with the proof `confirmed by <actor> in the web board on <date>` in the move's own write: only on the accept, only with `version`; a number whose text differs or that is settled is 409, and a refused move ticks nothing. A bulk move takes none (400). A refusal's message names what to do on the page (`pageWords`) |
| `POST tickets/move` `{ids[], to, from?{id: lane}, shown?{id: question}, version?{id: version}, ...as above}` | bulk move (D10); **built** (94ZZ46). 200 `{results[{id, moved, unchanged?, refusal?, overrode?, dod_unticked?, trim_error?, error?, status?, elsewhere?, ticket?}]}` in request order, duplicates moved once (two spellings of one ticket are one result), each ticket on its own gates and its own board's lanes; `from` is per ticket, keyed by any spelling of its id (handle, full id, prefix, either letter case), and a ticket that left its lane is refused alone (`error`, `status: 409`, `elsewhere: true`, no `refusal`, so nothing offers a retry; no other 409 sets `elsewhere`, and the page keeps the typed text for those); a ticket whose `from` entries, under different spellings, name different lanes is refused alone too (`status: 400`); `version` is per ticket and spelled like `from` (7BHXAN): a ticket with no current file that changed since, or that names none, is refused alone (409), two versions for one ticket are 400 for that ticket; after a ref could not be reached the remaining tickets on a ref get that answer without another fetch; empty `ids` or a key of `from`, `shown` or `version` that names no ticket of `ids` is 400 for the whole request; one push after the batch. The answer and each of its results carry `not_queued`, `queued` and `unqueued` as above, the answer `push_error` too |
| `POST tickets` `{title, goal, context, dod[], assignee, tags[], board?, lane?, follows?}` | `jaira create`; **built** (V5CF3Y), answers the ticket; `follows` since 7VBM68, one naming nothing is 409. With a blank `follows`, `title`, `goal`, `context`, a non-blank `dod` line and `assignee` are required (400 `a new ticket needs ...`, blank `dod` lines dropped), checked on the request so no template fills them; a follow-up needs none of it (RNHVRK) |
| `PATCH tickets/{id}` `{title?, goal?, context?, assignee?, tier?, question?, mode?, waiting_on?, body?, version?}` | `jaira set`; **built** (V5CF3Y). `waiting_on` is the `blocked-reason` field. `version` is the opaque token every ticket answer (`GET tickets/{id}`, each write) carries as `version`, derived from the file's bytes, so it changes with every write, within one second too; given and no longer current: 409, checked under the write's lock (`updated_at` has a resolution of one second and is not a guard). `status`, `id`, `approved` and any other key: 400. On a ticket with no current file here the change is made on the ref, after a fetch, inside the write (`edit.Write`; 58SY0H): under the lease of what was read, sent at once; no file comes here and an old one is left byte for byte; an unknown lane, another version than `version` and a rejected ticket are refused there, and nothing is written |
| `POST /p/{key}/api/changes` `{payload, signature, session}`, payload `{id, kind, body, at}` | from a registered phone through `--allow-host`; two kinds and no other. `assign`, body `{ticket, assignee, was}`: `jaira set <id> assignee=` (RN34DW); `was` is the name the page showed, somebody else by now is 409. `create`, body the fields of the create route without `lane` and `follows`, plus `epic` (B39BDQ): the same checks and the same write, then the epic, whose failure is `epic_error` beside the ticket. `id` is carried out once, a repeat within 30 days answers 409 with `made` (the same content) or `before`. Answers `{queued?, unqueued?, not_queued?, push_error?}`, `create` also `{id, handle, epic_error?}` |
| `POST tickets/{id}/notes` `{text, from?, answers?, version?}` | `jaira note`; **built** (V5CF3Y). Also on a ticket on its ref or with an old file, written as `move` writes it (6WAKAA). `version` as on `move`; with `answers` it is required on a ticket with no current file here. `from` as on a move. `answers` is the question the note answers: the same write empties it, unless it reads differently by then. The answer also carries `noted: {from, to}`, the version the note was applied to (read inside the write; on a ref it may be one the client never read) and the one it left |
| `PATCH tickets/{id}/dod/{n}` `{section?: dod|plan|after-done, state?, text?, proof?, version?}`, `POST tickets/{id}/dod` `{section?, items[]}` | `jaira dod`, `jaira dod --add`; **built** (V5CF3Y). Out of range: 409. `version` as for `PATCH tickets/{id}` (7VBM68): a number read before another write cannot reach another item. The POST answers `noted` as on `notes` |
| `POST tickets/{id}/tags` `{add[], remove[]}`, `GET tags` | `jaira tag`, `jaira tags`; the POST is **built** (V5CF3Y), a new name gets a colour in `.jaira/tags`, written only after the ticket or its ref took the tag; remove has no CLI command. The POST answers `noted` as on `notes` |
| `POST tickets/{id}/milestones` `{add[], remove[]}` | `jaira milestone add`, `rm`; **built** (V5CF3Y), a ticket may sit in several milestones so naming one drops no other. The rest of `milestones...` is planned |
| `POST tickets/{id}/claim`, `.../release` | `jaira claim`, `jaira claim --release` (not `jaira release`, which gives the ticket back to its ref); **built** (V5CF3Y), session `web:<actor>`. Judged inside the write (`edit.ClaimChange`, `edit.ReleaseChange`), so a ticket with no current file is claimed on its ref after a fetch (7BHXAN); the answer carries `noted` as on `notes` |
| `POST tickets/{id}/reject` `{why, kind?, duplicate_of?, from?, version?}` | `jaira reject` (a person's call; the web is a person); **built** (V5CF3Y), a ref-only ticket, or one whose file here is older than its ref, is rejected on its ref (the old file stays), only with the `version` it was read at, checked after the fetch on the ticket that is written (6WAKAA) |
| `POST tickets/{id}/archive` `{version?, from?}` | `jaira archive`; **built** (V5CF3Y). `version` is checked where given. A ticket with no current file here (58SY0H) needs it: refused 409 without; the commits go onto the ref, the bytes the ref took become a new file in `.jaira/archive` (never over one), an old file is kept in the state directory's `replaced/` and leaves `tickets/`. The ref stays, so other boards show the card until that file is merged into a landing branch. A refused or failed push writes nothing; a failed copy leaves the ticket on the board |
| `POST tickets/{id}/restore` | `jaira restore`; **built** (V5CF3Y), tickets only. A filed copy that says what the ref says or said, and was never a file of this checkout, is removed instead of moved to `tickets/`; only when the fetch succeeds and git does not track the copy, in every doubt it is moved (58SY0H) |
| `POST tickets/{id}/logbook` `{version?, from?}` | `jaira logbook`; **built** (V5CF3Y). As `archive`, into the logbook folder, only from the last lane and with no open after-done step |
| `POST logbook` `{board, ids[]}` | `jaira logbook --all`, narrowed to the listed tickets of one board; **built** (JSB4P0). Files those of `ids` (full ids) that stand in the last lane of `board` and have a file here, nothing else: 200 `{lane, filed[{id, handle, title}], kept[text]}`, with `queued`, `unqueued`, `not_queued` and `push_error` as above and one push after the batch. `kept` speaks of the asked tickets only and says why one stayed: an open after-done step, a file that could not be filed or read, or `<handle> is no longer in <lane>` for one that is not there any more. Empty `ids` is 400, an unknown board 404, a board without a terminal lane 409 |
| `DELETE tickets/{id}` `{confirm: <handle>, from?, version?}` | `jaira delete`, handle typed back, `from` as on a move; **built** (V5CF3Y). A ticket with no current file here needs `version` (58SY0H): the ref is deleted at once, only while it is still the one read, and an old file goes too; the last text of both is kept in `replaced/` first. Referenced by another ticket, checked after the fetch: 409 |
| epics: `GET epics`, `POST epics`, `PATCH epics/{name}`, `POST epics/{name}/tickets`, `DELETE epics/{name}/tickets/{id}`, `POST epics/{name}/close`, `.../reopen`, `GET unassigned` | built, the old portal (D9) |
| `GET lanes` | built (legacy shape: id, name, kind) |
| `GET/PATCH settings` | the TUI settings screen (`S`): `logbook_days` (0..9999), `dispatch` (lanes\|worker), `chat_model` (the board's `.jaira/chat-model`), `language`, `default_board` `{lanes, options, version}` (a missing or stale `version` is 409 and nothing is written); unknown keys and out-of-range values 400, written through `settings.Update`; the theme is client-side; **built** (095710) |
| `GET lane-editor`, `POST lane-editor/lanes` `{id}`, `DELETE lane-editor/lanes/{id}`, `POST .../lanes/{id}/move` `{delta}`, `.../publish`, `.../refresh`, `POST lane-editor/adopt` `{folder, id, overwrite}` | the TUI lane screen: the default board's lanes, by id, never by path (404 for an unknown id or folder); the same refusals as `jaira lanes` (a lane holding tickets, a move past either end: 409); **built** (095710). Each lane row has `id`, `name`, `description`, `source`, `tier`, `drifted`, `kind` and `agentic` (815N4H) |
| `GET/PUT lane-editor/lanes/{id}/file`, `POST lane-editor/new` | a lane file as text with its version (sha256); a save that does not parse, is over 1 MiB, keeps no id, or names the placeholder id is 400/409 and writes nothing; a stale version 409; a project lane is written through to its catalogue twin as the TUI does; **built** (095710) |
| `GET release-notes` | what `jaira update` shows: the embedded notes since this board's last build |

### Live events

`GET /api/events` is a `text/event-stream`.

```
retry: 2000
: connected

event: change
data: {"repo":"jaira-3f9a1c","paths":["/.../tickets/0123-x.md"]}

event: repos
data: {"paths":null}

: keepalive
```

- `change`: a repo's tickets or sessions moved. `paths` are the files the
  watcher named; empty when the rescan found it (a move that happened on a ref
  and wrote no file). The event carries no data: the page reads again what it
  shows.
- `repos`: a repo came, went or failed to open.
- Source: one `core/watch` watcher per repo on its tickets and sessions
  directories (the same code the TUI uses, 200 ms debounce), plus a rescan every
  2 s that compares a fingerprint (id, board, lane, `updated_at`, ref marks, the
  outbox and the session files) to catch ref moves and a missed inotify event.
  A CLI write in another terminal reaches the stream within 1 s.
  A failed scan seen by the watcher is listed only if a second look 1.5 s later
  fails too; the rescan lists it at once.
- A client that disconnects ends its goroutine. A slow client never blocks the
  watcher or another client: events wait in a per-client set keyed by repo and
  kind, so a burst reaches it as one event. A comment is sent every 15 s.

## UI layout

Modelled on the structure of the Kanzo screenshots in `docs/img` of the Kanzo
repository (dark and light): a sidebar, a header with the board's title and
filter, a row of rounded lane columns. Only the structure and proportions are
taken from them; no Kanzo code or CSS is copied (see the licence rule, also for
what was read).

- **Sidebar**, top to bottom: logo; a search button (Ctrl K, ⌘K on Mac) that
  opens the search across repositories; the views (Board, Epics, Roadmap,
  Logbook); the repo list from `/api/repos`, each with its initial, the open
  count or a red dot for an error, and the boards nested under the shown one
  when it has more than one; at the foot "Install app" when the browser offers
  it, Release notes with the running version, Settings, Theme. Board carries the
  number of tickets of the shown board that wait for a person (the rule of `h`:
  a person's lane or an open question, in any lane but the terminal one),
  whatever the filter says; nothing at 0,
  while loading and for a broken repo. It collapses to a rail of icons and
  initials that keeps boards, dots and every button name. Below 760px it is a
  drawer; picking a repo, board, view or search closes it.
- **Search** (Ctrl K, ⌘K): tickets and commands. Empty, it shows the four
  tickets of the shown board written last ("Recently touched", taken from the
  board already loaded; the server's empty search stays empty) and the
  commands (create what the page shows, every view, "needs me", light/dark, the key list).
  Typed, the hits grouped by repository, then the matching commands. Arrows
  wrap, Enter runs the selected row. While the server's answer is out nothing
  is preselected, and a row chosen with the arrows stays chosen. A failed
  search and a failing repository are named beside the commands. A held,
  repeating Enter does nothing here or in any other dialog's button or field;
  arrows may repeat. Which recent rows are listed, and their order, is fixed
  when the search opens; what a row of the shown board says follows the board,
  and a ticket that left it drops out of "Recently touched". If it was the chosen
  or focused row, nothing is selected until the person presses an arrow or types,
  and the focus is in the search field. Opened before the board has loaded, the
  rows are those of the first list that has any, and they do not take the choice
  from the row that has it.
- **Header**: repo name, open-ticket count, badges (board warnings, tickets to
  file, a newer release), the agents button, the filter field (same syntax as
  the TUI `/`: `key:value`, comma for or, quotes), "Filters", "Needs me" with
  the number waiting for a person, the bell, the create button of the page
  (see Create; off while the repository is broken or the board not loaded). The agents button, the field, "Filters" and "Needs me" are on the
  Board view only. Search is in the sidebar and on `Ctrl`/`Cmd`-`K`. Below 760px
  the controls take a second row. The address carries the filter as `q=` and
  "Needs me" as `me=1`; a repository switch clears both, a board switch keeps
  them. From ten finished tickets on an "N to file" badge opens the File away
  question.
- **Popovers**: "Filters", agents and warnings open under their button.
  `Esc` or a press beside one closes it, presses nothing under it and gives the
  focus back.
  "Filters" holds People, Milestones and Tags; a tick applies at once, joins the
  group's last condition as one more alternative and keeps the others. The
  agents button counts the sessions at work; its list shows them live first,
  quiet ones (those without a readable time too) dimmed and not counted, and a
  row with a ticket opens it.
- **Chips**: a row under the header, one per condition of the filter (and one for
  "Needs me"), each removing only itself; "Clear all"; the number of cards shown.
- **Picked bar**: with cards picked, their count, "Move" (`m`) and "Clear".
- **Page states**: loading is a skeleton. "No ticket matches" (with "Clear the
  filter") and "No tickets on this board yet" (with "Create ticket") stand before
  the lanes. No repository, a list or board that cannot be read and a repository
  that cannot be opened say so, with "Try again". Beside data on screen, and on
  every view, a notice says that live updates are offline (with how many changes
  wait to be pushed) or that the board could not be read again. "Retry now"
  reconnects the event stream and reads again; it pushes nothing, jaira sends
  waiting changes by itself.
- **Board**: lanes left to right in the board's order, 288px each, in one
  scroller for both directions with sticky headers, the flow map above. A lane
  has its name, kind icon (agent and manual lanes differ) and count, and its
  cards. Empty lanes are thin vertical strips with the name written sideways
  (D6); `z` widens them ("Nothing here"). A drop lands anywhere in a lane's
  column. A lane colour follows `kind`: agent lanes by position, manual lanes
  grey, human amber, terminal
  green, parking red (the colours of the old portal's lane filter). The header
  of the first terminal lane (the thin strip too, as an icon) carries File away
  while the lane holds a ticket this clone has a file for. It asks once, with
  the count of the whole lane (and how many of them the filter hides); it is
  off while one of them has unsaved text. While the request runs it cannot be left (JSB4P0). A clean
  result closes it and a toast says how many were filed, with "Open logbook"
  and "Restore". Kept tickets, a failed push or a write not queued keep the
  dialog open with them.
  Below 760px a **Swipe / List** switch stands above the lanes ("Show lanes
  as", two buttons with `aria-pressed`). Swipe is the board above, one lane at a
  time. List puts the filled lanes below each other in one column; an empty lane
  is left out, `z` or not. A lane's header is a heading holding a button with
  `aria-expanded`, the name and the same count as in Swipe; the read-only mark
  and File away stand beside it, folded or open. Lanes start folded. The browser
  keeps the view (`jaira.board.view`, for every repository) and the unfolded
  lanes of each repository (`jaira.board.open:<repo>`); a broken value or a
  refused storage gives Swipe, all folded. A filter or "needs me" unfolds every
  lane with a match; what is folded then lasts until the filter changes, after
  it each lane is as it was left. At 760px and wider there is no switch and no
  list, whatever is kept.
- **Toast**: a short message at the bottom of the main area (at the top at
  phone width, clear of the panel's buttons). The newest is read out by screen
  readers. It stays while hovered or focused, waits while a dialog is open and
  goes after 5 s, 8 s with a button; a newer one replaces it. A message about
  something that did not work (a restore that failed or was not pushed) stays
  until closed, and newer ones show beside it. Filing and archiving offer
  "Restore", one ticket after the other. Nothing offers Undo: the server has none,
  moving back is a new checked move and a delete is final. A write started in the
  ticket panel that is refused or fails while its reason is off screen (panel
  closed, another ticket shown, a repository or page switched; for Delete, its
  dialog gone) is told in a toast that stays, with the ticket's handle and the
  reason. A reason on screen is not said again.
- **Logbook view**: every ticket off the board (`GET logbook`), grouped by day
  (Today, Yesterday, the date; "No date" last), each with how it ended and
  Restore. A rejected ticket without a filed copy (on its ref, or its file still among
  the tickets) says instead why it cannot be restored here. A restore offers Open, on the ticket's own board. An empty logbook says
  so (JSB4P0).
- **Detail drawer** (right, opened by click or `enter`). From the top: a bar
  (copy id, lane badge, previous and next ticket of the lane, wide, close),
  the title, the decision box, the tabs, and a fixed foot.
  - **Decision box.** A sign-off shows the review verdict, **Accept** and
    **Give back**. With open criteria, and a terminal lane that demands them,
    Accept (button or `a`) opens a dialog first (2YEXWV). A ticket with an open question, in any lane but a terminal one
    (a question left there is over), shows the question, an answer field, a lane
    choice and one button. On a parked ticket the parking lane it is in is
    offered and preselected, so an answer alone does not unpark it. Long text scrolls
    inside the box, so the buttons are in view without scrolling at 1440x900
    and 390x844. Below it: a blocked ticket's reason and the agent at work on
    it, by the card's rule (a work lane, a session that has not gone quiet; a
    lane the board has no file for counts as a work lane, and a ticket that is
    filed, only on its ref or rejected names no agent). Both decisions are offered only where the ticket takes a move, which includes a ticket on its ref and one with an old file (6WAKAA).
  - **Tabs** Overview, Review, Notes (with their number) and Links (with their
    number), chosen with the arrow keys, Home and End. The panel opens on
    Review for a ticket in sign-off, else on Overview, once per opened ticket;
    a live update never switches it. All tabs stay mounted, so drafts and
    warnings survive a change; a tab with unsaved or refused text says so.
    - Overview: goal, plan, done when, context, body, after done, waiting on,
      question, assignee, claim, milestones, epics, tags, tier, mode, creator,
      changed by, dates, full id.
    - Review: outcome, review, gaps, lane fields, last model (`executed_by`),
      commits.
    - Notes: oldest folded away, newest last, and the box for a new one.
    - Links: blocked by (pull requests and unknown entries too), follows and
      every link group.
  - **Checklists** are boxes: a press steps todo, doing, done, todo. A second
    button sets superseded (and takes it back). The proof stays a field.
  - **Foot.** **Move** (off, with the reason, where the ticket is not on the
    board on screen) and a **...** menu: Raise follow-up, Restore, File away,
    Archive, Reject, Delete, each only where the place takes it. The `m` hint
    on Move stands only on the board page, where the key works.
  - **Dialogs** for Accept (one box per open criterion, none ticked, a tick
    lost when its text changes; Accept sends the ticked ones, a refusal stays in
    the dialog), Give back (lane and note), Reject (reason) and Delete (type
    the handle). Text typed for Give back, Reject or an answer is kept when the
    dialog or the panel is closed, listed as unsaved text at the top, and can
    be discarded there. Archive, File away and Delete send the version shown at the press (Delete: when its dialog opened). Each write names the lane shown when the person acted:
    a ticket another session moved meanwhile is refused and not moved. While a
    dialog writes it cannot be cancelled.
  - **What a decision names** (6WAKAA): Accept, Give back, Reject, an answer,
    Archive, File away and Delete (58SY0H)
    send the `version` of the ticket as it stood when the person began them: the
    press for Accept (the opening of its dialog where one opens), the opening
    of the dialog, the first character of an answer. The page's own writes since then carry it along; another writer's
    do not, and the press answers 409. An own note carries it only from the
    version the server says it was applied to (`noted`, 6WAKAA), as a note on a
    ref fetches before it writes. The text stays, the panel reads the
    ticket again, and the next press names what it shows. Closing the dialog or
    clearing the answer begins anew. A lane changed under an open Give back or
    Reject dialog refuses every further press: close it and open it again. On a
    current file only a change that has reached this clone refuses the press.
    Board drag, the lane picker and the panel's Move send, for a card with no
    current file only, the version it showed (`version` on the card in the
    board answer, `on-ref-only` or `behind-ref`; the open panel's before it).
    A card with a current file names none: a refused move saves the typed text
    into the file, and its retry would refuse itself. After a 409 that is
    neither a gate refusal nor `elsewhere` the version is read again, so the
    next press lands on what the board shows then (7BHXAN). Refusals still on
    screen when that read finds another version offer no "Move anyway": "Move
    it" lists the rules anew, and only those can be overridden.
  - **Answer** is one write: `POST tickets/{id}/move {to, from, note,
    answers}`, the note ending `Question was: <question on one line>`. `in-progress` is
    preselected where the board has it (on a parked ticket its parking lane), else no lane and the button is off.
    Where the ticket stays in its lane the same goes to `POST notes`. The write
    empties `question`, unless it reads differently by then.
  - **Give back** is the same move with the note alone; earlier lanes that
    neither park nor wait for a question are offered, `in-progress` preselected.
  - A lane picked for Answer or Give back stays with the typed text, also over a
    closed dialog or another ticket, until the text is sent, discarded or
    emptied by hand, or another question replaces the one it was picked for.
- **Epics view**: two equal columns, one below 1180px: tickets in no epic on
  the left, one sheet per epic on the right with title, short name, Edit and
  Close or Reopen, description, external keys, text, a progress meter (done
  green, signoff orange) and one line per ticket (x takes it out; a follow-up
  has none). A long short name wraps, so it can be read whole. At any width a
  ticket's line takes a second one when its marks and lane do not fit; the lane
  pill is at most 12rem wide, and a longer lane name ends in an ellipsis. The filters sit in one `Filters` menu, what is set shows beside it
  with an x each, and the address keeps them (`?q=`, `lane=`, `not-lane=` and
  so on). An empty epic says "No tickets yet. Your teamlead proposes them."
  Each sheet's ticket list starts folded, a new epic's too. `Collapse all` /
  `Expand all` in the heading folds or unfolds every epic shown. What is
  unfolded is kept in the browser per repository. A filter opens every list,
  disables the button and changes nothing that is remembered.
- **Create**: the header button, `n`, the command list and the key list make
  what the page shows, from one table: Board a ticket, Epics an epic, Roadmap a
  milestone, every other page nothing. An `--allow-host` address offers only the
  board's ticket.
- **Create ticket**: a dialog with Title, Goal, Context, "Done when" (one per
  line) and Assignee (preset to the person), all required, what is missing named
  under them; the board's tags and the open epics are optional. The ticket goes
  to the backlog of the shown board, opens in the panel and is shown whatever
  the filter says until the filter changes. A lost answer says it may exist. A
  failed epic step reports the ticket as made and offers no second Create. What
  is typed is kept in the browser per repository until the ticket is created or
  the form is emptied. Through `--allow-host` a registered phone unlocks with
  Face ID and signs the form; the kept form carries the number it is signed
  under, so that it makes one ticket. Below 760 px the fields are 16 px and 44 px
  high and the dialog stands at the top, as high as the keyboard leaves it.
- **Create epic**: a dialog on the Epics page with Name and
  "What it should achieve", both required. The short name is derived from the
  name (core/tag rule; ä ö ü ß become ae oe ue ss) and shown under it; a name
  with letters outside Latin, or with nothing left, shows a Short name field.
  A taken name, a missing remote or a lost request keeps the text. A new epic
  stays visible under an active filter until the filter changes.
- **Roadmap view**: the TUI `L` milestones on the same grid
  (`milestone.Layout`), drawn left to right: depth runs to the right, branches
  and swimlanes downwards. A milestone is a 208px box with colour dot, name,
  done/total, two lines of goal and a progress meter; a long name is cut and is
  whole in the side sheet and the box's accessible name. Every leaf offers
  "Next", the selected milestone with a parent a sibling [+] under it, and "New
  swimlane" stands below the picture. Arrows only use the gaps between boxes, so
  a join never runs behind one. Arrow keys follow the picture: right to the
  successor, down to the sibling or the next swimlane. A side sheet shows the
  open milestone (goal, progress, Show on board, Edit, Next colour, Remove, its
  tickets). Unplaced milestones are boxes under the picture. At phone width the
  picture scrolls sideways in its frame and the sheet sits under it; opening a
  milestone scrolls the sheet into view. "Create milestone" in the header
  opens the form with a Place choice: a swimlane of its own, or after a placed
  milestone.
- **Settings**: three sheets of rows and the lanes. *This browser* (remembered
  by it): theme, cards (Detailed or Compact), and switches for the ring (`c`),
  wide empty lanes (`z`) and Notify me, which is the header's bell: off,
  disabled and with the reason where the browser blocks or lacks notifications.
  A click turns it off only while it shows on; otherwise it turns it on, and
  asks the browser first where the browser has not been answered yet.
  *Board and agents*: agents per ticket, chat model, notes language and logbook
  days (days have a Save button). A choice of up to four values is a segmented
  control, a longer one (also a hand-written value) a dropdown; a row saves when
  it changes, and a refused pick goes back to the saved value with the server's
  words under the row. *Default board*: the lanes and options a new board gets.
  *Lanes*: the default board's lanes in order, each with Edit, Publish, Refresh
  when drifted, up, down and an on/off switch; lanes that are off (built in or
  in the catalogue) follow under their own heading. Switching off removes the
  lane's file and asks once; switching on is one click; a lane that holds
  tickets is refused at its row. Under them: New lane, the lane file, the lanes
  teammates shared and the loader's warnings.
- A read of Settings or of its lane editor that failed is tried again on the
  next board change, which a reconnect brings too; typed text stays.
- **Release notes**: every version on one page, newest first, the unread ones
  marked New; what is not released yet reads "Next release, On this branch".
  A line to act on is marked, backticks are code. The left arrow key brings the
  older version's heading to the top, the right arrow the newer, counted from
  the version being read: the last one whose heading has reached the top.
  The page opens at its top, and opening it marks the notes as read.
- Dark and light follow `prefers-color-scheme`; settings override (D3).

## Card spec

The web card follows the redesign, not the terminal card
(`internal/tui/view.go:renderCard`): changed-by, commits, epic, the model that
last ran a lane and the plan count are in the ticket panel only. State is always
a word or a shape, never colour alone.

**Row 1.** The handle; the first milestone that holds the ticket, with its dot,
and `+n` for the others; the assignee as an avatar with their first letter, in
another colour when it is not me, the whole name as tooltip and accessible name.

**Title**, two lines at most; bold when selected. **Goal**, one line, left out
when empty, and on compact cards (Settings, per browser).

**Row of facts**, wrapping:

- one badge, the first that applies: `Asks you` (a person's lane or an open
  question), `Sign off`
  instead where the lane requires a human exit and no question and the ticket
  has no open question,
  `Waiting` (parking lane), `After <handle>` / `After PR #n` / `Blocked` with
  several blockers (`card.blocked`), `Needs spec` (`ready == false`), `Unworked`
  (`card.unworked`). A finished card and one an agent works carry none
- `Old file` (`behind-ref`), `On ref` (`on-ref-only`), `Filed <date>` (logbook),
  `Unsent` (`board.unsent`)
- `Round n` from the second round on, not on a finished card
- one tick per definition-of-done item and `n/m`; superseded counts as settled
- the first two tags with their dots, `+n` for the others

**What the agent does**, at the foot of a card an agent works: the session's
focus and model, or `Being worked on` for a claim without a session.

**One state** for card and flow map, the first that applies: finished, waits for
a person (a person's lane or an open question), an agent at work, stopped
(parking or blocked). An agent is at work only in a work lane, with
a claim (`card.band` agent or review) or a session that names the ticket and has
checkpointed within `stale_after_ms`. A quiet session is never shown.

**Ring.** A ring runs round a card an agent works or that waits for a person, in
the lane's colour. `c` and Settings switch it off; under `prefers-reduced-motion` it stands
still.

**Selection**: the open card has a heavy ring, the current card (keyboard
cursor) a thin one, a picked card is tinted with a blue ring, a dragged card is
faded.

## Flow map

Above the lanes, one stage per lane with one mark per ticket: an agent (filled,
lane colour), waiting for a person (orange diamond), finished (green), stopped
(red square), else hollow. At most 5 marks (3 with more than 10 lanes), then
`+n`. A stage's name for a screen reader carries the count. A click scrolls the
board to the lane, a card dropped on a stage moves as if dropped on the lane,
and a bar under the stages shows the lanes in sight. A stage never gets narrower
than its marks: the map scrolls sideways. Under 760px it has no bar, and in the
phone's List it is not drawn. Logbook
cards have no mark.

## Drag and drop

- A card drags to any lane, including a thin empty strip, to a stage of the
  flow map, and to the Epics
  view's epic list. Dropping on its own lane does nothing.
- In the phone's List a folded lane takes a drop. An empty lane is not there:
  move to it with `m`, or Move in the panel.
- A drop is a move with the same gate as `jaira move`. Refused: the card jumps
  back and the reason is shown, naming the rule; a person can try again with
  "Move it", or override with "Move anyway" (TUI `f`), which asks first. The page has no gate rule of its own: it
  asks exactly for the fields the refusal names in `needs` (question, reason,
  the note of a send-back, the three outcome fields).
- One card or many go through `POST tickets/move`. When every ticket moved and
  there is nothing to say, no dialog opens: a toast says where they went.
  Accept, Answer (when the lane changes) and Give back in the panel do the same;
  an answer that stays in its lane and a Reject say nothing. Picking the lane the
  cards are in says so. A card of a move that may not go any more (gone,
  a move of it still out) is named: in the dialog beside the moved
  ones, or in a toast when none could go.
- Every move names the lane the person saw when they acted (drag start, `m`);
  "Move it" and "Move anyway" name the same one. A ticket that left it is refused and the
  board shows where it is; moving it from there is a new decision.
- What the picker and the refusal dialog say and mark follows the board as it is
  now: "it is here" moves with the cards, a refusal whose ticket left says where
  it is. A card is "already in" a lane only if it was there when the person
  looked and still is; any other card is sent with the lane seen, so the server
  names where it is.
- An answer that arrives after a repo or board switch is still shown, naming
  the ticket, with nothing to retry or force.
- A ticket in the logbook is not draggable. One that is `on-ref-only` or
  `behind-ref` is dragged like any other and written on its ref (7BHXAN).
- Multi-select (D10): Ctrl/Cmd-click toggles a card, Shift-click selects a range
  in the lane from the last picked card, Esc clears. A picking click opens
  nothing; a picked card is tinted, the current card (keyboard cursor) ringed.
  A card the filter hides is no longer picked. Dragging any selected card drags all of them. The
  bulk move is gated per ticket; the result is a list of moved and refused
  tickets with a reason each. The refused stay where they were.
- No manual ordering (D7): the dropped card appears where `updated_at` puts it
  (top of the lane).
- Keyboard equivalent for every drag: `m` opens the lane picker for the picked
  cards, else the open ticket, else the current card (the one last clicked or
  stepped to with `j` `k` `g` `G` or the arrows).

## Key map

Mirrors the TUI help (`internal/tui/view.go:renderHelp`) where the TUI has the
action; the web keeps the same letters. Not active while a text field has focus.
The card keys step over the cards on screen: in the phone's List a folded lane
is passed by, and `m` does not take its current card.

| Key | Action |
|---|---|
| `←` `→` | previous / next lane |
| `j` `k` `↓` `↑` | next / previous card |
| `g` `G` | first / last card in the lane |
| `enter` | open the ticket in the drawer |
| `esc` | one step per press: dialog or popover, drawer, picked cards, filter |
| `/` | focus the filter |
| `M` | "Filters" at Milestones |
| `u` | "Filters" at People |
| `t` | "Filters" at Tags |
| `x` | in "Filters": clear the group in focus |
| `h` | needs me: only tickets in a person's lane or with an open question, finished ones never |
| `Ctrl`/`Cmd`-`K` | search all repositories |
| `z` | thin / wide empty lanes |
| `c` | ring on / off |
| `n` | create what the page shows: ticket, epic or milestone (on the Roadmap, with a `[+]` selected, the milestone goes there); in the drawer: a follow-up |
| `e` | edit fields in the drawer |
| `m` | move the picked cards, else the open ticket, else the current card |
| `f` | force a refused move, after confirming; in the refusal dialog only |
| `x` | archive (restore brings it back) |
| `R` | in an open ticket: reject with a reason, in a dialog |
| `X` | in an open ticket: delete, after typing the handle back in a dialog |
| `a` | in an open ticket: accept (on a ticket awaiting sign-off) |
| `b` | on the board: next board; in an open ticket: its first blocker |
| `l` | linked tickets |
| `y` | copy the full id |
| `p` | repo / board switcher |
| `L` | milestone roadmap |
| `S` | settings |
| `E` | epics |
| `B` | board |
| `r` | reload now |
| `?` | this key map |

While a modal dialog is open no page key acts, Escape included: the dialog has
them, also while it writes. While an answer is being sent the focus stays in the
answer field, so the keys are quiet there too.

## Out of scope for this spec's tickets

- Authentication, accounts, remote access. Loopback only; the board does not
  leave the machine.
- A server-side store, a database, a queue. Files, refs and git are the store.
- Manual ordering inside a lane (D7).
- Real-time collaboration beyond git: two people see each other's changes on the
  next fetch (a minute), as the CLI does.
- Non-loopback binding or TLS.
- Replacing the TUI.

## Look

Colours, radii, shadows and the shared controls (`.btn`, `.badge`, `.chip`,
`.kbd`, `.field`, `.seg`, `.sw`) live in `core/web/ui/src/app/styles.css`, for
light and dark; reduced motion turns every animation and transition off. The
tokens are Astryx theme-neutral (MIT); the font is Figtree (OFL), embedded in
the binary. Both are named in `THIRD_PARTY_NOTICES`.

The page asks nothing of any other host. An image in a note, a ticket body or an
epic text that lives at an address is therefore shown as a link and never loaded; a
`data:image/` picture is part of the text itself and is drawn.

## Kanzo licence rule

Kanzo (`~/projects/kanzo`) is AGPL-3.0. jaira is MIT. Therefore:

- Re-create the look from the screenshots in Kanzo's `docs/img` only: layout,
  proportions, spacing, the general feel.
- Copy no Kanzo source code, no CSS, no markup, no icons, no logo, no text.
- Do not open Kanzo's `src` while writing the page. If a screenshot cannot
  answer a question, decide it here and write it into this spec.
- A change that adds anything from Kanzo's tree is reverted, however small.

What happened, so nobody calls this a clean-room build: it is not one. While the
board was being built, agents did open Kanzo's `src` (`app.js`, `index.html`,
`service.rs`, `web.rs`) to see how it behaves. A comparison of both trees on
2026-12-22 found no shared icons, SVG paths or UI texts, and no code match
beyond prescribed file formats and common idioms. The parts that read closest,
the service files, the first-paint theme script and `sw.js`, were rewritten in
JMDM7T.

## Build and compatibility notes

- The page is the Svelte build under `core/web/ui/dist`, embedded with
  `go:embed`; `go install` needs no Node.
- `jaira web` started outside a board still serves every repo of the project
  list; there is simply no start repository to open.
- Port 4747 held by something that is not a jaira web server: the command exits
  non-zero naming the port and `--port`, and never opens the browser there. On
  a jaira web server: it records its repo (`project.Remember`), opens
  `/?repo=<key>` and exits 0. The running server picks the repo up on its next
  2 s rescan.
- Release note for every client-facing change goes in `core/release/notes/`.
