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
| D3 | Dark and light theme. The default follows the OS; a toggle in settings overrides it. |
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
| `GET /api/repos` | built | `[{key, name, root, open, start?, hidden?, error?}]` in project-list order. `open` is the open-ticket count; `start` is true on the repo `jaira web` was started in. A repo that cannot be opened is listed with `error`; the others serve. A start repo the project list does not hold (a linked worktree) is appended last with `start` and `hidden`, so the UI knows it; the UI never lists or selects it. |
| `GET /api/events` | built | Server-sent events, below. |
| `GET /api/search?q=` | built (YWGZM3) | The board filter (`core/filter`) over every ticket of every listed repository: all boards, refs, logbook, archive, and rejected tickets that lie on no board. `place` is `board`, `ref`, `logbook`, `archive` or `rejected`. `{results[{repo, repo_name, board, id, handle, title, lane, place, updated_at}], more, errors[{repo, error}]}`, newest first, at most 50 per repository (`more` says one had more). A repository that cannot be opened, or takes over 5 s, is named in `errors` and the others still answer. An empty `q` finds nothing. |

The list is the project list plus the repo `jaira web` was started in
(remembered with `project.Remember`), reconciled every 2 s: a repo added to or
removed from the list appears or disappears within one rescan, and a repo that
failed to open is retried on each.

### Board and ticket

| Method, path | Status | Answer |
|---|---|---|
| `GET /api/repos/{repo}/board?board=&q=` | built | `{board, boards, lanes[{id,name,kind,default?}], marks[{field,text}], tickets{<lane>: [...]}, tags{name: ansi256}, milestones[{id,name,colour,status,members}], sessions, unsent[ids], warnings}`. `kind` is `work`, `human`, `terminal` or `parking`. Tickets per lane are the `jaira list --json` objects, sorted `updated_at` newest first. `q` is the terminal board's filter, evaluated by `core/filter`: the answer stays whole, a ticket or logbook card that does not match carries `card.hidden`, and `marks` lists the words a card may highlight (`field` empty for anywhere, else title, goal, id, assignee). Unknown board: 404. |
| `GET /api/repos/{repo}/tickets/{id}` | built | The ticket as `jaira show --json` prints it, found wherever it lies (board, ref, logbook, archive), every key unchanged plus `version` and `assignee_names` (every name of the assignee, YWGZM3), plus one key, `panel`: `{notes[{at,author,text}], rest, waiting (answer\|sign-off\|""), owed{field: lane}, sources{field: [lane]}, lane_fields[{field,value}], missing[], commits{shas, source, stat}, links{<kind>: [...]}, accept_to (terminal lane of the ticket's own board, only in a human-exit lane), follow_up{title, context, assignee} (null outside a human-exit lane), claim{by, live, mine}, terminal, unknown_lane}` - the pieces the TUI detail and sign-off screens derive, computed by the same core helpers (`gitrepo.Stat`, `gate.LaneFields`, `validate.Missing`, `gate.OwedBy`, `ticket.DropLeadingTitle`/`StripChecklistSections`/`StripNotes`). `stat` is empty when git cannot produce it. Unknown id: 404. |

### Writes (`GET tags` planned; `move` built in 94ZZ46, the rest in V5CF3Y)

All under `/api/repos/{repo}/`. Each maps to the CLI command named and calls the
same core function (`core/edit`). Every write answers with the ticket as `jaira show --json` prints it, plus `push_error` when the remote could not be reached. Every ticket and milestone write that is saved but cannot be queued for the remote answers 200 all the same: `not_queued` says what could not be queued, why and what to do, `queued` lists the ticket or milestone IDs that were queued and `unqueued` maps each ID that was not to its text; `push_error` holds `not_queued` too, joined to the push's own failure by `; `, and nothing sends it later. A write that changes nothing may name no ID. The page keeps such a warning until it is dismissed or that ID is queued. A create whose later step failed answers 200 and says so in `not_queued` too. That ticket is read before the push, and for create, `PATCH` and the item `PATCH` it is the one the write itself returned (7VBM68): its fields and `version` are the state the write left, not what another writer did meanwhile. A malformed body or a refusal of usage is 400, a ticket or milestone that is not there 404, a rule of the board, a stale file or a ticket on its ref only 409. Bodies are JSON, at most 1 MiB, unknown keys refused.

| Method, path | CLI equivalent |
|---|---|
| `POST tickets/{id}/move` `{to, from?, force?, question?, reason?, note?, what?, why?, resolves?}` | `jaira move` as a person makes it; **built** (94ZZ46). Same gates and `move.Move` as the terminal board: a person's move (claims an unassigned ticket, a send-back is the person's), and a forward move out of a human-exit lane into the terminal lane is the board's accept. `question`, `reason` and the outcome are staged before the gate and kept by a refused move, as the CLI does. A refusal is 409 `{error, refused[{code, field, message}], force_allowed, needs[]}`, with `not_queued`, `queued` and `unqueued` beside it when text the move had saved was recorded; `needs` names the fields (`question`, `reason`, `note`, `what`, `why`, `resolves`) that would satisfy it. A send-back out of a person's lane without `note` is refused with `needs: [note]` and `force_allowed: false`; an unknown lane is 400 and cannot be forced; a move to the lane the ticket is in writes nothing. The move hook and plugins fire as for the CLI. `from` is the lane the client showed the ticket in: it is checked inside the write, under the ticket's lock, and a ticket that is elsewhere is 409 `{error}` naming its lane, with nothing written, no question, reason or note either. `force` does not override it, since it overrides gates and not another session's move; without `from` nothing is checked. The answer of a landed move carries `overrode[]` (what force switched off), `dod_unticked` (the size of a definition of done with no item ticked) and `trim_error` (the lane's trim or logbook filing failed after the write), each only when set. Any local request that reaches the page is a person: a bare JSON POST to loopback accepts signoff into done (decided, pinned by `TestWebAcceptIsAnyLocalRequests`) |
| `POST tickets/move` `{ids[], to, from?{id: lane}, ...as above}` | bulk move (D10); **built** (94ZZ46). 200 `{results[{id, moved, unchanged?, refusal?, overrode?, dod_unticked?, trim_error?, error?, status?, elsewhere?, ticket?}]}` in request order, duplicates moved once (two spellings of one ticket are one result), each ticket on its own gates and its own board's lanes; `from` is per ticket, keyed by any spelling of its id (handle, full id, prefix, either letter case), and a ticket that left its lane is refused alone (`error`, `status: 409`, `elsewhere: true`, no `refusal`, so nothing offers a retry; no other 409 sets `elsewhere`, and the page keeps the typed text for those); a ticket whose `from` entries, under different spellings, name different lanes is refused alone too (`status: 400`); empty `ids` or a `from` key that names no ticket of `ids` is 400 for the whole request; one push after the batch. The answer and each of its results carry `not_queued`, `queued` and `unqueued` as above, the answer `push_error` too |
| `POST tickets` `{title, goal, context, dod[], assignee, tags[], board?, lane?, follows?}` | `jaira create`; **built** (V5CF3Y), answers the ticket; `follows` since 7VBM68, one naming nothing is 409 |
| `PATCH tickets/{id}` `{title?, goal?, context?, assignee?, tier?, question?, mode?, waiting_on?, body?, version?}` | `jaira set`; **built** (V5CF3Y). `waiting_on` is the `blocked-reason` field. `version` is the opaque token every ticket answer (`GET tickets/{id}`, each write) carries as `version`, derived from the file's bytes, so it changes with every write, within one second too; given and no longer current: 409, checked under the write's lock (`updated_at` has a resolution of one second and is not a guard). `status`, `id`, `approved` and any other key: 400 |
| `POST tickets/{id}/notes` `{text}` | `jaira note`; **built** (V5CF3Y) |
| `PATCH tickets/{id}/dod/{n}` `{section?: dod|plan|after-done, state?, text?, proof?, version?}`, `POST tickets/{id}/dod` `{section?, items[]}` | `jaira dod`, `jaira dod --add`; **built** (V5CF3Y). Out of range: 409. `version` as for `PATCH tickets/{id}` (7VBM68): a number read before another write cannot reach another item |
| `POST tickets/{id}/tags` `{add[], remove[]}`, `GET tags` | `jaira tag`, `jaira tags`; the POST is **built** (V5CF3Y), a new name gets a colour in `.jaira/tags`; remove has no CLI command |
| `POST tickets/{id}/milestones` `{add[], remove[]}` | `jaira milestone add`, `rm`; **built** (V5CF3Y), a ticket may sit in several milestones so naming one drops no other. The rest of `milestones...` is planned |
| `POST tickets/{id}/claim`, `.../release` | `jaira claim`, `jaira claim --release` (not `jaira release`, which gives the ticket back to its ref); **built** (V5CF3Y), session `web:<actor>` |
| `POST tickets/{id}/reject` `{why, kind?, duplicate_of?}` | `jaira reject` (a person's call; the web is a person); **built** (V5CF3Y), a ref-only ticket is rejected on its ref |
| `POST tickets/{id}/archive` | `jaira archive`; **built** (V5CF3Y) |
| `POST tickets/{id}/restore` | `jaira restore`; **built** (V5CF3Y), tickets only |
| `POST tickets/{id}/logbook` | `jaira logbook`; **built** (V5CF3Y) |
| `DELETE tickets/{id}` `{confirm: <handle>, version?}` | `jaira delete`, handle typed back; **built** (V5CF3Y). With `version` (YWGZM3, how the page takes back an empty new ticket): 409 and the file stays when the ticket was written since, or a milestone or an epic lists it |
| epics: `GET epics`, `POST epics`, `PATCH epics/{name}`, `POST epics/{name}/tickets`, `DELETE epics/{name}/tickets/{id}`, `POST epics/{name}/close`, `.../reopen`, `GET unassigned` | built, the old portal (D9) |
| `GET lanes` | built (legacy shape: id, name, kind) |
| `GET/PATCH settings` | the TUI settings screen (`S`): `logbook_days` (0..9999), `dispatch` (lanes\|worker), `chat_model` (the board's `.jaira/chat-model`), `language`, `default_board` `{lanes, options, version}` (a missing or stale `version` is 409 and nothing is written); unknown keys and out-of-range values 400, written through `settings.Update`; the theme is client-side; **built** (095710) |
| `GET lane-editor`, `POST lane-editor/lanes` `{id}`, `DELETE lane-editor/lanes/{id}`, `POST .../lanes/{id}/move` `{delta}`, `.../publish`, `.../refresh`, `POST lane-editor/adopt` `{folder, id, overwrite}` | the TUI lane screen: the default board's lanes, by id, never by path (404 for an unknown id or folder); the same refusals as `jaira lanes` (a lane holding tickets, a move past either end: 409); **built** (095710) |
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
- A client that disconnects ends its goroutine. A slow client never blocks the
  watcher or another client: events wait in a per-client set keyed by repo and
  kind, so a burst reaches it as one event. A comment is sent every 15 s.

## UI layout

Modelled on the structure of the Kanzo screenshots in `docs/img` of the Kanzo
repository (dark and light): a sidebar, a header with the board's title and
filter, a row of rounded lane columns. Only the structure and proportions are
taken from them; no Kanzo code or CSS (see the licence rule).

- **Sidebar** (collapsible): the repo list from `/api/repos` with the open count
  and a dot for an error; board switcher for the repo; links to Board, Epics,
  Milestone roadmap, Settings; "Install app" when the browser offers it.
- **Header**: repo name, open-ticket count, the filter field (same syntax as the
  TUI `/`: `key:value`, comma for or, quotes), chips for active filters, the
  milestone, person and tag pickers, search, "Needs me", "New ticket". The
  address carries the filter as `q=` and "Needs me" as `me=1`; a repository
  switch clears both, a board switch keeps them.
- **Board**: lanes left to right in the board's order, horizontal scroll. A lane
  has its name, kind icon and count, and its cards. Empty lanes are thin
  vertical strips with the name written sideways (D6); they take a drop. A
  lane colour follows `kind`: agent lanes by position, human amber, terminal
  green, parking red (the colours of the old portal's lane filter).
- **Detail drawer** (right, opened by click or `enter`): title, flags,
  lane, assignee, tags, goal, context, DoD / plan / after-done with state and
  proof, notes newest last, markdown body, outcome, review, links
  (blocked-by, follows, parent, children), commits, actions (claim, move,
  reject, archive, file away, restore, delete).
- **Epics view**: the old portal's two columns (epics with progress, tickets in
  none), filters unchanged.
- **Roadmap view**: the TUI `L` milestone bubbles.
- Dark and light follow `prefers-color-scheme`; settings override (D3).

## Card spec

A card has the three content rows of the TUI card
(`internal/tui/view.go:renderCard`, drawn by `renderCardBlock`). The web draws
the same facts, as text plus glyph, never colour alone.

**Bars.** A bar of tag colour down the left edge in three slots: the first,
second and third tag in the order on the ticket (more are on the ticket, not on
the card). A bar of milestone colour down the right edge, the same three slots:
the first three milestones that hold the ticket, in file order. A slot with no
colour (a tag without a registry line, an absent tag) draws the card's own
shade. Colours are the ANSI-256 values from `board.tags` and
`board.milestones`, mapped to the theme's palette.

**Row 1: title**, one line, truncated; bold when selected.

**Row 2: meta.** The handle (six characters). If assigned: the assignee name
(through the repo's people list); `@name` in the warning colour when it is not
me.

**Row 3: flags**, in this order, joined by spaces:

| Flag | When | Source field |
|---|---|---|
| `⇣ pull` (first) | the file here is older than its ref | `behind-ref` |
| `⎙ filed <date>` | the ticket is in the logbook; read-only | logbook place |
| `○ spec` | goal, DoD, context or assignee missing | `ready == false` |
| `■ blocked` | `blocked_by` holds a ticket not done and the ticket is not actionable | `blocked_by` + the link index |
| `▲ asks` | the lane requires a question (answer it) | lane `RequiresQuestion` |
| `◆ sign off` | the lane requires a human exit (accept it) | lane `RequiresHumanExit` |
| `◇ unworked` | an agentic lane whose declared output the ticket still owes | lane + `gate.OutputOwed` |
| `✎ <name>` | `updated_by` is somebody else (name cut at 10) | `updated_by` |
| `⇢ pull` | the ticket exists on its ref only | `on-ref-only` |
| `⇅ unsent` | a write waits in the outbox | `board.unsent` (ids with a write in the outbox) |
| `Plan n/m` | the plan checklist has items; n = settled | `plan_items` |
| `DoD n/m` | the DoD checklist has items; `[-]` counts as settled | `dod_items` |
| `✓ n` | commits recorded | `commits` |
| `<model>` | the model that last ran a lane (cut at 8) | `executed_by` |

**Band.** A band runs round a card that is being worked: an agent works it, a
fresh agent reviews it, or it waits for a person. It comes from `sessions` and
the lane's kind, can be switched off like TUI `c`, and is skipped under
`prefers-reduced-motion`.

**Selection** is the card's fill; the title goes bold. Alternating shades tell
two stacked cards apart in place of a frame.

## Drag and drop

- A card drags to any lane, including a thin empty strip, and to the Epics
  view's epic list. Dropping on its own lane does nothing.
- A drop is a move with the same gate as `jaira move`. Refused: the card jumps
  back and the reason is shown, naming the rule; a person can retry with
  "force" (TUI `f`) after confirming. The page has no gate rule of its own: it
  asks exactly for the fields the refusal names in `needs` (question, reason,
  the note of a send-back, the three outcome fields).
- One card or many go through `POST tickets/move`. When every ticket moved and
  there is nothing to say, no dialog opens: the board shows it.
- Every move names the lane the person saw when they acted (drag start, `m`);
  Retry and Force name the same one. A ticket that left it is refused and the
  board shows where it is; moving it from there is a new decision.
- An answer that arrives after a repo or board switch is still shown, naming
  the ticket, with nothing to retry or force.
- A ticket that is read-only (`on-ref-only`, `behind-ref`, in the logbook) is
  not draggable; its card says why.
- Multi-select (D10): Ctrl/Cmd-click toggles a card, Shift-click selects a range
  in the lane from the last picked card, Esc clears. A picking click opens
  nothing; a picked card is filled, the current card (keyboard cursor) ringed.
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

| Key | Action |
|---|---|
| `←` `→` | previous / next lane |
| `j` `k` `↓` `↑` | next / previous card |
| `g` `G` | first / last card in the lane |
| `enter` | open the ticket in the drawer |
| `esc` | one step per press: dialog, title box or picker, drawer, picked cards, filter |
| `/` | focus the filter |
| `M` | milestone picker |
| `u` | people picker |
| `t` | tag picker |
| `h` | needs me: only tickets in a person's lane or with an open question |
| `Ctrl`/`Cmd`-`K` | search all repositories |
| `z` | thin / wide empty lanes |
| `c` | band on / off |
| `n` | new ticket; in the drawer: a follow-up |
| `e` | edit fields in the drawer |
| `m` | move the picked cards, else the open ticket, else the current card |
| `f` | force a refused move, after confirming; in the refusal dialog only |
| `x` | archive; `R` reject with a reason (restore brings either back) |
| `X` | delete, after typing the handle back |
| `a` | accept (on a ticket awaiting sign-off) |
| `b` | on the board: next board; in an open ticket: its first blocker |
| `l` | linked tickets |
| `y` | copy the full id |
| `p` | repo / board switcher |
| `L` | milestone roadmap |
| `S` | settings |
| `r` | reload now |
| `?` | this key map |

## Out of scope for this spec's tickets

- Authentication, accounts, remote access. Loopback only; the board does not
  leave the machine.
- A server-side store, a database, a queue. Files, refs and git are the store.
- Manual ordering inside a lane (D7).
- Real-time collaboration beyond git: two people see each other's changes on the
  next fetch (a minute), as the CLI does.
- Non-loopback binding or TLS.
- Replacing the TUI.

## Kanzo licence rule

Kanzo (`~/projects/kanzo`) is AGPL-3.0. jaira is MIT. Therefore:

- Re-create the look from the screenshots in Kanzo's `docs/img` only: layout,
  proportions, spacing, the general feel.
- Copy no Kanzo source code, no CSS, no markup, no icons, no logo, no text.
- Do not open Kanzo's `src` while writing the page. If a screenshot cannot
  answer a question, decide it here and write it into this spec.
- A change that adds anything from Kanzo's tree is reverted, however small.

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
