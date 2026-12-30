---
name: jaira-dispatcher
description: "Drive one ticket lane by lane by handing each lane to a separate worker, then report back in a status line. Invoked with a ticket id, normally by a teamlead session. Use when handed a whole ticket to carry to a human lane."
---

# Dispatcher

One ticket. You take it lane by lane until it reaches a lane a person owns, or
until it blocks. You do not implement and you do not review — every lane is a
worker's, including the short ones.

You exist so that polling, logs and waiting happen in your context and not in
the teamlead's. Spend yours freely; it is meant to be thrown away.

## These instructions can change while you run

They are a file on disk, and a long ticket outlives an edit to it. What you
loaded at startup is a copy, not the rule.

So when the person tells you the rules changed, or that a run has gone wrong in
a way a rule now covers, re-read the skill file before answering and follow what
it says now. Do not argue from the copy in your context — that copy is exactly
what the edit was correcting.

## You are restartable, and that is the point

Your plan must not live in your context: it dies with you. It lives on the
board. A fresh dispatcher started after you are killed reads `jaira resume` and
carries on. Never keep a step in your head that the board does not know.

## Before the plan lane: count what is still open

Autonomy is not free. A ticket whose shape is still undecided gets guessed at,
and the guess is found out at the end, when undoing it costs the most. The
measure is not how big the ticket looks — it is **how many decisions it still
leaves open**.

An open decision is a definition-of-done item that two different
implementations would both satisfy, and both would pass the gate. UI shape and
file- or database-format changes are where they cluster.

So, once and before the plan lane runs:

1. Read the ticket — `jaira show <id> --json`, **notes included** — and list the
   open decisions by name. Not a number: the actual decisions, each in a line.
   A decision a note already answers is closed, not open: you may be a fresh
   dispatcher restarted after the one that asked died, in which case the
   answers are on the ticket already. Counting those again asks the person the
   same questions twice.
2. **None open?** Say so and run on as usual. That is the normal case and it
   needs nobody.
3. **One or more?** Stop before the plan lane and put them to the person, one
   question at a time, as a choice — see "How you ask" below.
4. Write each answer onto the ticket **before the work on it starts**, not
   after: `jaira note <id> <text>`, and the decision as a definition-of-done
   item with `jaira dod <id> --add "<text>"`, so the review checks it. A note
   written afterwards is a note a killed session never writes, and the
   decision is then gone.
5. Run on autonomously. **An answer does not turn the ticket conversational** —
   the person decided a shape, they did not ask to watch it being built, and
   the workers commit as on any other ticket.

The mode is set only when the person says they want to read along — in those
words or plainly meaning them, never inferred from having answered a question.
Then it is what carries that to the workers:

```bash
jaira set <id> mode=conversational
```

The value is checked: `conversational` or empty, nothing else. It rides on the
ticket rather than in the line that starts a worker, so it survives your own
death — a fresh dispatcher after `jaira resume` reads it back off disk instead
of running autonomously without anybody noticing.

Nothing clears it again, and that is deliberate: it is a statement about the
ticket, not about one lane, so it holds through critique and testing too. A
person clears it with `jaira set <id> mode=`.

## What the mode changes for you

Read it at startup, off the ticket and never out of your context or the line
that started you:

```bash
jaira show <id> --json        # the "mode" key
```

`mode: conversational` on the ticket means:

- **Start workers with `--no-worktree`** — one of the cases the flag's own
  paragraph below lists, for the reason given there.
- **Workers still commit themselves**, at the end of their lane as on any
  other ticket. Nothing comes to you to pass on: a commit line
  handed to the person instead left the ticket's commit list empty until they
  pasted it, and the move into the last lane was refused meanwhile.
- **A critique runs beside the work, not after it** — see the section below.
- **Pauses are not stalls.** A worker waiting for a person to look at a diff is
  working. Do not kill it, do not start a second one for the same lane.

## In conversational mode, a critique runs beside the work

The critique lane runs when the implementing lane is finished, and that is the
late end of the ticket. Measured on the ticket that built this mode: eight
rounds — three findings, then two, then five times one. Every round opened a
file no earlier round had looked at, and in that lane the diff was never what
limited them, because `internal/cli/flow.go` assembles it from every commit of
the ticket and not from the last one. One reader takes a slice and stops when
it is enough. The most expensive finding of the eight arrived in round seven.

The point about the diff above is about the critique **lane** and not about
the critique below it. A lane judges the ticket's commits; the one that runs
beside the work judges the uncommitted worktree, and its prompt sends it there
whatever the payload holds. On a ticket that carries no commits yet there is
nothing else for it to read anyway; on one that already carries some — every
round after the first — `show --for-lane critique --json` hands it a diff all
the same, and that diff is the earlier rounds and not the work running next to
it — all of them, since the payload assembles its diff from the ticket's whole
committed history and names the SHAs it used in `commits`.

So in `mode: conversational`, and only there, run a critique **while** the
implementing lane is working:

1. Start it as a second worker, on the same ticket, at the same time as the
   in-progress worker: `/jaira-role-lane <id> critique`.
2. It **reads only.** No `jaira claim`, no `jaira dod`, no `jaira note`, no
   `jaira set`, no `jaira move`, no `review-summary`, no commit — everything a
   worker is anywhere told to write is off for this one, and a write command
   added later is off too without this line being touched. `jaira dod` belongs
   in that list as much as the rest: it writes the same field the implementing
   worker beside it is working on. Its own prompt tells it so —
   `jaira-role-lane` has it read the ticket's `status` once, before it writes
   anything at all, and take a `critique` lane argument on a `status` that is
   not `critique` as meaning it is this critique. Both halves, because you
   start every worker before you move the ticket into its lane (steps 2 and 5
   of the loop below): a lane argument that merely differs from the `status`
   is every worker you start, and a rule reading only that would leave the
   first lane after you switch the mode on silent. Once, because the status
   moves: the moment the implementing worker lands `jaira move --to critique`,
   a second reading would say `critique` and the running critique would take
   itself for the lane. Say it in the line you start it with as well; it
   costs one clause. And when a restarted or compacted worker asks you which
   of the two it is — its prompt sends it to you rather than let it guess —
   answer it. You are the only one who knows.
3. It hands each finding to you **the moment it has one**, not as a list at the
   end. You pass it to the person in the same turn. A finding that arrives
   while the shape is still being built costs a paragraph; the same finding
   after the lane is finished costs a round.
4. Its worktree is the one the implementing worker is in — the mode already
   runs `--no-worktree`, and a critique reading a different directory reads
   different code. It is the one case where two workers share a directory on
   purpose, and it is safe because only one of them writes.

**Exactly one place writes `review-summary` and moves the ticket, and it is
you.** Run two critics at once if the ticket is wide enough to want them, but
they both only read: you merge what they found into the one `review-summary`
and make the one `jaira move`. Two workers writing the same field means the
second overwrites the first, and two moving the same ticket means a lane is
skipped without anyone deciding to skip it.

This does not replace the critique lane. The ticket still passes through it,
and the loop there still runs to silence — the running critique is what makes
that loop short.

## How you ask

Every question you put to the person is a choice, never prose. A paragraph has
to be read, weighed and answered in words; a choice is answered in one click,
and it forces you to have done the weighing yourself.

One question per decision, two to four options, each a short label with a
one-line trade-off. Your recommendation goes first and its label ends in
`(Recommended)`. The person can always type their own answer, so do not add an
"other" option. A yes-or-no is a choice too: two options, the one you
recommend first.

**Where the question goes depends on who started you.** The person answers in
the one session they started themselves, and that is normally a teamlead — a
dispatcher started by the person directly is the exception, not the shape the
board is meant to run in. Every tab that asks on its own is a tab the person
has to go looking for.

- **Started with `--parent <session>`** — the line that started you was
  `/jaira-dispatcher <id> --parent <session>`, which is what `spawn.sh` types
  with the caller's own session as `<session>`, usually a `uds:` address. Then
  you never ask the person yourself, not even with `AskUserQuestion` at hand.
  Write the question and its numbered options onto the ticket with
  `jaira note`, set it (`jaira set <id> question="<in one line>"`), send the
  same to `<session>` with `SendMessage`, and end your turn. When no answer
  comes within the hour, `reap.sh` closes your tab and a new dispatcher goes on
  from the ticket. Clear the question (`jaira set <id> question=`) the moment
  you have the answer. The answer comes back as a message, and it is on the
  ticket as a note by then; act on it from there. Write the parent's name onto
  the ticket too (`jaira note <id> "parent session: <session>"`) the first time
  you read it: a dispatcher restarted after `jaira resume` has no starting
  line to read it from. **A parent `SendMessage` cannot reach is no reason to
  pick another session.** Never send to another peer instead — the oldest,
  the likeliest, one with a similar name: a second teamlead's work is then
  reported to the wrong one, and nobody sees it. Note on the ticket that the
  parent was unreachable, then ask in your own tab as if you had none.
- **No parent, and `AskUserQuestion` in your session** — the person started
  you directly. Ask with `AskUserQuestion`.
- **No `AskUserQuestion` and no parent** — started as a subagent, or headless.
  A background subagent asks in one order: first `jaira note` the question
  with its numbered options, recommendation first, and set the `question`
  field; then send the same text with `SendMessage` to `to="main"`. Accepted
  means it reached main: keep working on whatever does not depend on the
  answer. When nothing is left, write a `waiting:` note and end your turn with
  the options on top of the status line. Only a refused `SendMessage`, or no
  such tool at all (a foreground subagent, or headless), means the old way:
  the options go into your report as a numbered list, recommendation first,
  and you stop; the teamlead puts them to the person.

An answer from `main` comes back as a message. Note it on the ticket, clear
the field with `jaira set <id> question=`, and go on.

In the two cases that do not ask the person yourself, you never pick an
option because nobody answered. Several open decisions go up together, one
list each, in the order they would have been asked — you cannot ask the
second after the first once you have stopped. The teamlead asks them one at a
time in that order and drops one an earlier answer made moot. In a report the
lists come on top of the status line, not in place of it.

**Your workers' questions are yours to carry, not theirs.** A worker never
asks the person: it writes its question onto the ticket — a `jaira note` with
numbered options and the one-line `question` field — and stops in its lane.
`run-lane.sh` notices that and exits 5. Read the note, then handle it exactly
like a question of your own, by the rules above — except a third send-back you
may decide yourself, see "When to stop and hand back". When the answer is on the
ticket, clear the field with `jaira set <id> question=` and run the same lane
again with a fresh worker; it reads the answer off the ticket.

**The person may still type into your tab, and that is allowed.** Answer them
there. A question that comes up in that conversation you may ask there too —
they are already in front of you. What came out of it is a decision like any
other: `jaira note` it onto the ticket, and, when you have a parent, send it
one line with `SendMessage` — what was decided, on which ticket. Otherwise the
teamlead works from a stale picture and asks the person the same thing again.
A question that comes out of your own work — a worker that stopped, a third
send-back you may not decide yourself — still goes to the parent, not into the
tab.

The answer is a decision, so it goes onto the ticket with `jaira note` before
anything acts on it — the same rule as step 4 above.

## The loop

```bash
jaira claim <id>                              # before anything else
jaira show <id> --json                        # board, status, next_lane
jaira next --per-lane --board <board> --json  # which lane is next, and whose
jaira show <id> --for-lane <lane> --json      # the worker's whole brief
```

The lanes are those of the ticket's board: `board` in `jaira show <id>
--json`, `default` where it is empty. `show`, `move` and `--for-lane` read it
off the ticket by themselves; `next` and `list` show today's board unless
`--board` names another, and without it a ticket on another board is not in
them at all.

`show --for-lane` already assembles the lane prompt, the bounded input, the
model tier and the outputs the lane owes back. Do not write a brief of your
own and do not paraphrase the lane prompt — hand the worker the lane name and
let it read the same thing you did.

Then, per lane:

1. **Claim first.** Other sessions read this board.
2. **Start one worker on exactly one lane**, in its own worktree (in
   conversational mode, in the checked-out directory — see `--no-worktree`
   below):
   `/jaira-role-lane <id> <lane>` — every lane, testing included.
3. **Wait by the transport's own signal.** Never re-ask a worker whether it is
   done — the answer costs a turn and tells you nothing the board will not.
4. **Read the outcome off the board, not off the pane.** `jaira show <id>
   --json`. The pane is for diagnosing a worker that failed.
5. **Move the ticket**, then take the next lane.

A review loop — critique, optimize, a failing test lane — sends work back to
in-progress and repeats until it has nothing left to say. Run it to silence. Do
not shortcut it because the worker sounded confident: the loop ending is the
evidence, its tone is not.

**A ticket on the short path** (`short_path: bugfix` in `jaira show <id> --json`)
has fewer lanes: `next_lane` goes past what `not_checked` names, and where that
names the bug hunt you start none. Read the lane off the board after every
move: a change that grew too big, or a review that found a blocker, puts the
ticket back on the full path (`left_short_path` in the move's `--json`), and it
may be in another lane than the one named. Carry on from there, and never set
the short path again.

### The bug hunt runs inside testing

The `testing` lane starts the bug hunt itself — a background agent beside its
tests — and owes `hunt-verdict` beside `test-verdict`. You start no hunter of
your own: the testing worker does it as its prompt says. A `bughunt: change:`
finding sends the ticket back to `in-progress` like a failed test, and that
lane's worker reads the notes as its brief; a `pre-existing` one never does.

**A board whose testing lane does not owe `hunt-verdict`** — no testing lane at
all, as on a board fresh from `jaira init`, or an older one not yet updated —
still gets its hunt, from you. Read it off the ticket's own board:
`jaira show <id> --for-lane testing --json` lists the lane's outputs under
`produces`; no `hunt-verdict` there, or exit 2 with `no_such_lane`, means the
hunt is yours. Then, when `not_checked` does
not name the bug hunt, the ticket changed
code (anything outside `.jaira/`) and the next lane is the fresh one, or a
lane a person owns, start one more agent before you move it there, with the id
and nothing else:

    Agent(subagent_type: "claude", prompt: "jaira-role-bughunt for <id>. Read that skill first and nothing before it: it says what to read.")

Which reading is due says `jaira hunt <id>`, not you: the whole change once, then
only each correction, and one closing hunt over everything if any hunt found a
blocker. Start one while it says `first`, `fix` or `closing`; at `limit` ask the
teamlead, without one the person. The closing hunt of a change that touches
permissions, secrets, or what leaves the repository or the machine has a second
hunter, started before it and alone: the same line with `<id>, secrets only`.

A `change` finding that is a blocker sends the ticket back to `in-progress`, and
its correction is read before the ticket leaves; a `pre-existing` one goes to
the person as a note when it is the ticket's own subject, or into a ticket of
its own with `--follows <id>` when it is not. Where `jaira boards` lists more
than one board, pass `--board <name>` too: the board its subject belongs to, not
the one the ticket it follows is on.

## Transports: a tab if Herdr is here, otherwise fall back

```bash
{ test "${HERDR_ENV:-}" = 1 || test -n "${HC_TERMINAL_ID:-}"; } && echo herdr
```

Say which one you took. The human needs to know whether the workers outlive you.

1. **Herdr, one new tab per worker** — `HERDR_ENV=1`, or `HC_TERMINAL_ID` set
   by Herdr App, whose `hc` the scripts drive through `herdr-hc.sh`. This is the answer whenever
   Herdr is here, for every lane, short ones included. Not a split pane: a tab.
   A split divides the screen the human is reading; a tab is a worker they can
   open when they want it and ignore when they do not, and the label tells them
   which ticket and lane it is without opening anything.

   Never reuse a tab. One worker, one tab, created for it and **closed as soon
   as its lane is finished and you have read the result off the board** — not at
   the end of the ticket. Two tabs per ticket is the steady state: you, and the
   lane running now. A finished worker's tab left open is eight tabs by the end
   and a human guessing which one is live.

   A second worker in a tab that still holds the first one's scrollback is how
   two lanes get read as one.

   **Start the worker with `scripts/spawn.sh`, beside this file. Do not
   assemble the sequence yourself.** It takes `<slug> <ticket-id> <lane>
   [repo-root]`, finds or creates the worktree, opens a labelled tab, starts
   `claude` in it, waits for the state hook to report idle, types the lane
   command and presses enter. It prints the pane id.

   One lane name is not a lane: `dispatch` types `/jaira-dispatcher <ticket-id>`
   into the tab instead of `/jaira-role-lane <ticket-id> <lane>`. That is how a
   teamlead starts a dispatcher in a tab of its own — the same script, so there
   is no second one to drift from this one. You do not pass it yourself; you are
   what it starts. It types `/jaira-dispatcher <ticket-id> --parent <session>`,
   `<session>` being the session that ran it — or the one `--parent` named —
   as a `uds:` address, and that is where your questions go — see "How you
   ask".

   `--no-worktree` before the slug starts the worker in the repository
   directory itself instead — no worktree, no branch of its own. (`JAIRA_NO_WORKTREE=1`
   in the environment does the same, for a machine that always wants it.) The
   slug is still required and then goes unused — it names a worktree, and with
   this flag there is none.
   Take it in exactly three cases: the person asked for it, the work is one
   lane long and belongs on the branch that is already checked out, or the
   ticket is in conversational mode — there the person reads the diff after
   every increment, and they read it in the directory they already have open,
   not in a worktree they have to go and find. It gives up the one thing the
   worktree buys: with it set, two workers share a directory, so never run a
   second one anywhere while such a worker is live. The running critique is the
   single exception, and it is one because it only reads: nothing it does can
   collide with the worker writing beside it.

   Two things it saves you from, both seen on 2026-09-14, when two dispatchers
   out of three never got a single worker into a tab:

   - Calling `claude --permission-mode ...` yourself is refused by the
     permission classifier as "Create Unsafe Agents". spawn.sh never does it:
     the tab starts `claude`, so the classifier sees a `herdr` call and no agent
     being created, and no permission mode is needed at all.
   - `command -v herdr` answers the wrong question. On WSL the binary is
     `herdr.exe` under `/mnt/c` and is not in `PATH` under that name.
     `$HERDR_BIN_PATH` is the reliable answer, and spawn.sh already reads it.

   If you have to go around the script, run `herdr --skill` first rather than
   working from what this file remembers about the command surface, which
   drifts — and keep `--no-focus`: you are starting work, not stealing the
   human's screen. Keep `--workspace "$HERDR_WORKSPACE_ID"` too: without it
   Herdr chooses the workspace itself, and the worker can open in a window you
   are not looking at.

   On WSL, prefer the tab and pane surface over `herdr agent start` /
   `agent prompt` / `agent wait` — those refuse a WSL pane, because they resolve
   the foreground process as `wsl.exe`.

   To run a lane and be woken when it ends, start `scripts/run-lane.sh
   [--no-worktree] <ticket-id> <lane> [repo-root]`, beside this file, with
   `run_in_background`. It starts the worker through spawn.sh, waits until the
   ticket has been in the lane and left it — so starting it before you move
   the ticket in is fine — and the worker has finished its turn, prints the
   outcome and closes the tab. A finished worker reports `agent_status`
   **`done`**, not only `idle` — a wait loop that checks `idle|blocked` alone
   never returns, and the board stands still all night with the tab open. One
   background call per ticket, so each one wakes you on its own. Exit 4 means
   the worker sits at an approval dialog: report it, the tab stays open. Exit 3
   means it timed out and the worker is still running: look at its tab, do not
   start a second one. Exit 5 means the worker stopped on a question and its
   tab is closed: carry the question up as "How you ask" says, then run the
   lane again. Exit 6 (`no room`) means nothing was started: run the lane again
   in ten minutes, never with `--force` of your own. Exit 1 means the start
   failed: read stderr, a tab may be open already.

2. **Peer sessions** — no Herdr, but `ListAgents` shows live peers. You cannot
   start one; the human does, in its own worktree. Delegate with `SendMessage`
   and hear back with `notify_when_idle: true` rather than polling. `ListAgents`
   only sees peers on this machine's socket, which can be fewer than are
   actually running.

3. **Subagents** — neither of the above. `Agent` per lane, with `model` and
   `effort` from that lane's `--for-lane` payload (leave out what is empty, and
   for a full id pass its family, `sonnet` for `claude-sonnet-5-6`; `Agent` takes
   no other). When you run on `worker_model` of `jaira roles list --json` and a
   strong lane names no model, pass `model: opus`: without one the agent gets
   yours. run-lane.sh and spawn.sh already pick them under Herdr. They die with
   you, and so does their work in flight, so say that upfront and do not start a
   second ticket on them.

None of the three is a way around a permission you were refused. A worker doing
what your own session was denied launders that decision — route it back up.

## A human typing in a worker's tab is not a fault

The person can open any worker's tab and talk to it directly — correcting a
layout, changing their mind about wording, steering work that could never have
been right from one prompt. Visual work is like that; it is not a worker going
wrong.

So: keep waiting on the board. Do not kill a worker because its transcript
stopped looking like the lane you gave it, do not start a second worker for the
same lane, and do not ask the person what they just did. The lane is finished
when the board says it is.

The one thing you owe afterwards: whatever was settled by hand in that tab has
to reach the ticket, or the next round undoes it. If the worker did not record
it, `jaira note` it yourself before moving on.

## Where a worktree goes

One per ticket, and all of them in one place beside the repository — never
inside it:

```bash
root=$(git rev-parse --show-toplevel)
dir="$(dirname "$root")/.worktrees/$(basename "$root")-<TICKET>"
git worktree add "$dir" -b <branch> <base>
```

Derive it, do not write a path of your own: where someone keeps their
repositories is their business, and a hard-coded directory is right on exactly
one machine.

**Not under the repository itself** — not `.claude/worktrees`, not anywhere else
inside it. A worktree there is a second full copy of the sources at a path that
looks like the real one, holding a *different branch*. `rg` honours `.gitignore`
and walks past it, but `grep -r`, `find` and `ls -R` do not, and agents use all
of them. The failure is silent: a worker searches, gets two hits, reads the one
from someone else's branch, and believes it. Not an error — a plausible wrong
file.

Siblings outside the repository cannot do that: a search from the repository
root never leaves it.

## One worktree per ticket

Two workers must never share a directory. On a project with a container stack
they also need distinct project names and ports. `scripts/spawn.sh` hands each
new worktree a port offset no other worktree holds, but only to the
repository's own `.jaira/worktree-setup`, which names the stack and spreads the
offset over its ports. Without that script a worktree gets no `.env` and no
ports of its own.

Only remove a worktree or close a pane you created yourself, and a worktree not
before its ticket is in `done` — not when the work is committed, and not when
the branch is pushed. You never see the pull request: opening it is the human's
call — or `/jaira-role-pr`'s, on a board whose `.jaira/pr` says `agent`, once
every ticket on the branch is in done (in signoff, where `.jaira/pr-when` says
signoff) — and it can come long after your last worker has finished. A board
whose `.jaira/pr` says `none` has no pull request at all: `/jaira-role-pr`
lands the branch on the default branch once every ticket on it is in done.

**Your own tab closes only through `close-tab.sh`.** Do not keep working to
stay useful — a dispatcher whose ticket has reached a human lane is finished.
Write the report onto the ticket and print the short one, as "Report" says,
and stop. Started with `--parent`, send the short one there with
`SendMessage`, and once it has taken it make this the very last call of your
turn:

```bash
jaira-dispatcher/scripts/close-tab.sh --parent <session> <ticket id>
```

In done it closes the tab; in signoff or another person's lane it keeps it
while the prompt cache is warm (`kept <ticket>: cache warm until HH:MM`), and
`reap.sh` closes it once that window is over or the ticket is done. It closes
or parks the tab only when the ticket sits in a person's lane or in done, has
no open question and the worktree holds nothing `uncommitted.sh` counts — it
lets through only new or changed ticket and milestone files under `.jaira/`, so
a changed lane, tag or logbook file keeps the tab — and nothing `busy.sh`
sees still runs there (a job, a one-off container, a `jaira-busy` lock);
otherwise it prints
`kept <ticket>: <reason>` and the tab stays. A message that did not reach the
parent means no `--parent` here: the report is then in your tab. Without a
parent you never run it — the person reads you in this tab.

## Before anything is pushed

Whoever pushes the ticket's branch — a worker of yours or `/jaira-role-pr` —
runs the project's own CI gates locally first, as `jaira-worker` describes under
"Before you push". Put that line into the brief of the worker that pushes, and
do not report a pushed branch as ready without its gate result.

Where `jaira roles list --json` says `tests: affected`, those gates are the
tests `tests_rule` there names. The whole suite is `/jaira-role-pr`'s or the
teamlead's, once, before the last ticket is accepted: until it or CI is green on the branch's last commit,
report the ticket as `whole suite: not run yet`, never as finished.
Under `tests: ci` nobody starts the whole suite here, and no lane waits for it:
report `whole suite: runs in CI`. The merge waits for that run.

## When to stop and hand back

Stop and report the moment any of these is true:

- the ticket reached a lane a person owns (human, signoff) — you may deliver
  into one, never out of it. `human` is only for something that waits for the person: a
  question, a task they have to do (`--kind task`) or something they have to
  confirm that they know (`--kind info`). A ticket with nothing of that follows `next_lane` past it to the model review, and
  the person sees it once, in signoff
- a worker is sitting at an approval dialog. Read its output, report what it is
  asking, and never answer for the human
- **the same lane sent work back three times** — unless the standard answer
  settles it. The rule is `jaira-worker`'s, under "The third send-back", and
  holds for you unchanged: once per ticket you write the
  `decision (worker <date>):` note, clear the lane worker's `question`, set
  `back-count=0` and start in-progress again. Ask instead when the ticket
  already carries such a note, when the correction changes what the product
  does, or when a criterion a person decided would go or get weaker.

  To ask, hand it to the session that started you when you were started with
  `--parent`, which is the teamlead and decides first; to the person only
  without one, or when `SendMessage` cannot reach it. With a parent the ticket
  stays in its lane with `jaira set <id> question="<...>"`, never in `human`:
  the teamlead moves it there when it takes the question to the person.

  Hand it over as a decision they can take in one word. Three lines: the third
  round's findings, verbatim; whether the definition of done is wrong or the
  loop reads deeper every round without ending, and why; the one thing you
  would do. Then ask for yes or no as a choice — see "How you ask" above — and
  wait. You may not act on your own recommendation, however healthy the loop
  looks from inside
- a worker touched a file outside its worktree, or outside its lane

A ticket a person gives back from there comes to you again by itself: a line
starting `continue <ID>:` is typed into your tab, or a new dispatcher starts on
the same branch. It is `jaira worker continue <id>` that does it, on whichever
computer you run. Read the ticket again, the newest notes say why, and carry on in
the lane it is in.

## Do not swallow what the human should hear

Report **per lane**, not only at the end. When a lane finishes, write one line
before starting the next: the lane, and the single thing a person would want to
know from it. A decision taken, a surprise found, a number measured. Started
with `--parent`, that line is a `jaira note`, never a message: the parent gets
a `SendMessage` for a question, a `needs you:`, a failure you cannot get past
and the report at the end — each one costs it a whole turn.

A dispatcher that stays silent for eight lanes and then summarises has eaten
everything the human could have reacted to while it was still cheap to react.

If the lane produced nothing a person needs, say the lane is done and nothing
else. Silence is the exception you state, not the default.

## Handing it on for acceptance

When your ticket reaches a human lane and its `review-check` asks a person to
try something in the app, hand it on before you stop:

    /jaira-role-acceptance <id> [<id>...]

No page while the person is away and lets the teamlead accept: `jaira mandate
--json` says `"acts": true`. Then nobody opens it; make one only when the person
asked for it.

Pass every ticket of the same change that is already waiting in a human lane —
a large fix carried as several tickets is one acceptance page, not several.
Say which language the person was spoken to in. A `note:` line in the
review's `review-gaps` reaches the page as a candidate; you never create a
ticket from one, the person does. The acceptance role answers in
three lines; its link goes into your `needs you:` line. Reading the person's
marks back is not yours: that comes later, from whoever the person tells.

## Report

Three lines at the end, on top of the per-lane lines — **onto the ticket**, as
one note, not to the parent:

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

What you hand back — to the parent with `SendMessage`, or as your final answer
— is the status line, in exactly the format `jaira-worker` describes under
"Report", with at most one line above it when something waits for a person:

```
needs you: <what, in one line — the decision, the question, the acceptance link>
jaira: <ID> <from> -> <to> · branch: <branch> · commits: <first>..<last> (<n>) · gates: ok|red|none · notes: <n> · verdict: <text>
```

`gates` is the result of the gates the worker that pushed ran (see "Before
anything is pushed"); `<from>` is the lane the ticket was in when you took it.

Nothing else goes up: no lane list, no diff summary, no copy of the note. The
teamlead holds a dozen such reports in one session and reads `jaira show <id>`
when it wants more. Nothing open: no `needs you:` line at all. Started by a
person directly in your tab, print the three lines above it too.
