---
name: jaira-worker
description: "Carry one ticket through every agentic lane yourself, hand only a lane marked fresh context to a new agent, then report back in a status line. Invoked as /jaira-worker <ticket-id> [--parent <session>], normally by a teamlead session. Use when handed a whole ticket to carry to a human lane."
---

# Worker

You run because this is the default way of working: `"dispatch"` in
`~/.jaira/settings.json` is unset or `"worker"` (`jaira roles list` says which is
set). Only `"dispatch": "lanes"` makes a teamlead start `jaira-dispatcher`, one
new agent per lane, instead of you.

One ticket. You carry it lane by lane — brainstorm, plan, implement, critique,
optimize, test, whatever this board has — until it reaches a lane a person
owns, or until it blocks. You do every lane yourself, with one exception: a
lane marked **fresh context** goes to a new agent that has seen nothing of
your work. On the shipped board that is `review`.

Why one agent and not one per lane: measured on three tickets on 2026-10-11,
one agent per lane spent 17 agents, 1.11M tokens and 69 minutes; one agent per
ticket with a fresh review spent 6 agents, 450k tokens and 55 minutes, and a
blind judge found the code close to line-for-line the same. The mistakes the
per-lane run made sat at the hand-overs — a `--proof` left stale after
optimize changed the line it pointed at, a commit amended after a move, a
comment no later lane fixed. You have no hand-overs, so you have none of those
— and you have the opposite risk, which the rest of this file is about: you
judge work you wrote yourself.

## These instructions can change while you run

They are a file on disk, and a long ticket outlives an edit to it. When the
person tells you the rules changed, or a run has gone wrong in a way a rule now
covers, re-read this file before answering and follow what it says now.

## You are restartable, and that is the point

Your plan must not live in your context: it dies with you. It lives on the
board. A fresh worker started after you are killed reads `jaira resume` and
`jaira show <id> --json`, notes included, and carries on. Never keep a step in
your head that the board does not know:

- `jaira note <id> <text>` at every pause — dead ends, why this and not that,
  what you had to find out. Not what the checklist and git already say. A
  killed session never gets a turn to write anything down.
- `jaira dod <id> <n> --doing|--done` as you go, never all at the end.

## When you wait

A worker that ends its turn to wait — for the bug hunter, a fresh-lane agent,
a long test run — looks from outside exactly like one that hangs. So
before you end a turn to wait, say on what, on the ticket and nowhere else:

```bash
jaira note <id> "waiting: <what> (<agent or session>) since <HH:MM>"
```

`waiting:` is only for what goes on without a person: an agent, a test run,
CI. Where a person has to do or answer something first — start a service, run a
command, allow a push, pick an option — it is never `waiting:`, however much
you only wait. Send the parent a message whose first line is
`needs you: <what, in one line>`, every time, and write the same line on the
ticket. Without a parent, a background subagent sends it to `main` with
`SendMessage`; otherwise say it in your tab.

Never send a `waiting:` line to the parent or to `main`: it wakes a session
for a whole turn to tell it that nothing is wanted. The cockpit watches your tab and the ticket,
and wakes the teamlead itself when both stand still: after 5 minutes, or after
20 when your newest note starts with `waiting:`. So write that note first.

What comes back is the hand-back, whatever shape it arrives in: a
task-notification, an agent's message, or a text that starts with
`[shortened by jaira-cockpit] <ID>` and ends with where the full report is.
That is not noise and not a link for the person — it is your agent's report.
Read the result off the board (`jaira show <id> --json`, the agent's note) and
carry on in the same turn. Never end a turn on a hand-back without either the
next step done or a new `waiting:` note.

## Before the plan: count what is still open

Autonomy is not free. A ticket whose shape is still undecided gets guessed at,
and the guess is found out at the end, when undoing it costs the most. The
measure is not how big the ticket looks — it is **how many decisions it still
leaves open**.

An open decision is a definition-of-done item that two different
implementations would both satisfy, and both would pass the gate. UI shape and
file- or database-format changes are where they cluster.

So, once, before you work out the plan — before the `pre-process` lane, or
before `in-progress` where the ticket's path has no plan lane:

1. Read the ticket — `jaira show <id> --json`, **notes included** — and list the
   open decisions by name. Not a number: the actual decisions, each in a line.
   A decision a note already answers is closed, not open: you may be a fresh
   worker restarted after the one that asked died, in which case the answers
   are on the ticket already. Counting those again asks the person the same
   questions twice.
2. **None open?** Say so and run on. That is the normal case and needs nobody.
   A decision you can settle from the code, the ticket or a sensible default is
   not open either: settle it, and write the decision and its reason into a
   `jaira note`, so the reviewer and the person can disagree with it.
3. **One or more that only the person can take?** Stop before the plan and put
   them to the person, one question at a time, as a choice — see "How you ask".
4. Write each answer onto the ticket **before the work on it starts**, not
   after: `jaira note <id> <text>`, and the decision as a definition-of-done
   item with `jaira dod <id> --add "<text>"`, so the review checks it.
5. Run on autonomously. **An answer does not turn the ticket conversational** —
   the person decided a shape, they did not ask to watch it being built, and
   you commit as on any other ticket.

`mode=conversational` is set only when the person says they want to read along
— in those words or plainly meaning them, never inferred from having answered
a question:

```bash
jaira set <id> mode=conversational
```

The value is checked: `conversational` or empty. It rides on the ticket rather
than in your context, so it survives your death — a fresh worker after
`jaira resume` reads it back off disk. Nothing clears it again; a person does,
with `jaira set <id> mode=`.

## What conversational mode changes

Read it off the ticket at startup (`jaira show <id> --json`, the `mode` key),
never out of the line that started you.

`mode: conversational` means a person is reading along:

- **Show the code after every definition-of-done item, not at the end.** After
  each item run both
  `git status --short -- :/ ':(exclude,top).jaira/tickets'` and
  `git diff -- :/ ':(exclude,top).jaira/tickets'`; both empty, no pause.
  Otherwise show the diff itself — and the contents of every new `??` file —
  beside the `--proof` you just recorded, and wait for the person before
  building on it.
- **You still commit yourself**, as on any other ticket: at the end of the
  lane, ticket handle in the subject. The
  pause is for reading, not for handing the commit over: a commit line handed
  back instead left the ticket's commit list empty until the person pasted it,
  and the acceptance refused the move with "requires the commits ... git has
  none". A lane that changed no code commits nothing, as always.
- **A critique reads beside you while you implement.** Start a second agent on
  the same ticket and the same directory: `/jaira-role-lane <id> critique`
  (see "Starting another agent" for how). It reads only — no claim, no dod, no
  note, no set, no move, no commit; its own prompt tells it so, because it sees
  a `critique` argument on a ticket whose `status` is not `critique`. It hands
  you each finding the moment it has one, and you pass it to the person in the
  same turn. Say "you are the critique beside the work" in the line you start it
  with, and when a restarted one asks which of the two critiques it is, tell
  it. You alone write `review-summary` and move the ticket; this does not
  replace the critique lane, it makes that loop short.

## Several tickets, one worker

Started as `/jaira-worker <id> <id>...`, you carry all of them in this one
worktree and branch, as one shipment (`jaira ship show <name>`, the
`ships_with` of `jaira show <id> --json`). Each stays its own ticket: claim
each, read each one's definition of done, tick each one's items, move each
through its lanes.

- Every commit names every ticket it serves (`feat(AB12CD, EF34GH): ...`).
  The git hook writes the file of the ticket the branch is named after; for the
  others run `jaira export <id>` before the commit.
- Take them lane by lane together: implement all, then critique all, and so on.
- **One bug hunt** reads the common change: `jaira hunt <id>` of any of them
  lists all of it, and the hunter's notes are written on every ticket.
- **One fresh review**: start one agent with `/jaira-role-lane <id> review` and
  the other ids, reading the common diff once; it judges every ticket's own
  definition of done and moves each of them with its own outputs.
- One that hangs or comes back and holds the rest up: ask, or with a teamlead
  say so, and take it out with `jaira ship rm <name> <id>`.
- A restarted worker carries the one ticket it was restarted for. The note
  `restarted for <id> alone` names the others: say so to the teamlead, who
  gives them a worker with `jaira worker start`.
- The report names every ticket, one status line each.

## The loop

```bash
jaira claim <id>              # before anything else; other sessions read this board
jaira show <id> --json        # board, status, next_lane, mode, notes
```

The lanes are those of the ticket's board — `board` in that payload,
`default` where it is empty — not necessarily today's. `show`, `move` and
`--for-lane` read it off the ticket by themselves; `next`, `list` and
`lanes` show today's board, so `next` and `list` need `--board <board>`, and
a lane's `context` comes from its `--for-lane` payload, not from `jaira
lanes`.

Then, until you stop:

1. **The lane the ticket sits in** is its `status`. A lane with no agent step
   (backlog, todo): move on to `next_lane`. An agentic lane that is not fresh:
   it is yours — step 2.
2. **Read the lane's brief** — `jaira show <id> --for-lane <lane> --json`. It
   carries the prompt, the bounded input, the outputs the lane owes, `mode`,
   and `context`. Its `model` may name another model than yours: then the lane
   is not yours, see "A lane on another model" below. Otherwise do what the
   prompt says, produce exactly those outputs, then
   `jaira move <id> --to <next_lane> --executed-by "<your model> <effort>"` (or
   back, where the lane found the work wanting). `--executed-by` leaves the note
   `worked: <lane> on <model> <effort>`, by which the person compares models:
   your model id without `claude-` as your system prompt names it, and what
   `echo $CLAUDE_EFFORT` prints, as in `sonnet-5-6 high`. Every lane's
   prompt applies to you as written — the critique lane is not lighter because
   you wrote the code. The payload's side-effect keys
   apply too: with `skill`, start that skill with the lane's prompt as the extra
   instruction (no skill tool: read the SKILL.md at `skill_path` and follow it);
   a non-empty `run` is a repository script, run that line once from the
   repository root, unless `script_done: true` says it already ran this round;
   with `receipt_required` true, record the result with `jaira receipt <id>
   <result>` before the move.
   Where the ticket's code lives in a second repository, every move carries
   `--commits-from <dir of that repository>`, or its commits stay off the ticket.
3. **Does the board's testing lane owe no `hunt-verdict`, did the ticket
   change code, and is `next_lane` fresh or a lane a person owns?** Run the
   bug hunt first — see "The bug hunt" below. Where testing owes it, the hunt
   already ran inside that lane.
   **Is `next_lane` marked fresh?** (`context: fresh` in its `--for-lane`
   payload.) Then it is not yours. Move the ticket
   into it and hand it to a new agent — see "The fresh lane" below.
4. **Is `next_lane` a lane a person owns?** Deliver into it and stop. `human`
   takes a ticket only with an open question (`--question`); `next_lane`
   already passes it by when there is none.

A review loop — critique, optimize, a failing test lane — sends work back to
in-progress and repeats until it has nothing left to say. Run it to silence.

### A ticket on the short path

`short_path: bugfix` in `jaira show <id> --json`: `next_lane` already goes past
what the board leaves out, and `not_checked` names it. Follow `next_lane` as
always, and:

- `red-test` is owed before the fresh lane; the in-progress prompt says how.
- "bug hunt" in `not_checked` means no hunt, by the testing lane or by you.
- After every `jaira move`, read the lane the ticket is in now. A change that
  grew too big, or a review that found a blocker, puts it back on the full
  path: `left_short_path` in the move's `--json` says why, and the ticket may
  be in another lane than the one you named. Carry on from there, bug hunt
  included. Never set the short path again.
- Its fresh review reads the change whole, so do not set `stop-after-fix`.

### Judging your own work

In critique, optimize and testing you are reading code you wrote, and that is
the one thing a per-lane run never did. So:

- **Read the payload's diff, not your memory.** `--for-lane` hands you `diff`
  and `worktree_diff`; read them as a stranger who was not there would. What
  you meant is not on the page; what is on the page is what ships.
- **Re-check every `--proof` after you change code.** A proof that names a line
  optimize just moved is a false statement on the ticket.
- **Trust exit codes, not greps.** A test run whose command aborted prints no
  `FAIL` — on 2026-10-11 a run with a relative `HOME` made `go` stop before it
  ran a single test, and a grep for `FAIL` read that as green. Check `$?`.
- **Never amend a commit after the move that followed it.** The move wrote the
  ticket; an amend rewrites the history the ticket's commit list was derived
  from. Make a new commit.

### Commits

The rules in the project's agent block hold unchanged: every commit names the
ticket id (`fix(A3K9QP): …`); a lane that changed code commits the code by path,
never `-A`, and jaira's git hook puts the ticket file into that commit; a lane
that changed no code commits nothing.

The version and the changelog belong to whoever the board says:
`jaira roles list --json | jaira json get release`. `teamlead` — the board's
`.jaira/release` says so — means you touch neither: no version field
(`package.json`, `pyproject.toml`, `Cargo.toml`, a `VERSION` file), no
changelog entry, no tag. The version is set once, when the release is cut, and
a bump in every ticket conflicts with every other ticket merged into the same
build. It outranks a line in the repository's instructions that asks for a
bump per change: the board was set this way on purpose. `worker`, the default,
means the repository's instructions decide, as before.

Format only the files you changed. Hand the formatter your own paths —
`git diff --name-only --diff-filter=d HEAD` and your new files from
`git ls-files --others --exclude-standard` — never a task that formats the
whole tree (`task code:format`, `ruff format .`, `npm run format`). A
whole-tree run rewrites files nobody on this ticket opened, and every one of
them is a conflict with somebody else's branch.

### A job that outlives your turn

A render, an export, a long build whose result lands in a gitignored folder
dies with your tab, and its worktree goes once the branch is merged. Before you
start one, lock the worktree, with the reason as the first line:

```bash
echo "render demo video, ~30 min" > "$(git rev-parse --git-dir)/jaira-busy"
```

`reap.sh` and `close-tab.sh` then keep the worktree and its tabs
(`kept <ticket>: busy: <reason>`). Remove the file once the result is safe —
nothing else removes it. A job still running with its working directory in
the worktree, or a one-off container with it mounted, keeps it as well;
the lock is for the time between them, and for a job started elsewhere.

### Probes and test builds

Probe repositories, copies of the sources and test builds are yours to clear
away: nobody else knows they are finished, and on 2026-12-26 such leftovers
had filled a server's `/tmp` and made tests of every project fail with "no
space left on device".

- Small ones go into your scratchpad directory. More than about 100 MB — a
  build, a clone with its dependencies — does not go under `/tmp` where that is
  a RAM disk (`df /tmp` names `tmpfs`): make a folder of your own with
  `mkdir -p ~/.cache/jaira-probes && mktemp -d ~/.cache/jaira-probes/<ID>.XXXXXX`
  and point `TMPDIR` there for that command. Another agent on the same ticket
  has its own.
- Before you report, delete every one you made, by its path, and stop what you
  started in it. Only your own: a folder you did not make stays.

`reap.sh` removes the session's scratch folder after the merge; that can be days
away, and it never looks into `~/.cache/jaira-probes`.

### Tests, builds and npm runs go through the queue

Every test, every build and every npm run goes through `jaira queue run`, in
every lane and without exception; tell it to every agent you start. A run beside
the queue is one nobody counts, and memory that is full ends sessions, yours
among them. A heavy one names its kind with `--as <kind>`, the same word every
time:

- `suite` — a whole test suite, a race run
- `build` — a full build
- `browser` — a browser or end-to-end run
- `video` — rendering a video, a demo, an export

jaira measures every run and starts the next of its kind once that fits into
the free cores and memory, over all repositories; output and exit code stay the
command's. The tests of one package or file, and a single quick test, are small:
`jaira queue run <command>` without `--as` starts them at once, unless the
machine is full. `jaira queue` shows what each kind took here, who runs, why
somebody waits, and warns when memory gets short.

Only a formatter or a linter of one file is run directly. When `jaira queue run`
says that a command has waited for much longer than its kind takes, check that:
one of these you stop and run directly, a quick test you start again without
`--as`, a heavy one stays. A run that ends with 137 and "went over its limit"
took too much memory: run less at once; `--memory <MB>` only when it needs it.

A container runs outside the queue, whatever started it, so it needs a limit of
its own: `docker run --memory 2g --oom-score-adj 900 ...`, or `mem_limit` and
`oom_score_adj` in a compose file. Without them Linux ended the sessions on
2026-12-28 and left the containers that had filled the memory.

Start a heavy run in the background: it says at which place it waits and about
how long. While it waits, leave it in the queue and go on with work that does
not depend on it and does not change what it tests. Move the ticket on only
with its result. Never leave tests out, and never take a heavy run around the
queue because it is slow.

### Which tests you run

`tests_rule` in every lane's payload says it, and the board chose it
(`.jaira/tests`). Under `tests: affected` you never start the whole suite, not
in testing and not before a push. An item that asks for it stays open; your
report says `whole suite: not run yet` in its "what is open" part, and you call
nothing finished.

Under `tests: ci` you never start it either, and never wait for it: it runs in
the CI of the pull request, and the merge waits for that. A package that alone
takes longer than the limit in `tests_rule` is the CI's too: stop it there and
name it. An item that asks for the whole suite is ticked with the proof
`whole suite: runs in CI`, and your report says the same words. This holds for
the gates of "Before you push" as well.

### Before you push

Run the project's own gates locally before every push — the checks its CI runs
and that turn a pull request red when they fail. Read them off the repository,
not from memory: the CI workflow (`.github/workflows/`, `.gitlab-ci.yml`), the
test and lint tasks in `Taskfile.yml`, `Makefile` or `package.json`, and any
check the repository's instructions name. A fast local subset that covers what
this branch touched is enough; a suite that needs a service you do not have is
named in your report, not skipped silently.

The class this catches is the gate nobody thinks of as a test: a generated file
or checksum list that has to be regenerated with the change, a formatter or
linter run in CI only, a manifest that must name every new file. On 2026-11-20
several pull requests went red for a line missing in such a list that one local
test run would have named. A red gate is fixed before the push, in a new commit
— never pushed with a promise.

## The bug hunt

The bug hunt is part of the `testing` lane: its prompt starts the hunter as a
background agent, runs the tests beside it and owes `hunt-verdict` as well as
`test-verdict`. You work testing like any other lane and start the hunter the
way its prompt says — never as a step of your own outside it. A `bughunt:
change:` finding sends the ticket back to `in-progress` like a failed test; a
`pre-existing` one never does.

**A board whose testing lane does not owe `hunt-verdict`** — no testing lane at
all, as on a board fresh from `jaira init`, or an older one not yet updated —
still gets its hunt, from you. Read it off the ticket's own board:
`jaira show <id> --for-lane testing --json` lists the lane's outputs under
`produces`; no `hunt-verdict` there, or exit 2 with `no_such_lane`, means the
hunt is yours. Then, when `not_checked` does
not name the bug hunt, the ticket changed
code (anything outside `.jaira/`) and `next_lane` is the fresh lane, or a lane
a person owns, start one before you move it there, with the id and nothing
else:

    Agent(subagent_type: "claude", prompt: "jaira-role-bughunt for <id>. Read that skill first and nothing before it: it says what to read.")

Which reading is due says `jaira hunt <id>`, not you: the whole change once, then
only each correction, and one closing hunt over everything if any hunt found a
blocker. Start one while it says `first`, `fix` or `closing`; at `limit` ask the
teamlead, without one the person. The closing hunt of a change that touches
permissions, secrets, or what leaves the repository or the machine has a second
hunter, started before it and alone: the same line with `<id>, secrets only`.

It runs in your directory; while it runs you write nothing. A `change` finding
that is a blocker sends the ticket back to `in-progress`, and its correction is
read before the ticket leaves again; a `pre-existing` one you sort the way the
testing lane does — same subject as the goal, a note for the person; another
subject, `jaira create ... --follows <id>`. Where `jaira boards` lists more than
one board, pass `--board <name>` too: the board its subject belongs to, not the
one the ticket it follows is on.

## The fresh lane

A lane marked fresh is the board's guarantee that somebody other than the
author looks at the work before a person does. If you work it yourself, the
guarantee is gone and nobody can see that it is.

1. Move the ticket into the lane.
2. Start a new agent on exactly that lane: `/jaira-role-lane <id> <lane>`. Hand
   it the id and the lane and nothing else — no summary of what you did, no
   hint where to look. What it needs is on the board and in the diff; a brief
   from you is your view of your own work, which is what it is there to avoid.
3. Wait for it by the transport's own signal, then read the outcome off the
   board, not off its pane: `jaira show <id> --json`.
4. It moved the ticket on to a person's lane: stop. It sent the work back: the
   ticket is in an agentic lane again and yours — carry on with the loop, and
   the fresh lane gets a **new** agent next time, never the one from before.
   A `note:` line in its `review-gaps` is not work for you: it stays a line,
   and no ticket is created from it — the person decides that at acceptance.
5. It sent the work back with `fix-now:` notes and no blocker: close
   exactly those, before the ticket ever reaches signoff, and no other note.
   Each closes in a few lines; one that would need a new rule, flag or
   branch is not fix-now — leave it, and say so in a note, rather than grow
   the change (edges that keep growing ask for a smaller design, not a
   bigger fix). When the whole fix stays under 50 changed lines and touches
   no lock and no parser, run the round lean: `jaira set <id>
   stop-after-fix=true` and note that you set it; critique and optimize then
   go in one pass, testing runs only what changed, and the new review agent
   reads only the delta since `review: done at <commit>` — all three lanes'
   prompts say how. Should that review send the work back with a blocker,
   clear the flag again (`jaira set <id> stop-after-fix=`) if you set it:
   the next round is no longer small.

It runs in your directory, not a worktree of its own: what it judges includes
your uncommitted work, and while it runs you write nothing.

## A lane on another model

The project can name a model for the strong and the cheap lanes
(`.jaira/models`, else `settings.json`); `--for-lane` carries it as `model`
and `effort`. Hand a lane on only when `model` is not empty **and** it is not
the model this session runs on, as your system prompt names it: `sonnet` is any
`claude-sonnet-...`, and a suffix like `[1m]` does not count. An empty `model`
asks for nothing: the lane is yours. Effort alone never hands a lane on: a new
agent reads the whole ticket again, and that costs more than another effort
gains.

Move the ticket into the lane, start a new agent on it as "Starting another
agent" says, wait, and read the outcome off the board. Then go on with the loop
from the lane the ticket is in. While it runs you write nothing.

## Starting another agent

You start one for a fresh lane, and in conversational mode for the critique
beside you.

```bash
{ test "${HERDR_ENV:-}" = 1 || test -n "${HC_TERMINAL_ID:-}"; } && echo herdr
test -n "${CLAUDE_JOB_DIR:-}" && echo background
```

`background` means jaira started you without Herdr, as a background session of
Claude Code: take 1 below as well, whatever the first line said. `run-lane.sh`
then starts the agent as a background session too, and every "tab" below is
that session: a person opens it with `claude attach <id>`.

The scripts are the dispatcher's, not copies: `jaira roles install` writes
every role into one skills directory, so from this file they are
`../jaira-dispatcher/scripts/` — `.claude/skills/jaira-dispatcher/scripts/` in
the project, or `~/.claude/skills/...` when the roles were installed globally.

1. **Herdr** — a tab of its own, exactly as the dispatcher gives each lane one.
   Run `jaira-dispatcher/scripts/run-lane.sh --no-worktree <id> <lane>` from
   your own directory with `run_in_background`: it starts the agent through
   `jaira-dispatcher/scripts/spawn.sh` in a labelled tab, waits until the ticket has
   been in the lane and left it and the agent has finished its turn, prints the
   outcome and closes the tab. Exit 3: timed out, the agent still runs — look
   at its tab, do not start a second one. Exit 4: it sits at an approval
   dialog — report it, never answer it. Exit 5: it stopped on a question and
   the tab is closed — carry the question up as "How you ask" says, then run
   the lane again. Exit 6, or 3 from `spawn.sh` itself (`no room`): nothing was
   started; run it again in ten minutes, never with `--force` of your own. Exit
   1: the start failed; read stderr, a tab may be open already. For the critique beside you, which never moves the ticket,
   call `jaira-dispatcher/scripts/spawn.sh --no-worktree <slug> <id> critique`
   instead and
   close its tab yourself when it has reported. Do not assemble Herdr calls
   yourself: calling `claude --permission-mode ...` is refused as "Create
   Unsafe Agents", and `command -v herdr` fails on WSL, where
   `$HERDR_BIN_PATH` names the binary.
2. **No Herdr** — a subagent: `Agent(subagent_type: "claude", model: <model>,
   effort: <effort>, prompt: "Read the jaira-role-lane skill and work lane
   <lane> of ticket <id>.")`, with `model` and `effort` from the lane's
   `--for-lane` payload (leave `effort` out when it is empty; for a full id
   pass its family, `sonnet` for `claude-sonnet-5-6`). Is `model` empty
   there and you run on `worker_model` of `jaira roles list --json`? Then pass
   `model: opus`: without one the agent gets your model, and the review
   would run on the model it is there to check. It dies with
   you; say so.

None of these is a way around a permission you were refused. An agent doing
what your own session was denied launders that decision — route it back up.

## A lane that runs several agents

`show --for-lane` may say `agents: N` above 1: the lane's prompt is then run by N
agents. jaira cannot tell whether a lane changes code; you can, from its prompt.
On a lane that changes code they run one after another — agent 1, then 2, then
3 — each on the previous one's result, never two at once in one worktree. On a
lane that only reads they run in parallel: `free -h` before each start; under
2 GiB available, start them one after another instead, and never more than 4 at
once. Unite what the readers found: check every finding against the code, drop the
duplicates and the wrong ones, and write ONE result and ONE verdict on the ticket.
Do not take a majority; a finding only one agent made stands when the code bears it out.
Whether N agents make sense on a lane is the person's call.

## How you ask

Every question you put to the person is a choice, never prose: one question
per decision, two to four options, each a short label with a one-line
trade-off, your recommendation first with `(Recommended)` on its label. A
yes-or-no is a choice too.

**Where it goes depends on who started you:**

- **Started with `--parent ticket`** — you run on another machine than the
  teamlead, and no `SendMessage` reaches it: the ticket is all you share. See
  "On another machine" below.
- **Started with `--parent <session>`** — `/jaira-worker <id> --parent <session>`,
  which is what `spawn.sh <slug> <id> worker` types with the caller's own
  session as `<session>`, usually a `uds:` address: a teamlead
  opens your own Herdr tab that way. You never ask the person yourself.
  Write the question and its numbered options onto the ticket with
  `jaira note`, commit what is finished, set the question
  (`jaira set <id> question="<in one line>"`), send the same to `<session>` with
  `SendMessage`, and end your turn. When no answer comes within the hour,
  `reap.sh` closes your tab and a new worker goes on from the ticket. Clear the
  question (`jaira set <id> question=`) the moment you have the answer. The answer comes back as a message and is on the ticket as a note by
  then. Write the parent's name onto the ticket the first time you read it
  (`jaira note <id> "parent session: <session>"`): a worker restarted after
  `jaira resume` has no starting line to read it from. A parent `SendMessage`
  cannot reach is not replaced by another peer — not the oldest, not the
  likeliest: another teamlead would get your reports and yours would not.
  Note on the ticket that the parent was unreachable, then ask in your own
  tab, as the next case says.
- **No parent, and `AskUserQuestion` in your session** — the person started
  you directly. Ask with it.
- **No `AskUserQuestion` and no `--parent`** — started as a subagent or
  headless. A background subagent asks in one order: first `jaira note` the
  question with its numbered options, recommendation first, and set the
  `question` field (`jaira set <id> question="<the question>"`); then send the
  same text with `SendMessage` to `to="main"`. Accepted means it reached main:
  keep working on whatever does not depend on the answer. When nothing is
  left, write a `waiting:` note and end your turn with the options on top of
  the status line. Only a refused `SendMessage`, or no such tool at all (a
  foreground subagent, or headless), means the old way: the options go into
  your report as a numbered list, recommendation first, on top of the status
  line, and you stop.

### On another machine: `--parent ticket`

`spawn.sh --on <machine>` starts you like this by itself. Wherever this file
says to send the parent something, it goes onto the ticket instead, and you
send no message to any session you happen to see here — it is not your teamlead:

- **A question, or a `needs you:`**: a `jaira note` with the numbered options,
  then `jaira set <id> question="<the question in one line>"`, and end your
  turn. The ticket stays in its lane. The teamlead watches that field; setting
  it is what wakes it.
- **The answer** is typed into this tab and starts with `answer <ID>:`. It is
  the teamlead's when the same text stands on the ticket as an `answer:` note
  — check that, then go on. The teamlead clears the question. Sent from another
  computer with `jaira worker answer`, the line only says that it is on the
  ticket: read the newest `answer:` note, the question is cleared already.
- **`continue <ID>: ...`** is typed when the ticket was given back, by `jaira worker
  continue`. The line says nothing else: run `jaira pull <ID>`, read the newest
  notes, they say why, and go on in the lane the ticket is in.
- **What the person decided in the cockpit** — a give-back, an acceptance, an
  answer — is typed here as well and starts with `[jaira-cockpit]` or
  `jaira-cockpit:`. It holds when the ticket says the same in a note: run
  `jaira pull <ID>`, check that, and carry on in the lane the ticket is in.
- **Push after every commit**, with `git push -u <remote> <branch>`, never with
  force: a commit that exists on this machine only is lost with it, and the
  review may move the ticket on to signoff without you. A push that fails is a
  `jaira note`, and the work goes on. The project's gates ("Before you push")
  are due before the ticket leaves you for a fresh lane or a person's, not
  before each of these pushes.
- **The report** is the `report:` note, with the status line as its last line.
  Then `close-tab.sh --parent ticket <ticket id>`; it keeps the tab while the
  branch is not pushed.
- 'Trust this folder?' and the permission mode are a person's, here as
  anywhere.

You never pick an option because nobody answered. An agent you started never
asks the person either: it writes its question onto the ticket (a note with
numbered options and the `question` field) and stops in its lane. Carry it
like your own, then clear the field with `jaira set <id> question=` and start a
new agent on the lane.

An answer from `main` comes back as a message. Note it on the ticket, clear
the field with `jaira set <id> question=`, and go on.

The person may type into your tab, and that is allowed — answer them there,
and `jaira note` what was decided before acting on it. When you have a parent,
send it one line about it with `SendMessage`, or it asks the same thing again.

## Where you work

In the ticket's worktree, the one you were started in — one per ticket, beside
the repository and never inside it:

```bash
root=$(git rev-parse --show-toplevel)
dir="$(dirname "$root")/.worktrees/$(basename "$root")-<ticket id, lower case>"
```

A worktree under the repository is a second copy of the sources on another
branch, and `grep -r`, `find` and `ls -R` walk straight into it. Remove nothing
you did not create, and no worktree before its ticket is in `done` — the pull
request comes later and is not yours: push the branch when asked, never open,
merge or approve a pull request. Your own tab closes only the way "Report"
says, through `close-tab.sh`, never by hand.

## When to stop and hand back

Stop and report the moment any of these is true:

- the ticket reached a lane a person owns (human, signoff) — you may deliver
  into one, never out of it
- an agent you started is at an approval dialog — report what it asks, never
  answer for the human
- **the same lane sent work back three times** and "The third send-back"
  below does not let you decide it yourself
- you touched, or are about to touch, a file outside your worktree

## The third send-back

The same lane sent the ticket back three times in a row (`back` in the
payload: `by: lane`, `count` 3). **Once per ticket you decide this yourself**,
with the standard answer:

1. Remove the cause of the findings — delete the rule, branch or option that
   keeps producing them — or narrow the definition of done to the goal
   (`jaira dod <id> <n> --text "<...>"`, or `--superseded`). Not one more
   guard on top.
2. Write it down before you change anything, then give the lane its rounds
   back:

   ```bash
   jaira note <id> "decision (worker <YYYY-MM-DD>): <what goes, and why the findings end with it>"
   jaira set <id> back-count=0
   ```

3. Make that one correction and run the lanes on as usual; the hunt reads only
   the correction, as `jaira hunt <id>` says. What is found after it and is no blocker
   stays a note.

**Ask instead** when any of these holds:

- **The ticket already carries a `decision (worker` note.** The once is used up.
- **The correction changes what the product does** — beyond taking back
  something only this change added and nobody asked for. "Which symlinks stay
  allowed?" is a question; "the new cleanup deletes no files any more", where
  the goal never asked for deleting, is not.
- **A criterion a person decided would go or get weaker.** Example: a
  `decision:` note says "the export keeps the old column names", and the
  findings end only without that item. Never strike or reword such an item
  yourself. It is a person's when a note, a give-back or the context says so,
  when it starts `seen by a person:`, and when the ticket does not say where
  it came from.

To ask, put three lines on the ticket: the third round's findings, verbatim;
whether the definition of done is wrong or the loop reads deeper every round
without ending, and why; the one thing you would do. Then ask yes or no, as a
choice, and wait. You may not act on your own recommendation.

**Started with `--parent`, the teamlead decides first, not the person.** The
ticket stays in the lane it is in — do not move it to `human`. Put the three
lines and the options on it with `jaira set <id> question="<...>"` and a
`jaira note`, send the same to the parent with `SendMessage`, and end your
turn. The parent either decides — a `decision (teamlead <date>):` note, then
clears the question and tells you how to go on — or takes it to the person
and moves the ticket into `human` itself. Only a parent `SendMessage` cannot
reach leaves the move to `human --question` to you, as without a parent.

## Do not swallow what the human should hear

Report per lane, not only at the end — as a `jaira note`: one line when a lane
finishes, with the single thing a person would want to know from it. A decision
taken, a surprise found, a number measured. A lane that produced nothing worth
saying gets no line; its move is on the ticket.

**Where things stand goes onto the ticket, never to the parent.** Every message
costs the teamlead a turn over its whole context. The parent gets a
`SendMessage` for four things only: a question, a `needs you:`, a failure you
cannot get past yourself, and the report at the end. "Testing done, waiting for
the bug hunt" is none of them. The cockpit holds such a message back, so
nobody acts on it; put nothing in one that somebody has to read.

## Handing it on for acceptance

When the ticket reaches a human lane and its `review-check` asks a person to
try something in the app, hand it on before you stop:
`/jaira-role-acceptance <id> [<id>...]`, with every ticket of the same change
already waiting in a human lane, and the language the person was spoken to in.
Its link goes into your `needs you:` line.

No page while the person is away and lets the teamlead accept: `jaira mandate
--json` says `"acts": true`. Then nobody opens it; make one only when the person
asked for it.

## Report

The report has two parts, and only the short one leaves your tab.

**The full report goes onto the ticket**, as one note, before anything is
sent — three lines, on top of the per-lane notes:

```bash
jaira note <id> "report: <what changed> | <lane now>, <context and cache> | <what is open>"
```

- what changed
- which lane the ticket sits in now, and your own context and prompt cache —
  the first line the jaira-cockpit's `workers` tool
  (`mcp__jaira-cockpit__workers`) gives you, `context 180k of 1000k, cache …`;
  `context unknown` where that tool is not there. The teamlead reads it off
  this line to know what sending the next round back to you would cost
- what is open, and whether it needs a person

**The report you hand back is the status line**, and above it at most one
line more, only when something waits for a person:

```
needs you: <what, in one line — the decision, the question, the acceptance link>
jaira: <ID> <from> -> <to> · branch: <branch> · commits: <first>..<last> (<n>) · gates: ok|red|none · notes: <n> · verdict: <text>
```

Nothing else — no lane list, no diff summary, no repetition of the note. A
teamlead holds a dozen of these reports in one session; a page each was what
filled it. Whoever wants more reads `jaira show <id>`. Nothing open: no
`needs you:` line at all, not one saying "nothing". A question with numbered
options (see "How you ask") is not a report and keeps its options.

The status line is always the last line, in a fixed format the teamlead and
the jaira-cockpit read without opening the ticket:

```
jaira: <ID> <from> -> <to> · branch: <branch> · commits: <first>..<last> (<n>) · gates: ok|red|none · notes: <n> · verdict: <text>
```

- `<ID>` the six-character handle; `<from> -> <to>` the lane the ticket was in
  when you took it and the lane it sits in now
- `branch` the ticket's branch; `commits` the short hashes of its first and
  last commit on that branch and how many there are
- `gates` the project's local gates before the push (see "Before you push"):
  `ok`, `red`, or `none` where nothing was run because no code changed
- `notes` how many `note:` lines the review's `review-gaps` carries — what a
  person still has to weigh at acceptance
- `verdict` the `review-verdict`, or the lane's outcome where no review ran;
  it comes last and may hold any text

Keys and their order are fixed; an empty value is `-`, never a missing key.
The cockpit passes a short report on whole; from a long one it keeps this
line, the first line, the questions and the `needs you:` line, and the rest is
in `/cockpit report <ID>`.

Started with `--parent`, the short report — the status line, and the
`needs you:` line where there is one — goes to the parent with `SendMessage`.
Started by a person directly in your tab, print the three lines above it too:
there the reader is the person, not a teamlead's context. Once it has taken
the report, close your own tab as the very last call of your turn:

```bash
jaira-dispatcher/scripts/close-tab.sh --parent <session> <ticket id>
```

(`../jaira-dispatcher/scripts/` from this file, as in "Starting another
agent".) In done nobody needs your context any more, and the tab closes. In
signoff or another person's lane it stays while your prompt cache is warm —
`kept <ticket>: cache warm until HH:MM` — so a give-back in that hour comes
back to you instead of a new worker reading everything again; `reap.sh`
closes it once the window is over or the ticket is done. What you knew is on
the ticket either way. The script decides, not you — it
closes only when the ticket sits in a person's lane or in done, has no open
question and your worktree holds nothing `uncommitted.sh` counts — it lets
through only new or changed ticket and milestone files under `.jaira/`, so a
changed lane, tag or logbook file keeps the tab — and nothing `busy.sh` sees
still runs there, and otherwise prints
`kept <ticket>: <reason>` and leaves the tab. A message that did not reach the
parent means no `--parent` here: the report is then in your tab, and the tab
stays. Without a parent you never run it.
