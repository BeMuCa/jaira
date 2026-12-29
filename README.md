<p align="center">
  <img src="docs/img/launcher.png" alt="The jaira launcher: a list of boards, each with its open tickets and how many wait for you" width="80%">
</p>

A kanban board for the work you do with coding agents, stored as markdown files
inside your repository.

Hand a coding agent one task and it reliably becomes five. Within a session that
is fine. Across sessions it is not: what each sub-task was *for* and where it got
to both evaporate, and there is no artifact left to reconstruct them from.

jaira makes that state durable and visible. Tickets travel with the code: a
teammate clones, runs `jaira fetch`, and sees the same board. No server, no
accounts, no setup.

```
repo/                              ~/.jaira/
├── .jaira/                        ├── lanes/       your custom lanes
│   └── tickets/*.md               ├── projects.json
└── src/                           └── state/<worktree>/   sessions, locks
```

<img src="docs/img/board-main.png" alt="The board: ten lanes from Backlog to Blocked, with tickets in Backlog, Todo, Implementing, Human Review, Done and Blocked" width="100%">

One window over every project, with the whole flow on one screen: a dot per
ticket, agents counted per step, and the arrow lit where work just moved:

<img src="docs/img/pipeline.png" alt="The compact pipeline view" width="100%">

The repository holds only tickets. Everything ephemeral (what each session is
focused on, write locks) lives under your home directory, so `.jaira/` never
mixes committed content with scratch state.

## Features

- **Milestone Roadmap.** Press `L` on the board. Each milestone on the roadmap
  is a bubble, filled as far as its tickets are done, with arrows from what
  comes first to what comes after. `enter` on a bubble shows the milestone's
  goal and tickets; `b` there shows the board filtered to it. Put a milestone
  on the roadmap with `jaira milestone create <name> --goal <text> --after <a,b>`;
  `--after ""` starts a swimlane of its own, and without `--after` it stays off.
  Each swimlane is a road, named `Road-1`, `Road-2`, … until somebody names it:
  on the roadmap `↑` from a swimlane's top reaches its header and `enter` names
  it; `jaira road create|add|rm|set|ls` does the same from the command line.
  - Use case: see how far each round of work is, and which round comes next.

  <img src="docs/img/milestone-roadmap.png" alt="The Milestone Roadmap: cart-basics with 2 of 2 tickets done, then payments-v1 with 1 of 4, then webhooks with 1 of 2, and sessions with 0 of 3 in a second swimlane" width="70%">

- **Cockpit in Claude Code.** A frame titled `jaira-cockpit` above the prompt
  counts the agents at work and the tickets waiting for you, with Accept, Give
  back, Explain and Discuss for each. `jaira roles install --force` installs
  it; start a new session after. See
  [the cockpit](#the-cockpit-a-claude-code-mod-for-the-session-you-work-from).
  - Use case: accept or return finished work without leaving your Claude Code
    session.
- **Explanation pane.** In the cockpit, Read explanation shows a review
  finding, why it counts, and its options as numbered rows. Press a number, or
  the arrow keys and Enter, or write your own answer; the choice lands on the
  ticket as a `decision:` note.
  - Use case: answer a review finding in a few keys, with the answer kept on
    the ticket.
- **Overview pane.** The cockpit's Overview button shows In work, Queue and Put
  back, and above them the open pull requests: which wait for a person, where CI
  runs, where it is red or a thread is open. Its Log tab lists what was created or put back in the last seven days,
  and filters by person, each person in their own colour, by lane and by kind (created or put back).
  - Use case: see what runs, what is next and what was parked, in one place.
- **Epics and `jaira web`.** `jaira epic create`, `add`, `ls` and `show` group
  tickets into features and count done X of Y, follow-ups included. `jaira web`
  opens the board on 127.0.0.1:4747; its Epics view drags tickets onto epics and
  shows each epic's progress. Epics need a repository with a remote. The
  button at the top right makes what the page shows: a ticket, an epic (the
  teamlead splits it into tickets) or a milestone.
  Its page `/waiting` is made for a phone: the tickets of every board of the
  project shown that wait for you, with the cockpit's light and the review's notes.
  `/messages` has the notifications and the chat of `jaira board`, and the open
  questions of your chats.
  `--allow-host <name>` lets a private proxy on the same machine, such as
  `tailscale serve`, pass the whole page on, every project of it, to read only —
  until you register the phone or another computer with `jaira web device add`:
  then Face ID, Touch ID, Windows Hello or a security key opens Execute,
  Translate, Explain and the open questions of your chats there, and the open
  cockpit carries them out. A registered device also creates a ticket,
  changes the assignee of one, and reads and writes messages, without a cockpit ([docs/PHONE.md](docs/PHONE.md)).
  - Use case: sort a backlog into features with the mouse, then see how far
    each feature is.
- **Lanes are agent steps.** A lane can carry a prompt, a model tier and the
  fields it must produce. A lane a person owns is marked, and an agent cannot
  move work on out of it. See [Lanes are pipeline stages](#lanes-are-pipeline-stages).
  - Use case: a cheap model implements, a strong model reviews, a person
    accepts.
- **One agent per ticket.** This is the default. One agent carries a whole
  ticket through every lane; only the fresh-context lane (`review` on the
  shipped board) gets a new agent. Set `"dispatch": "lanes"` in
  `~/.jaira/settings.json`, or switch "Agents per ticket" under `S` on the
  board, to get one new agent per lane instead.
  - Use case: keep one agent's context from plan to tests, instead of a new
    agent per lane.
- **Several milestones at once.** `M` on the board opens the milestone picker.
  Tick milestones with space and press enter to see the tickets of all of them.
  - Use case: look at the tickets of two releases side by side.
- **Tickets are markdown in git.** One call files a complete ticket:
  `jaira create <title> --goal … --context … --dod …`. Then
  `jaira dod <id> <n> --done --proof "<file:line or test>"` ticks a criterion
  and says what makes it true.
  - Use case: months later, read what a ticket was for and what proved it done.
- **Board filter.** `/` filters the board. `key:value` narrows to one field,
  such as `lane:`, `assignee:`, `tag:`, `milestone:` or `epic:`; spaces combine,
  a comma means or.
  - Use case: `lane:done milestone:webhooks` lists what is finished in one
    milestone.
- **Tags with colours.** `jaira tags` lists the tags the board already uses;
  `jaira tag <id> <name>…` adds one. The colours live in the hand-editable
  `.jaira/tags`, one `name: <ansi256>` line per tag.
  - Use case: a team reuses one name per subject, so a tag filter finds every
    ticket.
- **Follow-ups link themselves.** On a branch named after a ticket (e.g.
  `feat/f914qh`), `jaira create` links the new ticket to that one and says so;
  `--follows none` turns it off. Press `l` on a card to see every ticket linked
  to it, for example what it waits on, what it blocks, and what follows it.
  - Use case: a problem found while working a ticket stays tied to the ticket
    it came from.

  <img src="docs/img/board-links.png" alt="The board with the Links window open on one ticket: the ticket it blocks, a related ticket, and a follow-up" width="100%">
- **Send-back rounds.** A ticket sent back to an earlier lane gets `round:`,
  which starts at 2 and grows with every send-back. Each review verdict records
  `review-round:`, the round it judged.
  - Use case: tell a current review verdict from one an earlier round left
    behind.
- **Live board.** An open board shows a changed ticket within a second, without
  a reload.
  - Use case: keep the board open on a second screen and watch agents move
    cards.
- **Scriptable.** Every read command takes `--json`, and the exit codes are a
  stable contract. `jaira json get <path>` reads one JSON field in a shell
  script, without jq or python3.
  - Use case: any bash-capable agent or CI job reads and moves tickets.
- **Windows and GitHub Copilot.** Install on Windows with one PowerShell line
  (see [Install](#install)). `jaira roles install --agent copilot` writes the
  roles where GitHub Copilot reads skills.
  - Use case: a teammate on Windows, or one who uses Copilot, works the same
    board.

## Install

```bash
curl -fsSL https://raw.githubusercontent.com/BeMuCa/jaira/master/scripts/install.sh | sh
```

That downloads the latest release for your OS, verifies its checksum, and puts
the binary in `~/.local/bin` (override with `JAIRA_INSTALL_DIR`), then runs
`jaira roles install --global` so the role skills and the cockpit are in
`~/.claude/skills` (set `JAIRA_NO_ROLES=1` to install only the binary). It asks
what jaira should call you; without a terminal it says how to set the name
instead. On Windows, in PowerShell:

```powershell
irm https://raw.githubusercontent.com/BeMuCa/jaira/master/scripts/install.ps1 | iex
```

That does the same for Windows: `jaira.exe` goes to
`%LOCALAPPDATA%\Programs\jaira` (override with `JAIRA_INSTALL_DIR`), which it
adds to your user `PATH`, asks for your name and sets up the roles the same way — no admin rights,
and running it again updates in place. Or build from source:

```bash
go install github.com/BeMuCa/jaira/cmd/jaira@latest
```

Or download a binary from the releases page and put it on your `PATH`. Either
way it is a single static executable with no runtime dependency: nothing to
install alongside it, no daemon, no database.

Windows Defender has flagged unsigned jaira releases as a trojan — a false
positive of its machine-learning heuristics. What to do about it, and how the
release reports it to Microsoft, is in [docs/WINDOWS.md](docs/WINDOWS.md).

`git` is optional. jaira works fine in a directory that is not a repository; you
only lose the parts that are about sharing (`jaira share`, the merge driver).

### Upgrading

```bash
jaira self upgrade
```

Replaces the binary in place with the latest release, verifying its checksum
first, the same way the install script does. `--check` reports what is
available without installing anything; `--version vX.Y.Z` installs that exact
release, including going back to an older one. A Homebrew or `go install`
build is refused with the right command for that install instead — jaira
never overwrites a file another tool owns.

Once the new binary is in place, `self upgrade` runs that new binary's
`jaira update --roles` and prints what it did: a board you are in gets its
jaira section, and the skills already installed — this repository's and your
personal ones — are brought up to date. Lanes are not touched; run
`jaira update --lanes` for those. If you edited a skill file, it is named and
left alone, and the upgrade still succeeds. If that step cannot run, you get one
line saying so and the command to run yourself.

jaira checks for a new release at most once an hour, in the background, and
never on the command path: nothing you run ever waits on the network for
this. When a newer one is known, the launcher and the board show a pill
`^ 0.2.0` under the version at the top left — run `jaira self upgrade` to
install it; an open board picks it up without a restart. `jaira next`,
`jaira resume`, `jaira claim` and `jaira move` print one line on stderr saying
so, which tells an agent to show you what `jaira self upgrade --check` and
`jaira update --roles --lanes --dry-run` report, ask you whether to update
and, only on a yes, run `jaira self upgrade` and then
`jaira update --roles --lanes`. Their stdout
and `--json` stay clean, so a script or an agent driving jaira is never
disturbed by it; every other command stays quiet.
When you are up to date the version reads `jaira 0.1.0 · up to date`. Set
`JAIRA_NO_UPDATE_CHECK=1` to turn the check off entirely: no pill, no
stderr line, no "up to date"; the version still shows.

This is different from `jaira update`, just below, which is about a
*repository's* board setup and downloads nothing.

If `jaira --version` does not show the version you just installed, you have
two copies: the install script writes `~/.local/bin`, `go install` writes
`~/go/bin` (or `$GOBIN`), and whichever comes first on your `PATH` runs.
`which -a jaira` lists them; keep one.

### Install as an app and run in the background

`jaira web` serves the board at `http://127.0.0.1:4747`. Two things make it
always there:

**As an app.** Open the address in Chrome or Edge and press Install in the
address bar, or "Install app" at the bottom of the sidebar. The board then opens
in a window of its own with the jAIra icon. Firefox and Safari do not offer this.

**As a background service.** `jaira web --install-service` starts the board at
every login with no terminal:

| OS | What is installed | Where |
| --- | --- | --- |
| Linux | a systemd user unit, `jaira-web.service` | `~/.config/systemd/user/` |
| macOS | a launchd agent, `dev.jaira.web` | `~/Library/LaunchAgents/` |
| Windows | a scheduled task, `jaira-web`, run without a console window | Task Scheduler |

It runs `jaira web --no-open --port 4747`; `--port` picks another port (`0` is
refused: the service needs an address that stays put). It needs no administrator
rights. The service has no start repository: it serves every repository the
project list knows, and a later `jaira web` in a repository adds that one to the
running board. Its log is `~/.jaira/web.log`.

- **Linux** starts the unit at login. For boot, without logging in, run
  `loginctl enable-linger $USER` once.
- **PATH and git.** A service starts with a thin environment, so install writes
  the `PATH` of the shell you ran it from (and `JAIRA_HOME`, if set) into the
  unit or plist. Install from a shell where `git` is found. An SSH agent is
  usually not there for a systemd user unit: a fetch or push that needs one
  fails, is logged and shows in the page's sync state, and nothing is lost.
- **Upgrading.** `jaira self upgrade` restarts an installed service and checks
  through `/api/hello` that the new version answers; if it does not, you get a
  warning and the exit code stays 0. A Homebrew or `go install` build is not
  upgraded by `self upgrade`: after `brew upgrade` or `go install`, run
  `jaira web --install-service` again, which always restarts the service.
- **Removing.** `jaira web --uninstall-service` stops and removes it; with none
  installed it says so.

### Bringing a board up to date

A newer binary on an older board says so once per board and jaira version,
on the first command after the upgrade:
`this board was set up by an older version of jaira — run 'jaira update'`.
Run it in the repository:

```bash
jaira update
```

It rewrites the jaira section of `CLAUDE.md`/`AGENTS.md` for this board's
lanes and lists what changed since the version that last ran there. Commit
that section along with your next change, or leave it — it is only the agents'
copy of the rules.

It also looks for what only a ticket file holds — a change typed into it, or
written by an older jaira — in every worktree of the clone. The ticket takes the
file over when it has not changed since; else it stays as it is. Either way it
gets a note with the difference, and the file is copied first and the copy named.

That is all a plain `jaira update` writes. Right after the jaira-section line it
prints a line for each part that is behind — roles, lanes — naming the switch
that brings it up:

```bash
jaira update --roles            # skills already installed here and in ~/: roles, cockpit mod, jaira skill
jaira update --lanes            # this board's lane files that are an older shipped version
jaira update --dry-run --roles --lanes   # list what would be written, write nothing
```

`--roles` never installs for the first time — `jaira roles install` does that —
and works outside a board too, for your personal skills only. A file that is an
older version of one jaira shipped is replaced without `--force`. A file you
edited is named and left alone, and the command exits 3; `jaira roles install
--project --force` (or `--global --force`) or `jaira lanes use <id> --force`
replaces it. A lane you edited is named only when jaira ships a newer version
than the one you edited: `jaira lanes diff <id>` (`--board <name>` for a named
board) shows what is new and prints the `git apply` command that takes it over
and keeps your edits. `--dry-run` prints the
same lines as "would ..." with the same exit code and does not even stamp the
version.

Once per jaira version, any board command prints one line on stderr when the
jaira skills in your personal skills directory are older than the binary,
and names `jaira update --roles`.

**No update path changes whether the board is shared.** `jaira update`,
`jaira self upgrade`, `go install` of a newer build, the first command after
the binary changed, and `jaira init` run again leave a shared board shared and
a private one private. Only `jaira share` and `jaira share --undo` change it.
The one thing `jaira update` moves is where a private board is excluded: an
entry an older jaira wrote into `.gitignore` goes to `.git/info/exclude`, and
the changed `.gitignore` is yours to commit once.

## Start

```bash
cd your-repo
jaira init      # creates .jaira/, private: excluded in .git/info/exclude
jaira           # opens the board
```

**A board starts private.** `init` excludes it in `.git/info/exclude`, so your
tickets are yours alone. That file belongs to the repository's git directory,
covers every worktree, and never shows up in a diff: the tracked `.gitignore`
stays untouched. When you want the team to have them:

```bash
jaira share
git add .jaira .gitignore && git commit -m "share jaira board"
```

Publishing is a decision rather than a default, because the tool cannot know whether your
notes are ready to be read by everyone who can clone the repository. `jaira share
--undo` makes it private again; nothing about the tickets changes either way, so
it is not a migration.

The board's lanes go along: `.jaira/lanes/` is committed with the tickets, so
everybody works the same lanes, in the same order, with your edits. A board
shared with jaira 0.7.0 or older still keeps them out of git; `jaira update`
says so, and running `jaira share` once more publishes them.

A teammate then joins with nothing but the README:

```bash
git clone <the repository> && cd <it>
# install jaira as above, then:
jaira fetch     # brings in the tickets that travel on their own refs
jaira           # opens the board
```

There is nothing to set up: jaira recognises the clone as a shared board, also
when no ticket came with it, and binds the field-aware merge driver on the first
command. Later, when someone has upgraded jaira, `git pull`,
upgrade your own binary (see [Upgrading](#upgrading)) and run `jaira update`.

The team flow is pull-based. A captured ticket belongs to nobody; whoever pulls
it out of the backlog becomes its assignee in the same move. Pull before you
pick, push after you pick, and a teammate's claim shows on the card as an
@-marked name in a colour of its own.

## A ticket

```markdown
---
id: 01KZSAMZMANMNFNHS05J0VAG6T
title: Fix session cookie dropped on 302
status: in-progress
ready: true
creator: berk
assignee: berk
executed-by: haiku
goal: Session must survive the OAuth round-trip
context: |-
  Reported in chat while debugging Safari logouts. The cookie is dropped
  cross-site on the OAuth redirect, so users are silently logged out
  mid-flow. Reproduced on Safari only.
blocked-by: []
commits:
  - 4f2a1c9
model-tier: cheap
outcome-what: Set SameSite=Lax and re-issued the cookie on 302
outcome-why: The cookie was dropped cross-site, silently logging users out
outcome-resolves: >-
  The DoD asked for survival across the OAuth round-trip; re-issuing on
  redirect closes the gap, verified by session_test.go
created-at: 2026-08-11T21:11:27Z
updated-at: 2026-08-11T21:14:03Z
updated-by: berk
---

# Fix session cookie dropped on 302

## Definition of Done

- [x] session survives the OAuth round-trip
- [x] covered by a test
- [ ] reviewed and merged
```

The file format *is* the API. Writing one field rewrites only that field's bytes,
so a lane change shows up in git as a one-line diff, not a reformatted file. On a
board with a remote the file in a commit is a copy of the ticket's ref, so change
a ticket with `jaira`, not in the file (see below).

Three details are load-bearing:

- **`assignee` is always a human**, even when an agent does the work. The model is
  recorded separately as `executed-by`. Ownership of an outcome does not transfer
  to a language model.
- **`outcome-resolves`** is not a restatement of what changed. It is the argument
  that the change satisfies the definition of done, enough to review without
  opening the code.
- **The definition of done is a checklist in the body**, not a frontmatter string,
  because that is how acceptance criteria are actually written. It also earns its
  keep at the terminal lane: a ticked box is a human editing a file, which is
  evidence a model asserting "it works" cannot manufacture.
- **`mode:`** says how the ticket is worked rather than what is in it. Empty —
  the default — means the lanes run autonomously. `conversational` means a
  person asked to read along: the agent shows its diff after every
  definition-of-done item and waits for them, and still commits itself as it always does.
  Answering a design question does not make a ticket conversational; the
  shipped roles set the mode only on that request. It is written with
  `jaira set <id> mode=conversational`, takes no other value, and nothing clears
  it automatically — a person does, with `jaira set <id> mode=`.
- **`external:`** is reserved for a future Jira/YouTrack adapter. jaira never
  interprets it and never rewrites it.

## The lanes

```
BACKLOG → TODO → PRE-PROCESS → IMPLEMENTING → HITL → REVIEW → HUMAN REVIEW → DONE
                                                │                   ▲
                                                └ needs you ────────┘        + BLOCKED
```

Anything can be thrown into the backlog. Nothing *leaves* it without a goal, a
definition of done, the context it came from, and an assignee.

That gate is the point of the tool. Capture should be frictionless and execution
should not be: an agent that starts work with no checkable target produces work
you cannot review. Acquiring a definition of done is the price of admission to a
run.

`REVIEW` is a **human checkpoint**: no agent may move a ticket on out of it —
sending it back to an earlier lane is allowed, since that accepts nothing. The
review agent writes its verdict and stops; you accept the work in the board, or
raise a follow-up ticket that carries the context across and links back.

`DONE` requires every checklist item marked done, and the plan finished too, if
the ticket has one, since the criteria cannot have been met while the work that
meets them is still in progress. It also requires the commits that carry the
change recorded on the ticket: the requirement sits where work is accepted, so
a ticket can move through review before it is committed, but nothing is
accepted that cannot be checked.

`BLOCKED` refuses a ticket that cannot say what it is waiting on. Pass
`--reason "..."` on the move, or record the blocking ticket in `blocked-by`,
which counts as the answer.

A review agent cannot certify its own work. This is not politeness about AI: LLM-as-judge
is measurably poor at catching real defects, so a terminal
state gated on a model's own assessment would mean nothing. There was once a
`--signal` flag that accepted free text as evidence and never checked it; it was
removed rather than repaired.

## Lanes are pipeline stages

A lane can bind a prompt, a model tier, and an input/output contract. That turns
the board from a progress display into a pipeline you can watch: a cheap model
implements, an expensive one reviews.

**A board is its lane directory.** Whatever lane files `.jaira/lanes/` holds
are the board — all of it, in the order of the `order` file beside them, and
nothing is added underneath. A new board gets its files written on first use:
your default board's selection, or the ten shipped lanes. Remove a lane and its
file goes; the shipped lanes stay on offer in the catalogue, and `jaira lanes
add` brings one back. `jaira share` commits the directory with the tickets, so
everyone on a shared board runs the same lanes.

Custom lanes are single files in `~/.jaira/lanes/`, the catalogue, so sharing
one is sending someone the file.

**Lanes other people made** live in this repository's [`lanes/`](lanes/)
directory — the marketplace, which is nothing more than that directory.
`jaira lanes market` lists them; `jaira lanes market adopt <id>` puts one in
your catalogue; `jaira lanes add <id>` puts it on a board. **To add yours, open a
pull request with one file under `lanes/`.** CI parses every file there, so a
lane that does not load fails the build rather than the person who adopts it.
Read a lane before you adopt it: adopting means running its prompt at the model
tier it declares.

```markdown
---
id: critique
name: Critique
after: review
precedence: 55
agentic: true
model-tier: strong
input-requires: [goal, definition-of-done, outcome-what, diff]
output-produces: [outcome-resolves]
---
# Prompt

Look for defects the implementer would not have noticed...
```

Ask the tool to assemble the input rather than letting the agent decide what
context matters:

```bash
jaira show JJN9KH --for-lane critique --json
```

That returns the prompt, only the declared fields, and the diff of the ticket's
own commits. If the agent chose its own context, the contract would be a
suggestion.

**A loop lane can stop itself.** `max-rounds: <n>` in a lane file is how many
times in a row that lane may send a ticket back; the next send-back is refused
(exit 3) with a message naming the lane a person answers in, usually `human`.
The shipped critique, optimize and testing lanes say `max-rounds: 3`. The count
is the ticket's `back-count`: a send-back made by a person — in the board, or
`jaira move` typed at a terminal — is never refused and starts it again, as
does one from another lane; the hand-off into a lane a person answers in (one that
takes a question and no agent works) is never refused, wherever the board draws it; and `--force` overrides it like any
refusal.
`--for-lane` hands on `max_rounds` and `rounds_left` for such a lane. The value
must be a whole number above 0; anything else is refused when the lane loads.

**A lane can run several agents.** `agents: <n>` (a whole number from 1 to 9,
default 1) says how many agents run that lane's prompt. jaira starts none itself:
`--for-lane` hands on `agents`, and the role skills say how they run. On a lane
that changes code they run one after another (1, then 2, then 3), each on the
previous one's result; on a lane that only reads they run in parallel and their
findings are united into one result and one verdict. jaira cannot tell the two
apart and allows the key on every lane — whether it makes sense is yours to judge.

Both agent files (`CLAUDE.md`, `AGENTS.md`) carry a generated block naming this
board's lanes in order, any loop a lane declares, and for each lane whether an
agent may work it at all. It also says the thing that is easy to assume wrong:
nothing runs by itself. A lane's prompt fires because a session ran it, and
`jaira next --per-lane` is how that session finds the lane with work waiting.

That block follows the board rather than waiting to be refreshed: adding,
adopting, removing or reordering a lane rewrites it, from the CLI and from the
settings screen alike. A lane file edited by hand goes through neither, so
`jaira validate` reports when the block and the lanes have drifted apart. Text
after a `jaira:local` marker you add inside the block survives every rewrite, so
a project's own rules live with the note instead of contradicting it from
outside.

A teammate without your `critique` lane still sees those tickets, in a read-only
passthrough column. Hiding them would be the worse failure.

### A lane that runs a skill or a script

A lane can name a skill, a repository script, or both, and can hold a ticket in
the lane until a receipt says the side effect happened:

```markdown
---
id: send-summary
name: Send summary
after: in-progress
agentic: true
model-tier: cheap
skill: ponytail
script: scripts/send-summary.sh
receipt: required
---
Send the summary of this ticket once, then stop.
```

- `skill` names a skill installed for this repository or for you. The prompt body
  is then only the extra instruction beside it, so it may be left empty.
- `script` is a path inside the repository. jaira never runs it. `jaira show
  <id> --for-lane send-summary --json` hands the agent the command, with
  `JAIRA_IDEMPOTENCY_KEY` set, and the agent runs it from the repository root.
- `receipt: required` keeps the ticket in the lane until `jaira receipt <id>
  <result>` has written the receipt for this round. The key is
  `<ticket id>-<lane>-r<round>`. A send back into the lane is a new round and may
  run again on purpose.
- The script passes the key to its provider, which can then refuse a repeat. If a
  session dies between the send and the receipt, the receipt is missing and the
  script runs again with the same key. jaira cannot tell whether the first send
  happened, so the provider has to refuse the repeat.
- A script holds no secrets. It reads its own from the environment, a config
  directory or a keychain. Nothing in the lane file, the ticket, a note or the
  repository may contain one.

## Tickets travel on their own git refs

Hand someone a ticket today and they learn nothing: the ticket file lives in
the branch of whoever wrote it, and if that branch is unpushed, stale or
force-pushed, the assignee sees neither the title nor the id. Scanning every
branch for ticket files is expensive and still wrong.

So every write also puts the ticket on a ref of its own, and a milestone —
the file that names which tickets belong to one round of work — travels the
same way, for the same reason: it has to reach everybody without waiting for a
branch to be merged.
A milestone's ref is named after its ID, a random six characters, and the
name is only the file name in its tree: renaming one is an ordinary write on
its one ref, so two people renaming and creating at once leave two milestones
and never none.

```
refs/jaira/tickets/<id>         one ref per ticket, its tree carries <id>.md
refs/jaira/milestones/<ID>      one ref per milestone, its tree carries <name>-<ID>.md
```

A ticket written here is on `refs/jaira-local/tickets/<id>` until the remote has
taken it, and every worktree of the clone reads that first: a move made in one
shows on the board of all of them at once, without a network. The send leases on
the state the change was made on. If somebody else wrote the ticket meanwhile,
changes to different fields are brought together; where both changed the same
field or the text, the first one on the remote stands and yours is kept and named.

Those refs belong to no branch. The default refspec does not fetch them, so a
teammate who does not use jaira sees none of it, and they never show up as a
branch or in a hosting provider's web UI. The tree carries the whole file
rather than just an id or a name, so the other side reads it with no checkout
and nothing to merge:

```bash
jaira fetch                                     # one round trip, no branch
git show refs/jaira/tickets/<id>:<id>.md        # or read it by hand
```

`jaira fetch` marks each card `@you`, `new`, and `ref-only` — the last being
the property that matters: this ticket is in no branch you have. A ticket that
has just become yours also raises a desktop notification, once, and the board
fetches on its own every minute.

<img src="docs/img/demo-machines.gif" alt="Two machines, two clones, one remote: a ticket filed on one turns up on the other" width="100%">

Two containers, two hostnames, two sets of branches, and nothing in common but
the remote. Nobody pushed a branch and nobody sent a message.

**The push is a compare-and-swap.** Each ref commit takes the SHA you read as
its parent, so a stale write is a non-fast-forward that git rejects by itself,
and `--force-with-lease` covers the first write, where no commit has a parent
to compare. A race is detected on the spot rather than three days later at a
merge, and the message names who was quicker and where the ticket now is.

**Writing works offline.** A write is queued, not pushed: sending happens
after the command, and only in a process that actually wrote something, so
`jaira list` never waits for a remote. If there is no route, the ticket is
correct locally, the card says `unsent`, the command says so once, and it goes
out with the next jaira command in any worktree of the repository — a command
that only reads sends it from a detached `jaira fetch`. If somebody else wrote
the ticket first, your change is merged into theirs and sent; a field you both
changed holds it back until `jaira resolve`. The next command says which, and
where your version is kept. This is also why the board and the git merge driver can write tickets
at all — neither may block on a network.

**The code commit carries the ticket file as well**, as a copy of the ref that
jaira makes: `jaira claim`, `pull`, `take` and `share` install a `pre-commit` and
a `post-commit` hook in this clone, and a commit that carries code gets the file
of the ticket its branch is named after (`feat/a3k9qp`) and of every ticket whose
file is staged. Nobody stages it, and no other command leaves a ticket file for
`git status` to report. A hook of your own is never written over, nor is
jaira's once you add a line to it: jaira looks for its own line there and prints
it where it is missing, to be added as it stands. The hook never stops a commit.
`jaira export <id>` does the same by hand — needed for a second ticket on one
branch. A project can have its CI refuse a ticket file that was never a state of
its ref, as this one does with `scripts/check-ticket-refs.sh`.

The two answer different questions:

| | File in the commit | Ref |
|---|---|---|
| Answers | what this change was, and why | where the ticket stands now, and with whom |
| Read by | the reviewer of the diff | the board, notifications, another machine |
| Changes | with the next commit that carries code | on every move, claim, note |
| Lives | permanently, in the history | while the ticket is on the board |

On the board it is one story per ticket, not two panes to compare: the local
file and the ref are merged field by field by the same resolver the merge
driver uses (see **Concurrency** below), with the ref's parent blob as the
merge base. Progress is never reverted — a local edit made a minute ago cannot
drag a ticket back out of review because a reviewer touched it first.

`~/.jaira/settings.json` holds the three choices this needs, all optional:

```json
{ "remote": "origin", "notify-off": false, "hook": "/path/to/script" }
```

`"remote"` is a default for every board opened on this machine, not an order.
A remote name belongs to one clone — the repository this machine knows as
`upstream` is `origin` to somebody who cloned it directly — so the answer for
one board lives in that clone's own git config:

```sh
git config jaira.remote upstream
```

The order jaira resolves it in:

1. `git config jaira.remote` in the clone. Set for this repository, so it is
   used as given and never falls back; if that remote is gone, the ref command
   stops and names it. Shared by every worktree of the checkout, and never
   committed, so the next person's clone is not told what to call things.
2. `"remote"` in `settings.json`, when this repository actually has a remote by
   that name.
3. The repository's only remote, when it has exactly one. A single-remote
   checkout therefore works with nothing configured, even while `settings.json`
   names a remote it has never heard of.
4. Otherwise the command stops. Several remotes and none of them the one asked
   for is ambiguous, and guessing would sooner or later push a ticket ref into
   a fork, where nobody would look for it.

The hook is called on `move` and `claim` for delivery that does not wait for
the other side to fetch. jaira only calls it and brings no dependency of its
own: the script gets `JAIRA_EVENT`, `JAIRA_TICKET`, `JAIRA_TITLE`,
`JAIRA_STATUS`, `JAIRA_ASSIGNEE`, `JAIRA_ACTOR` and `JAIRA_ROOT` in its
environment, and what it does with them — a Slack webhook, ntfy.sh, Telegram —
is yours.

`jaira hook example` prints a working script for that field, so the first one
does not have to be invented: `jaira hook example > ~/.jaira/notify.sh && chmod
+x ~/.jaira/notify.sh`, then point `"hook"` at it. As printed it rings the
terminal bell — twice for a lane that belongs to a person, once for a finished
ticket, and not at all for the lanes an agent works, because only a state in
which nothing moves without you is worth a sound. It installs nothing and needs
nothing installed; the script marks the lines to replace to deliver elsewhere.

**The fork limit, stated plainly:** refs do not travel across forks. Everyone
taking part pushes to the same board repository, which means participation
requires push access to it. A contributor without push access keeps the ticket
file in their branch and their pull request; they lose the ref channel, not the
board. A board in a directory that is not a repository, or with no remote,
simply does not use refs and behaves exactly as before.

## What git is actually doing

No part of this is a protocol of its own. Every step is a git command you could
type yourself, which is the reason it works against GitHub, GitLab or a bare
repository on a shared drive without any of them knowing what jaira is.

| Step | The git underneath |
|---|---|
| write a ticket to its ref | `hash-object -w`, `mktree`, `commit-tree` — a commit whose tree holds `<id>.md`, with the SHA you read as its parent |
| send it | `push --force-with-lease=<ref>:<the SHA you read>` — refused if anybody wrote since |
| see what exists | `ls-remote origin 'refs/jaira/*'` — the whole board, tickets and milestones, in one round trip |
| collect it | `fetch --prune origin '+refs/jaira/*:refs/jaira/*'` — both namespaces in one refspec, or you get cards whose milestone file nobody has |
| read a ticket without a checkout | `show refs/jaira/tickets/<id>:<id>.md` |
| read a milestone without a checkout | `ls-tree --name-only refs/jaira/milestones/<ID>`, then `show refs/jaira/milestones/<ID>:<name>-<ID>.md` |
| a ticket's history | `log refs/jaira/tickets/<id>` — every move it ever made |
| has it landed | `rev-list -1 <branch> -- .jaira/logbook/*/<id>* .jaira/archive/<id>*` |
| the backup branch | the same three plumbing commands, one tree with every ticket in it |

Two consequences worth stating, because both are load-bearing:

**The compare-and-swap is git's, not ours.** A ref update is atomic at the
hosting provider, and `--force-with-lease` refuses when the ref moved since you
read it. That is the whole concurrency mechanism: no server decides who wins,
the remote's own ref lock does.

**Nothing here is visible to anyone who does not want it.** `refs/jaira/*` is
outside `refs/heads`, so the default refspec never fetches it, it is not a
branch, and it does not appear in a hosting provider's web UI. A teammate who
does not use jaira clones the repository and sees an ordinary project.

## How two people hand work over

<img src="docs/img/demo-split.gif" alt="Ada writes a problem down without assigning it; Grace takes it; Ada finds out from the board" width="100%">

Ada writes a problem down and says nothing about who should fix it. Grace looks
at the board because she felt like it, decides to take it, and pulls. Ada looks
again and the board tells her. Not a word was exchanged.

A ticket nobody is working lives on its ref and nowhere else. Pulling it is
what makes it yours and puts it on your disk, and that pull is a compare-and-swap, so exactly one
person can be holding it:

```mermaid
sequenceDiagram
    autonumber
    actor A as Ada
    participant R as origin<br/>refs/jaira/tickets/*
    actor B as Grace

    A->>R: jaira create "fix the 302" --assignee grace
    Note over A: no file on Ada's disk:<br/>the ticket is on its ref
    B->>R: jaira fetch
    R-->>B: "fix the 302  @you new ref-only"
    Note over B: a desktop notification, once
    B->>R: jaira pull  (assignee = grace, compare-and-swap)
    R-->>B: accepted
    Note over B: now, and only now, the file<br/>exists under .jaira/tickets — here
    A->>R: jaira pull  (same ticket)
    R-->>A: refused: "grace has it"
    Note over A: nothing written on Ada's disk
    B->>B: work, commit the code (jaira adds the ticket)
    B->>R: jaira move --to review
    B->>R: jaira release  (optional)
    Note over B: assignee cleared, file removed:<br/>anybody can pull it again
```

Reading and changing a ticket needs no pull: `jaira list` and `jaira show` give
the newest state from any checkout, and `jaira note`, `set`, `dod`, `claim` and
`move` write it onto the ref, with a file here or without one. An older file
here is brought up to the ref by the write; a line only that file had is kept
aside first, and the command says where. Pulling is for taking a ticket over.

**What each step buys**

| Step | Why it is that way |
|---|---|
| `create` writes only the ref | While nobody is working it, a file in somebody's checkout is a copy a merge can duplicate, and it hides who the ticket belongs to |
| an assignment does not materialise anything | Assigning reserves the ticket; the assignee still pulls it themselves, and which branch they work in is not the assigner's business |
| `pull` pushes first, writes the file second | The other order leaves the loser of a race holding a file that belongs to somebody else |
| the ref's `assignee` gates the pull | The compare-and-swap only rules out two writes in the same instant; it cannot say "this is not yours", because a pull re-reads the ref right before writing |
| `release` clears the ref, then removes the file | Without it an assignment is a reservation nobody can hand back |

<img src="docs/img/demo-board.gif" alt="An open board on one machine grows a card when somebody files a ticket on another" width="100%">

The board on the right is on another machine, opened with `jaira` and nobody
touching it. A ticket filed on the left turns up as a card, with the line at the
bottom saying which one became yours.

A board with no remote behaves exactly as it always did: the file is the board.
That branch is decided in one place, so no command has to know which mode it is
in.

## The backup branch, and when a ref dies

A ticket nobody is working lives only on its ref, so an untouched backlog lives
only on the remote. Every participant's clone holds the refs it has fetched, so
the board survives any one machine — but somebody cloning for the first time has
no refs at all. For them there is a branch:

```
jaira/board            parentless, never merged, one commit per change
└── board/<id>.md      the same ticket files, at a path of their own
```

It is built with git plumbing and never checked out, so a run cannot disturb
whatever you are in the middle of, and it is rebuilt from the current set of
refs each time — so a ticket that has gone is simply not in the next snapshot
and stays readable in the previous ones. `git log jaira/board` is the board's
history and `git diff` between two snapshots says what moved.

```bash
jaira snapshot                # normally nobody runs this
```

It happens by itself, in a detached background process, when the last snapshot
is more than three days old — never on the command path, so nothing you type
waits for it. Three days is not thrift: the working state is always on the refs
and every clone has them, so this is the backup for the slow cases only. The
files live under `board/`, not `.jaira/tickets/`, because at the same path the
first accidental merge of this branch would collide with every working ticket at
once.

**A ref is removed only once its ticket has arrived somewhere everybody can
see.** Filing a ticket away — `jaira logbook`, `jaira archive` — writes its
final state to the ref and leaves it standing. At that moment the ticket file is
only in your branch, and taking the shared copy down too would hide the ticket
from everybody for as long as a review takes; somebody would notice the same
problem and write it down a second time.

The ref goes in the snapshot run, immediately after the write, for tickets that
are filed away in a landing branch. That order is the point: at the moment of
deletion the ticket is in the snapshot *and* in the branch it landed in, so
there is nothing left to lose.

```json
{
  "landing-branches": ["main", "develop", "release/*"],
  "fetch-every": "10m",
  "snapshot-every": "72h",
  "landing-grace": "72h"
}
```

The three intervals are durations, so the same field says `3s` for a screen
recording and `72h` for a backup. An unreadable one falls back to the default
rather than refusing to open the board.

A list rather than one "main branch", because there is no answer to what the
important branch is called. With nothing configured, the remote's own HEAD is
used; if even that cannot be resolved, **nothing is ever removed** — a ref left
standing costs nothing, one removed by mistake takes away exactly the visibility
this is for.

A branch that never gets merged would otherwise keep its ref for ever, so
`jaira fetch` and `jaira validate` name any ticket that was finished here and
has not arrived after three days. `jaira snapshot --drop <id>` is the way out, and
it is deliberately a person's decision.

## Concurrency

Two people moving the same ticket both rewrite the same `status:` line. Line-based
merging calls that a conflict, on the single most common operation the whole system
performs.

So `jaira init` registers a **field-aware merge driver** for the clone:

| Field | Resolution |
|---|---|
| `status` | whichever lane is further along; never revert progress |
| `blocked-by`, `commits` | union; neither side's addition is lost |
| other scalars | the more recent `updated-at` wins |
| prose (`goal`, `outcome-*`, body) | a real conflict, scoped to that field |

A conflicted ticket stays valid YAML: the contested value is parked in a
`conflict-theirs-<field>` key and listed under `merge-conflicts`, rather than the
file being filled with markers. Conflict markers would make the frontmatter
unparseable and blank the ticket on everyone's board until someone resolved it.
`jaira resolve` shows both sides and can take either.

The same merge runs when the remote refuses a ticket push because a teammate
wrote first: their version and yours are merged into your file and queued again.
A ticket with an open conflict, from this or from a git merge, is **held**: it is
not sent until `jaira resolve <id> --take-ours` or `--take-theirs` settles it. Their body is parked in
`conflict-theirs-body`.

Registration writes to `.git/config`, because git deliberately does not let a
clone configure an executable on your behalf. jaira says so when it does it rather
than acting quietly.

Known limit: merge drivers only run for merges git performs locally. A conflict
resolved through a hosting provider's web UI falls back to line-level markers.

Within one machine, concurrent CLI calls take a per-ticket lock and write
atomically, because a single write path prevents schema drift but does nothing
about two processes interleaving.

## With Claude Code

Install the skill with `jaira roles install` (it writes `jaira/SKILL.md`
beside the roles) and Claude will use the CLI directly. Optionally install `hooks/sync-tasks.sh` as a `PostToolUse` hook on the
task tools to mirror Claude's task list into the backlog.

Mirrored tickets land in the backlog behind the gate. Lane movement is
deliberately *not* mirrored: letting an external status push a ticket into the
pipeline would route around the gate that makes the pipeline worth having.

The sync is idempotent. A task already mapped to a ticket updates it rather than
creating a second one, and an unchanged list writes nothing, so a
board→tasks→board round trip settles instead of oscillating.

`jaira hook print` emits a second, unrelated hook — unrelated to
`jaira hook example` above as well, which prints a script jaira calls, where
this one prints settings Claude Code reads: a `Stop` hook that refuses to end a
session while an agentic lane still holds work. A lane's prompt already
says where a ticket goes next, and `jaira move` now names the command that works
the lane it landed in — but both are advice a model can drop, and the hook is
the environment refusing. It fails open (no board, no jaira on `PATH`, a stop it
has already blocked once) so it cannot trap you in a session.

### Roles: a teamlead, a dispatcher, and the workers

`jaira roles install --global` (or `--project`, so the roles arrive with a
clone) writes the agent prompts that drive a board into your skills directory.
`--agent copilot` writes them where GitHub Copilot reads skills —
`.github/skills` or `~/.copilot/skills` — instead of Claude Code's; see
[docs/AGENTS.md](docs/AGENTS.md).
They are compiled into the binary, so they match the version you run. After an
upgrade, `jaira update --roles` brings them up to date wherever they are
already installed, and `jaira self upgrade` runs it for you. Running
`roles install` again does the same for one directory. Neither needs `--force`
for a file that is an older version jaira shipped; a prompt you have edited is
left alone and reported, and `--force` replaces it too.

| Skill | What it does |
|---|---|
| `jaira` | Teaches the agent the CLI. Not a role, but `roles install` writes it beside them as `jaira/SKILL.md`. |
| `/jaira-teamlead` | Plans with you and starts one worker per ticket (a dispatcher with `"dispatch": "lanes"`). Writes no code. |
| `/jaira-dispatcher <id>` | Carries one ticket lane by lane to the next lane a person owns, one worker per lane. A teamlead starts it only with `"dispatch": "lanes"`. |
| `/jaira-worker <id>` | The default: carries the ticket through every lane itself, and only a lane marked `context: fresh` gets a new agent. |
| `/jaira-role-lane <id> <lane>` | Works exactly one lane, then stops. |
| `/jaira-role-brainstorm <idea>` | Turns an idea into tickets, or says it is not one. |
| `/jaira-role-research <question>` | Finds the facts out first, each with its source and confidence. |
| `/jaira-role-tester [id]` | Runs the tests and reports what fails. Fixes nothing. |
| `/jaira-role-acceptance <id>...` | Builds the acceptance page and reads your marks back. |
| `/jaira-role-signoff [id]...` | Puts each ticket in signoff to you as a status line, a sorted table of its notes and one recommendation, with the accept and give-back lines ready. Changes nothing. |
| `/jaira-role-pr <id>` | Pushes the branch, opens the pull request when you typed it, answers review comments. Never merges. |
| `/jaira-role-logbook-summary [period]` | Writes a report for a project lead, with hours. |

Which route fits which task, every role and the acceptance page, as a
walk-through in German: **[docs/how-to-work-with-jaira.html](docs/how-to-work-with-jaira.html)**
(open it in a browser; GitHub shows the source).

- `/jaira-dispatcher <id>` carries one ticket lane by lane, handing every lane
  to a fresh worker and stopping at a lane a person owns. It needs no teamlead:
  start it yourself for a single ticket. Under Herdr each worker gets a tab of
  its own, which `scripts/run-lane.sh` closes once the worker has finished and
  the ticket has left its lane.
- `/jaira-worker <id>` is the same job done by one agent: it works every lane
  itself and hands only a lane marked `context: fresh` in its lane file — on a
  board where no lane says, the last agentic lane before the first lane a person
  owns, or before the terminal lane where no person owns one; `review` on the
  shipped board — to a new agent in a tab of its own.
  It is the default: a teamlead starts it instead of the dispatcher unless
  `~/.jaira/settings.json` says `"dispatch": "lanes"`, or the board's settings
  screen (`S`, "Agents per ticket") is switched to lanes. `jaira roles list`
  says which is set.
- `/jaira-teamlead` is for several tickets at once: it decides the order, says
  what is not worth doing, and starts one worker per ticket.
- `/jaira-role-acceptance <id>...` turns the tickets waiting for you into one
  page to accept them on: the tests already run, setup written once per block,
  and one scenario per block whose steps name the tickets they prove. You mark
  each step ok or no; a ticket whose steps are all ok is accepted. Reading it
  back, the role works out every "no" itself — back into the same ticket, a new
  bug, or a wrong step — and publishes a fixed record of the acceptance. A
  dispatcher or teamlead hands tickets on to it when they reach a human lane.
- `/jaira-role-logbook-summary [period]` writes what a project lead wants to
  know about a period — what is finished, what is under way, hours estimated
  from commit times — as one page without code, every text ready to copy. A
  `.jaira/summary.md` (or `~/.jaira/summary.md`) says in your own words what
  your reader's system needs: its markup, a comment per day, hours split by
  customer.
- Herdr is not needed. `jaira worker start <id>` starts the worker of a ticket
  in a Herdr tab where there is one, else as a background session of Claude Code
  (`claude --bg`), with the same worktree, branch, model and parent.
  `jaira worker` lists them with their state, `jaira worker logs <id>` shows the
  last lines, `jaira worker stop <id>` ends one, and only one jaira started.
  Trusting a folder and answering a permission dialog stay yours: jaira says
  that one waits, and `claude attach <id>` opens it.
- A teamlead can run single workers on another machine that Herdr reaches
  (`hc machine ls`), so heavy tests stay off your computer and work goes on
  while it is off. Nothing leaves your computer until you allow it in
  `~/.jaira/settings.json`: the machine, how many workers may run there at
  once, and for each project — the folder name of its main checkout here — the
  clone there:

  ```json
  "server": {
    "machine": "build",
    "max-workers": 2,
    "projects": { "shop": "~/projects/shop" }
  }
  ```

  The machine needs git, flock, hc, Claude Code, jaira with
  `jaira roles install --global`, and a clone it can push from; a start names
  everything that is missing and installs nothing. The worker's questions
  reach the teamlead over the ticket, and `reap.sh` clears away there too,
  which needs `gh` or `glab` logged in there. Answering 'Trust this folder?'
  and choosing the permission mode there stay with you. The tab, and the tabs
  the worker opens itself, carry the label `herdr.space` of the tab the
  teamlead runs in, by which the Herdr App shows them; started outside the
  app, they are found with `hc attach <machine>/<terminal>` only. The
  clone there is recognised by its remotes, over https or ssh alike. The
  cockpit's Give back hands such a ticket to its worker there, or starts a new
  one there; while the machine does not answer, the ticket stays where it is.
- Without ssh and without Herdr on both ends, two computers of yours can do the
  same over the board's remote. On the one that is to run the workers, confirm
  the other's key, allow it, and leave the listener running:

  ```
  jaira people trust --own <you> <fingerprint> # on both, for the other's key
  jaira worker allow <fingerprint>           # on the server, for the laptop
  jaira worker listen                        # on the server, stays open
  ```

  Then, on the laptop, `jaira worker start <id> --on <server>` starts the ticket
  as you see it, and its question and its end arrive in `jaira inbox`.
  `jaira worker answer <id> <text> --on <server>` answers it. Only starting,
  stopping, asking for the state and answering exist, and nothing you write is
  run there. Allowing a computer lets whoever holds it run an agent on the other
  one: allow only your own, and `jaira worker allow --rm <fingerprint>` when one
  is lost.
  `jaira worker overview` shows the workers of all your projects on all your
  computers, those that wait for you first; so does the Workers tab of the
  Overview in `jaira web`, on a phone too.
- Several teamleads, one per project, can share a computer without agreeing
  on anything. `"max-workers": 3` in `~/.jaira/settings.json` lets at most three
  tickets have an agent open at once, over all repositories; the next start is
  refused and names who holds the places. Without it there is no limit. And
  `jaira queue run --as <kind> <command>` runs a heavy command - a test suite, a
  build, a video - once the computer has the cores and the memory that kind took
  before; small runs, without `--as`, go past it, until it has waited for five
  minutes and fits beside the heavy ones that run. `jaira queue` shows who runs,
  who waits and why. While less than an eighth of the memory is free neither a
  worker nor a run starts; on Linux a run has a memory limit, and when the memory
  is full all the same, the system ends a run before a session.
- Every question either of them puts to you comes as a choice of two to four
  options, the recommended one first, rather than a paragraph to answer.
- `jaira roles list` shows the roles the binary you run carries.

A question goes up the chain and only the top asks you. A worker never asks:
it writes the question onto the ticket and stops. Its dispatcher passes it to
the teamlead that started it, the teamlead asks you, and your answer goes back
down as a note the next worker reads:

<img src="docs/img/demo-chain.gif" alt="A brainstorm worker stops on a question; it travels worker → dispatcher → teamlead → person, and the answer travels back until the ticket reaches todo" width="100%">

### The cockpit: a Claude Code mod for the session you work from

`jaira roles install` also writes `jaira-cockpit`, a Claude Code mod, beside the
roles. Claude Code loads it by itself from the next session on — from
`~/.claude/skills` with `--global`, from the project's `.claude/skills` with
`--project` once you have trusted the workspace. Without that install nothing
changes for anybody.

- A worker's interim report ("testing done, waiting: bug hunt") is held back:
  it starts no turn of the model. The frame counts it under `Held back:`, a
  press on the ticket shows it. Questions, `needs you:`, failures, status lines
  and anything the mod is not sure about still reach the chat.
- `"message-filter": "haiku"` in `~/.jaira/settings.json` lets the newest Haiku
  read the messages the rules are not sure about, one small request each (under
  3000 tokens, billed to your Claude account). Only its plain "file it" holds a
  message back; unsure, an error, no network, no answer within ten seconds or a
  message over 2000 bytes lets it through. `Held back:` counts what a rule and
  what Haiku held, and `/cockpit report <id>` names the model. Off by default;
  any other value, or taking the line out, switches it off at once.
- Of what reaches the chat, short reports arrive whole; a long one is marked
  as shortened and keeps its first line, its questions and options, and where
  the work stands. `/cockpit report <id>` shows held and shortened ones
  whole, on the Overview's Reports tab.
- A report is filed under the ticket in its status line, else under the ticket
  its sender works on, where that is a ticket of this board, else under the
  ticket it names most.
- A worker whose tab is not working and whose ticket had no news for 20 minutes
  is reported to the chat once, in the ticket's parent session where that runs.
- The ticket goes before the wording: where it has a question set, or sits in a
  lane a person owns, a message about it is never held back and starts with
  `question:` or `needs you:`. A question nobody told the chat of within about
  two minutes is told by the cockpit, once.
- **Accept** and **Give back** start a turn only where that leaves the chat
  something to do: another ticket can start now, a step after done is open, or
  something went wrong (no worker started, no pull request opened). The rest is
  kept at the ticket and comes with the next message as one short line,
  `Meanwhile, nothing for you to do: accepted K7P2QX, signoff -> done`.
- Everything the mod shows sits in one frame above the prompt, titled
  `jaira-cockpit`; its head line counts the workers and reviews at work (their
  Herdr tabs, or this session's subagents) and the tickets waiting for you,
  and shows the five-hour and seven-day windows used (off a subscription, what
  the session cost). The mod keeps no status line of its own.
- The frame lists the tickets waiting in a lane a person owns that are yours
  (their assignee is a name `jaira whoami` gives you) or nobody's, with
  **Accept** (moves it to its next lane in the ticket's own worktree, and is
  refused while an item of the definition of done is open; where an agent
  works that lane, the ticket's worker is told to go on, or a new one starts,
  by the rule Give back follows) and **Give back** (asks in a pane of its own
  what is missing, notes it, moves it to in-progress and hands it to the
  worker that carried it while that is still cheaper, else to a new one).
  On a ticket you gave back before, the Acceptance pane says for each point
  whether the new review calls it fixed, staying (and why) or unclear, marks
  the notes that are new, and folds limits you accepted before into one line.
  Three show at first; **+N more** opens the rest with their buttons, **show
  fewer** closes them. When a button fails, the error opens whole in a pane of
  its own.
- The **Overview** button opens a board view with In work, Queue and Put back
  sections. In a repository with several boards it holds the tickets of all of
  them, each off the default board with its board behind the lane, and names a
  board it could not read. Above them stand the open pull requests (`jaira pr --all`), read
  when the pane opens and every five minutes while it stays open: waiting for a
  person, CI red or open threads, CI running. The number is a link to the pull
  request. A worker's report that only says a pull request is open and waits for
  its review and merge is held back. Its Log tab filters by person, each person in their own colour,
  by lane and by kind (created or put back).
  Your teammates' tickets sit in one line on top of its Queue tab (`2 waiting
  for Berk, Carla`) that opens to show them, with **Discuss** only.
- The Overview's **Reports** tab, with the number of new ones on it, holds the
  workers' reports, held back or shortened ones too: a list of the tickets that
  have some, one ticket's, or all of them, newest first; those nobody had read
  are marked `new`.
  **+n older** goes on to the older ones, **Newest** back.
  **Translate** shows them in the `language` set in `~/.jaira/settings.json`
  (none set: no button). It asks Haiku only when pressed, once per report.
- A verdict with a reservation gets **Explain**, an open question **Discuss**:
  each opens a Herdr tab of its own. The Explain chat writes its explanation
  onto the ticket and the frame offers it as **Read explanation**. The Discuss
  chat writes the decision onto the ticket, moves the ticket back itself when
  that is the decision (it accepts only on your explicit yes), sends your
  session one line, and the frame offers **Read decision**. Each tab closes
  once its note is there.
- The explanation pane shows a finding with numbered options; pick one with the
  arrow keys and Enter, and the pick lands on the ticket as a `decision:` note.
- When jaira's hourly release check knows a newer jaira than the one on
  `PATH`, the frame says so with **Update** and **Dismiss**. Update runs
  `jaira self upgrade --check` and `jaira update --roles --lanes --dry-run`
  and shows what they report in a pane; only **Update to <version>** there
  replaces the binary (`jaira self upgrade`) and brings this repository's
  skills and lane files up to date (`jaira update --roles --lanes`). Dismiss
  hides the notice for exactly that version; the next release shows it again.
- The frame's last line shows the context size and how long the prompt cache
  stays warm, `/compact advised` and a cold cache in the warning colour; a
  prompt of yours onto a cold cache with a large context is held with a
  choice: send, compact first, start over, cancel. The dollars it names are the
  list price of the model that runs, for a cache that lives as long as Claude
  Code says; for a model the cockpit does not know they are counted at $5 per
  million input tokens, and it says so. The plugin option `usdPerMTok` puts your
  own input price before both.
- About 10 minutes before the prompt cache runs out the teamlead's session gets
  one short look at the board, which keeps the cache warm: only while a ticket
  that names it as `parent session` is worked on or waits with a question,
  only where Claude Code says the cache lives an hour (as on a subscription)
  and is still warm, and at most three times in a row with nothing else in
  between. The plugin option `cacheWakes` changes the three; 0 turns it off.
- After each of your turns a cheap model files it under a conversation
  thread; `/cockpit threads` shows which became a ticket, which wait for your
  answer and which were left lying.
- `q` opens **Waiting for you**: the open questions of the project, whichever
  session asked them. One written as a `needs you: <TICKET> | <question>`
  block with numbered options, or asked with `AskUserQuestion`, stands there
  word for word, copied without a model. Your answer is noted on the ticket as
  `answer:`, and every question with its answer is kept on this machine under
  `~/.jaira/questions/`. The board lists them too, in Comms (`i`), and an
  answer given there goes the same way.
- Away or on the phone: switch it in the Overview or with `/cockpit
  away|phone|back [all]`, as `jaira away` does. Every session hears it with each
  message until you write in the project again, and then gets a short summary of
  what happened to tell you. After 45 minutes without a word from you the frame
  offers it; it never sets it by itself.
- `/cockpit ticket <id>` opens the same tab on a ticket: its reports and what its
  agents used (`~/.jaira/metrics.csv`, one row per session, in the columns of
  `scripts/lane-eval/metrics.sh`).
- In a session that carries a ticket — the worker, lane or dispatcher a
  `spawn.sh` tab starts — the mod only writes the session's record and
  metrics: messages to it arrive as written, with one line beside them while you
  are away or on the phone, and it has no frame, threads or cache guard.

Every text is in English, whatever Claude Code's `language` setting. In a project without a board, or without `jaira` on `PATH`, the
board parts stay out of sight and the rest works as usual — so the mod is
useful without jaira too. Install it on its own, without jaira, by typing at a
Claude Code prompt:

```
/plugin install jaira-cockpit --marketplace BeMuCa/jaira
```

Answer `y` to add the marketplace, then pick a scope.

Installed this way the mod runs beside whatever `jaira` is on `PATH`, and it
needs jaira 0.3.7 or later: Give back moves a ticket out of a person's lane
without `--force`, which older builds refuse. With an older jaira the cockpit
says so once, with both versions, when it finds the board.

## Working with an agent

The whole integration surface is: run a command, read the JSON, branch on the
exit code. Nothing is specific to one tool: Claude Code, Codex, Aider, a local
model behind Ollama, or a shell script all drive it the same way.

```bash
jaira next --json                              # what should I work on?
jaira show <id> --for-lane in-progress --json  # the prompt and bounded input
jaira dod <id> 2 --doing --plan                # say where you are
jaira note <id> "the exporter buffers everything in writeAll()"
jaira move <id> --to review --what ... --why ... --resolves ... --commits "$(git rev-parse HEAD)"
```

Starting a session, `jaira resume --json` returns everything left mid-flight with
the notes written against it. A session that died to a usage limit leaves
nothing behind except what was written down.

Two things an agent deliberately cannot do: leave the human review lane, and close a
ticket whose definition of done is unmet. See **[docs/AGENTS.md](docs/AGENTS.md)**.

## Reviewing finished work

A ticket in human review opens to the four questions the decision actually needs
(what was wrong, what was done, why, and whether it holds), with the implementer's
account and the reviewer's verdict kept apart, because when they disagree that is
the most useful thing on the screen:

<img src="docs/img/signoff.png" alt="The human review view" width="100%">

Accepting it moves the ticket to done. It leaves the board once you push the
work, in that order: `jaira logbook <id>` files it under the day you finished
it, with its commits stamped, and doing that before the push would hand a
teammate a board that has forgotten the ticket while the code it describes has
not arrived. `jaira archive <id>` is for a ticket that is *not* being worked —
abandoned, duplicate, obsolete — and works from any lane. Nothing is deleted,
`jaira restore` puts either back, and a follow-up keeps its link to a logged
predecessor. The board keeps showing what you filed at the foot of the
terminal lane for `logbook-days` days (28 by default; see **Keys**).
`jaira logbook` with no argument lists what left the board in the same window
and says how many older entries it left out; `--since 10d` picks another window
and `--since 0` lists everything.

A ticket sent back to an earlier lane gets a `round:` field that starts at 2 and
grows by one with every send-back (parking in blocked does not count);
`review-round:` records which round each review verdict judged.

## Commands

```
jaira                      open the home screen: your boards, and what each needs
jaira board                open the board here directly
jaira web                  the board in the browser, every repository: Board, Epics (sort tickets into epics), Roadmap, Logbook, Messages, Release notes, Settings; /waiting: what waits for you
jaira web --install-service    keep the board running in the background from every login (--uninstall-service removes it)
jaira web device add       let a phone or a computer decide on /waiting (Face ID, Windows Hello, a security key) in every project; ls and rm list and remove phones
jaira worker               the agents jaira started here and how each is doing; start <id>, logs <id>, stop <id> - in a Herdr tab, or as a background session of Claude Code
jaira queue                which heavy commands run on this machine, what they take and who waits; queue run --as <kind> <command> joins the line
jaira pr [<branch>]        where the branch's pull request stands (threads, CI, reviews); --watch follows it line by line
jaira init                 prepare a repository
jaira update               re-apply setup after upgrading
jaira self upgrade         replace the jaira binary with the latest release
jaira create <title>       create a ticket
jaira list                 list tickets
jaira show <id>            show one ticket
jaira links <id>           every ticket connected to this one, wherever it lives now
jaira set <id> k=v...      set fields
jaira tags                 the tags this board uses; read it before you tag anything
jaira boards               the boards of this repository and what each is for; read it before you create
jaira boards create <name> add a board: --description (required), --type from 'jaira boards types'
jaira tag <id> <name>...   add tags to a ticket
jaira milestone ls         the board's milestones; read it before you create one
jaira milestone <cmd>      create, add, rm, set (--after: the Milestone Roadmap), rename (the name only), assign <name> <person> (every open ticket to one person)
jaira epic ls              the features this board is built of, done X of Y; --unassigned the rest
jaira epic <cmd>           create, add, rm, show — an epic lives on its own ref, not in a file
jaira road ls              the roadmap swimlanes and the milestones each lists
jaira road <cmd>           create, add, rm, set — a road is a swimlane, kept on its own ref
jaira dod <id> <n>         mark a checklist item --doing / --done / --todo / --superseded
jaira hunt <id>            what a bug hunter reads next: files and commits of the change, not the ticket
jaira note <id> <text>     record what you worked out, so a later session can pick it up
jaira receipt <id> <result> record that a receipt-required lane's side effect happened, once per round
jaira validate             check every ticket on the board for damage
jaira logbook <id>         file a finished ticket under today, commits stamped
jaira logbook <milestone>  file a milestone once every ticket in it is finished
jaira logbook              list what left the board in the last logbook-days (--since)
jaira archive <id>         take a ticket that is not being worked off the board
jaira reject <id> --why .. say why a ticket will not be done, and archive it (a person's call)
jaira restore <file>       put an archived or logged ticket, or a filed milestone, back
jaira delete <id>          remove a ticket's file for good (type the handle back)
jaira move <id> --to ...   move lanes, applying the gates
jaira next                 the next actionable ticket
jaira resume               work left in progress, with everything recorded about it
jaira away [phone]         say you are not at the computer, so nobody writes you reports
jaira back                 you are again: what happened meanwhile, once
jaira journal              what happened in this project, and a summary of where it stands
jaira fetch                fetch the tickets travelling on their own git refs
jaira pull <id>            take a ticket over and put it on your disk
jaira export <id>          stage a copy of the ticket for the next commit
jaira release <id>         hand a ticket back so somebody else can take it
jaira snapshot             write the board's backup branch and clear landed refs
jaira claim <id>           take a 30-minute lease on a ticket
jaira lanes                installed lanes
jaira checkpoint           record what this session is doing
jaira sessions             sessions working this tree
jaira sync-tasks           mirror an agent task list into the backlog
jaira tasks                emit the board as a task list
jaira resolve <id>         show the fields a merge could not resolve; --take-ours or --take-theirs settles
jaira projects             boards you have opened
jaira projects add <path>  register a board (--scan searches two levels down)
jaira whoami               the identity jaira acts as, and the state of this board; --set <name> chooses your name on this computer
jaira people               who is who: each person's jaira name and the names that mean them (alias, rename), and their message keys (trust)
jaira inbox                what was handed to you (tickets assigned or taken over, messages) and what the board asks of you; the board's i key shows it as Comms; --ack <key|id> or --all clears it
jaira msg <person|id> <text>  an encrypted, signed message to a person, or to the assignee of a ticket (needs the remote)
jaira messages [<word>...]  search this computer's copy of your messages; --with <person>, --rm <key>
jaira handover <id> <person> [--message <text>]  hand a ticket and its branch to a person, with an optional note; the branch is pushed first, so a failed push changes nothing
jaira take <id>               make yourself the assignee of a ticket, whoever holds it now; the previous holder sees it on their next fetch
jaira share                publish the board (--undo to make it private)
jaira roles install        write the teamlead, dispatcher and worker prompts as skills, and the cockpit mod (--agent copilot for Copilot)
jaira hook print           print a Claude Code Stop-hook snippet that refuses to end a session with agentic lanes unworked
jaira json get <path>      print one field of the JSON on stdin, for shell scripts that cannot count on jq or python3
jaira completion <shell>   print the completion script for bash, fish, powershell or zsh
jaira help <command>       the full help of one command, the same as <command> --help
```

On a ticket branch (e.g. `feat/f914qh`), `jaira create` sets `--follows` to that
ticket by itself and says so; `--follows none` makes the new ticket unrelated.
Tag colours live once per board in the hand-editable `.jaira/tags` file, one
`name: <ansi256>` line per tag; jaira adds a line only for a tag name it has not
seen yet.

Full reference: **[docs/COMMANDS.md](docs/COMMANDS.md)**.

Every read command takes `--json`. Exit codes are a stable contract:

| Code | Meaning |
|---|---|
| 0 | success |
| 1 | unexpected error |
| 2 | usage error |
| 3 | a gate refused the operation |
| 4 | unresolved dependencies |
| 5 | no such ticket, or an ambiguous id |

Under `--json`, refusals are structured on stderr with a `field` naming what to
supply, so an agent can fix and retry without parsing prose.

## Keys

```
← →       lane            enter   open ticket      n   new ticket
j k ↓ ↑   card            /       filter (key:value narrows to one field;
                                  spaces combine, a comma means or)
g G       first / last    m       move ticket      ?   help
v         compact view    x       archive          r   reload
z         hide empty lanes        q   quit
u         only some people's tickets (space ticks, enter applies)
i         Comms: what was handed to you and the chat with everybody active in the repository, counted in the head until the selection is on them, a chat's question until it is answered (enter opens it or answers a chat's question, x deletes it, ↑ ↓ move)
M         only some milestones' tickets (space ticks, enter applies)
l         every ticket linked to the selected one (l or esc closes it)
L         Milestone Roadmap: bubbles filled by done/total, arrows for what comes after what
S         settings: lanes, the default board, days of logbook shown, folding empty lanes

Compact view (v): the whole flow as steps with arrows, agents counted per step,
an arrow lit when work just moved. ad/←→ pick a step, enter opens it full width,
1-9 switch project, q/esc leave it as q leaves the board.

In an opened step: jk ticket, gG first/last, hl next/previous lane (stays in
this view), enter open ticket, q/esc/v back to the compact view.

In an open ticket:
e   edit fields (enter newline, ctrl+s save)     a   accept (at a checkpoint)
E   edit body and checklists in $EDITOR          f   follow-up from the review
y   copy the full ticket id                      n   follow-up beside this one
b   open the ticket this one is blocked by       m   move it
X   delete its file (type the handle back)       tab other pane, in the split
jk  next / previous ticket                       l   every ticket linked to it
↓↑ scroll (ctrl+d/u pages) a ticket taller than the terminal

On the Milestone Roadmap (L):
←↑↓→  nearest bubble or [+]       enter  open a bubble; on a [+]: n new, c connect
e     name, goal, predecessors     c      next colour
x     take it off the roadmap     L esc  back to the board
↑ on a top, then enter: name its swimlane's road (the header above it)
In an open milestone: ↑↓ ticket, enter opens it, b the board filtered to it, esc back.

On the board list (p, and the launcher):
x   remove a board — choose what goes, the cursor starts on No
```

`q` goes one page back, on every page, to the same place `esc` goes. The board
is the top page: there `q` goes back to the launcher, or quits jaira when it
was started without one (`jaira board`), and `esc` clears the filter. The
compact view is the board seen another way, so `q` and `esc` both leave it the
way `q` leaves the board. In a text field `q` is a letter, and `esc` is the way
back.

Every screen is clamped to the terminal: a line wider than the window is cut
rather than wrapped, because a wrapped line pushes everything under it down and
shoves a footer off the bottom. Screens with more to say than fits — the help,
an open ticket — scroll with `↓↑`.

Writing a follow-up (`n`): the screen splits, the ticket it follows stays on the
left, and the new one is written on the right, so the reason for it is still
visible while you write it. It is a draft until `ctrl+s` writes it into the
backlog with `follows` pointing back; `esc` discards it and the board never saw
it. `n` again chains from the ticket just written, which slides left. While you
type, `tab` belongs to the editor's fields, so `shift+↓↑` scrolls the ticket on
the left; once saved, `tab` moves between the two panes. Below 80 columns or 20
rows there is no split and the follow-up takes the screen.

### What a card can say

Every state is a glyph plus a word, never colour alone, so the board reads the
same to anyone. `?` lists them with the same styling the cards use.

| | |
|---|---|
| `○ spec` | not specified enough to leave the backlog |
| `■ blocked` | waiting on a ticket that is not done |
| `▲ asks` | a question is waiting for a person to answer |
| `◆ sign off` | finished work waiting for a person to accept it |
| `◇ unworked` | its lane has not produced what it declares yet |
| `✎ name` | somebody else wrote this ticket last |
| `Plan 2/5` `DoD 2/5` | checklist progress; `[-]` superseded counts as settled |
| `✓ 3` | commits recorded on the ticket |
| `sonnet` | the model that last ran a lane on it |
| `@name` | who owns the outcome |
| `⎙ filed 4 Oct` | in the logbook, filed that day — see below |

The terminal lane ends with what went into the logbook in the last 28 days,
newest first, below the tickets still waiting to be filed and filled in teal
rather than grey. Those cards are read-only: `enter` opens one, and `m`, `x`, `R`,
`e`, `E` and `X` answer with the `jaira restore` line that brings it back. How
many days is `"logbook-days"` in `~/.jaira/settings.json`, editable on the
settings screen (`S`); `0` takes them off the board. The same number is the
window `jaira logbook` lists without `--since`.

Every lane without tickets is a thin strip of its own. With
`"fold-empty-lanes": true` in `~/.jaira/settings.json`, or "Fold empty lanes" on
the settings screen (`S`), neighbouring ones share one strip: on top how many
they are (`x3`), below it their names, or their initials where the height is
short. `z` still widens every lane.

`✎` comes from `updated-by`, written on every change. It marks somebody else's
change, never your own, and "you" means any name you go by — the alias list, not
one string.

A move the gates refuse says why and offers `f` to override, then asks once more
before it writes. That is the same override the CLI spells `--force`: it is
reported in the output, not recorded on the ticket, and it covers any refusal
rather than only ownership.

## What this deliberately is not

`paca`, Jira, and Linear already exist. jaira is smaller on purpose, and the
following are excluded with reasons rather than left as future work:

| Not built | Why |
|---|---|
| Sprints, custom fields, roles, saved views, dashboards | Full-PM-tool features. The project fails by growing. |
| Server, accounts, authentication | Git is the sync layer. Repository access already *is* the permission model. |
| Web UI, VS Code extension | Sharing is solved by git. Splitting across UI surfaces is the bloat trap. |
| Branch per ticket | Too heavy for small tasks; breaks down under parallel agents. |
| Board-spawned background agents | Orchestration stays in your session. Process lifecycle is a large surface for little gain. |
| Multi-type dependency graphs | A flat `blocked-by` covers the actual need. |
| A CRDT ticket engine | Solves conflicts completely, but abandons hand-editable plain files: a worse trade than tolerating rare prose conflicts. |
| Jira / YouTrack sync | Deferred. The `external:` block reserves room so no migration is needed. |

Worth knowing honestly: file-based issue trackers have a poor track record.
ticgit, Bugs Everywhere and others are dead or niche, and Fossil explicitly
rejected mutable working-tree ticket files for exactly the merge-conflict reason
above. jaira's bet is that a field-aware merge driver plus a deliberately small
surface makes the plain-file approach work where those attempts did not. That bet
is not yet proven by adoption.

## The recordings

The question chain under the roles is a live recording of three real Claude
sessions and is not re-shot by a script. The other three GIFs are recorded
from scripts in `scripts/`, not captured by hand, so they can be re-shot when
the behaviour changes instead of quietly
describing an older version:

```bash
CGO_ENABLED=0 go build -o /tmp/jaira-static ./cmd/jaira
vhs scripts/demo-split.tape        # the handover
vhs scripts/demo-machines.tape     # two machines, one remote
vhs scripts/demo-board.tape        # the board updating itself
```

Needs `vhs`, `ttyd`, `ffmpeg`, `tmux` and `docker`. **Use vhs v0.11.0**: v0.12.0
runs the tape, prints "Creating …", exits 0 and writes no file at all
([charmbracelet/vhs#787](https://github.com/charmbracelet/vhs/issues/787)).

Both sides of every recording are containers with hostnames of their own, so
"another machine" is something you can check on screen with `hostname` rather
than a label. `scripts/demo-machines-start.sh` builds that: a bare repository
plus two clones, each with its own branches, sharing nothing else. It runs tmux
on a socket of its own — a recording must never be able to reach the panes
somebody is working in.

To see the same behaviour without recording anything, `scripts/try-everything.sh`
walks seventeen checks through a sandbox and prints what to expect at each one.

## Development

```bash
go test ./...
go build ./cmd/jaira
```

Windows is a shipped platform — `.goreleaser.yaml` builds a binary for it — but
the `windows-latest` CI job takes eight minutes and only tells you afterwards.
Two commands run before you push catch what has actually broken there, from
whatever machine you are on:

```bash
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=windows GOARCH=amd64 go build ./cmd/jaira
```

`go vet` covers the test files too, which is where most of the Windows failures
have been. What breaks at run time rather than at compile time is caught by
`internal/wintrap`, which `go test ./...` already runs: it reads the source for
the five patterns this repository has broken on before — `t.Setenv("HOME")` with
no `USERPROFILE` beside it, a `//go:embed` target with no `eol=lf` line in
`.gitattributes`, a permission claim with no `runtime.GOOS` branch, an expected
binary name with no `.exe`, and a path glued together with a literal `/`. Each
finding names the remedy, not only the site. A site that only looks like one of
them — a URL, a git refname, an `io/fs` path — is marked `//wintrap:ok` with the
reason, so the exemption stays visible in the diff instead of the rule quietly
getting weaker.

**Nothing lands on `master` directly.** A change is made on a branch of its own,
the ticket rides in the same commits as the code, and the branch arrives through
a pull request — which is what makes the diff readable: the change and what it
was for in one place. It rides with the code and never alone: a lane that
changed no code — critique, testing, review — commits nothing at all: the next
commit that carries code takes the ticket along — or, when none follows, the
commit that files it away with `jaira logbook` — so the branch shows the
work rather than one entry per lane that passed over it.

The pull request belongs to the maintainer from the moment it exists. An agent
pushes its branch and stops there: it does not open the pull request, does not
merge one, and does not approve one. Opening it is the maintainer's call, given
as an instruction — so whoever wrote the change is never whoever decides it
arrives. This repository's board has no `.jaira/pr`; a board
that commits one saying `agent` lets jaira-role-pr open the pull request once
`jaira roles pr-gate` finds every ticket on the branch in done, or in signoff
where `.jaira/pr-when` says so — merging and approving stay the maintainer's
there too.

Layering is enforced by the module graph: `core/` imports nothing from `cmd/` or
`internal/`. The CLI and the TUI are peers over the same core, which is the only
reason "both interfaces enforce the same rules" is true rather than aspirational.

## Licence

jaira is [MIT licensed](LICENSE). The libraries inside the binary and the web
board keep their own licences; [THIRD_PARTY_NOTICES](THIRD_PARTY_NOTICES) has
their texts and is part of every release archive. After changing a dependency,
run `npm ci` in `core/web/ui`, then `node scripts/third-party-notices.mjs --write`.
