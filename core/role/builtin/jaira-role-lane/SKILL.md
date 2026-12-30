---
name: jaira-role-lane
description: "Work exactly one jaira lane of one ticket, then stop. Invoked as /jaira-role-lane <ticket-id> <lane>, normally by a teamlead session. Use when handed a single lane to carry out and nothing else."
---

# One lane, then stop

Arguments: `<ticket-id> <lane>`. Without both, say what is missing and stop.

Started by `jaira-worker` rather than `jaira-dispatcher`? Then wherever this
file says "the dispatcher", it means that worker — it started you, it carries
your questions up, and it is the one writer beside a critique that only reads.
When a worker starts you for a lane marked fresh context (`context: fresh` in
the `--for-lane` payload), it worked every lane before yours itself. You have
seen nothing of that work, and that is the point: judge it from the board
and the diff alone, and do not ask the worker what it meant.

The lane's instructions are not here — the board carries them. Read first, and
write nothing at all until you have — `jaira claim` included, writing as it does
your name onto the ticket. Two reads, in this order:

```bash
jaira show <ticket-id> --json
jaira show <ticket-id> --for-lane <lane> --json
```

The first carries the ticket's `status`, and on a ticket in conversational mode
that is what decides whether you are the worker that writes or the critique
running beside it, which writes nothing — but only when you were started on
`critique`. Started on any other lane you are that lane and you write, whatever
the `status` says. Only that JSON has the field — the `--for-lane` one does
not, so it cannot tell you. Read it here, before the `jaira claim` below, and
read it once: the section below says why a second read gives the wrong answer.

The second gives you the lane prompt, the bounded input, the outputs the lane
owes back, and the `mode` key the section below turns on. Are you the lane that
writes? Then follow it, produce exactly those outputs, and nothing beyond them.
Are you the critique running beside the work instead? Then that prompt is
something to read and not an order: the critique lane's own prompt tells you to
`jaira set <handle> review-summary=…` and to `jaira move`, and those are the
writes the section below takes away from you. Read it for what the lane is
meant to judge, and leave its outputs to the dispatcher that started you.

A lane that writes follows the payload's side-effect keys too. When it carries
`skill`, start that skill with the lane's prompt as the extra instruction; with
no skill tool, read the SKILL.md at `skill_path` and follow it the same way. A
non-empty `run` is a repository script: run that line once, from the repository
root. `script_done: true` means it already ran for this round, so do not run it
again. When `receipt_required` is true, record the result with
`jaira receipt <id> <result>` before you move on.

Does your lane judge that payload's diff? The ordinary `critique`, `testing`
and `review` lanes do — and the payload names what it was built from. Its
`commits` field lists the SHAs the diff covers and `commits_source` says where
they came from: the diff is the ticket's whole committed history, not a slice
of it, and whenever there is uncommitted work it is in front of you too, in a
key of its own — `worktree_diff`, never mixed into `diff`. `commits_source`
then ends in `+worktree`, or is plain `worktree` on a first round that carries
no commits at all, so a lane that changed no code and a conversational ticket
that has not been committed yet are both there without your going to look. That
half is repo-wide and not ticket-wide — `worktree_diff` carries every
uncommitted change in the repository except `.jaira/tickets` and anything
`.gitignore` covers, because git is asked for untracked files with
`--exclude-standard`, and on a board `jaira init` gitignored and `jaira share`
has not yet freed that is the whole of `.jaira/`; so work that has
nothing to do with this ticket arrives in it beside yours, and nothing can tell
the two apart, because nothing knows which files a ticket owns. The
one commit that escapes is a commit that neither names the ticket id
nor touches its file; that is what the rule "every commit names the ticket id"
is for, and you can see it by counting `commits` against
`git log origin/HEAD..HEAD --oneline`. That count proves the LIST is whole, not
the diff: a payload that also carries `commits_unavailable` names shas that are
counted in `commits` but whose patch git could not produce — in the diff they
are a bare `(not available locally)` line. Are any there? Then the number agrees
and the diff is still a slice, and what you judge is short by those commits.

Are you the lane that writes? Then take the ticket and finish the step
yourself. The critique running beside the work does none of the following — it
reads, and reports what it finds to the dispatcher that started it:

- `jaira claim <ticket-id>` — before you work it; other sessions read this board
  too. Not if the read above made you that critique: claiming is the first
  thing it must not do, because the name it writes is the one the implementing
  worker needs. `2>/dev/null || true`: a ticket already claimed by you is not
  an error worth stopping for
- `jaira dod <id> <n> --doing|--done` as you go, not at the end
- `jaira note <id> <text>` at every pause — dead ends, why this and not that.
  A killed session never gets a turn to write anything down.
- `jaira move <id> --to <next-lane>`, with `--what … --why … --resolves …` only
  from the lane whose outputs name them (in-progress). Every later lane reads
  the outcome as its input: it moves without them, and a move that would
  replace the outcome is refused
- every move carries `--executed-by "<your model> <effort>"`: your model id
  without `claude-`, as your system prompt names it, and what
  `echo $CLAUDE_EFFORT` prints, as in `sonnet-5-6 high`. It leaves the note
  `worked: <lane> on ...`, by which a person compares models
- the ticket's code lives in a second repository? Add `--commits-from <dir of
  that repository>` to the move, or its commits stay off the ticket
- **did you change code?** Then commit it: `git add` the files you changed by
  path — never `-A`, another session may be working in the same worktree — and
  name the ticket id in the commit subject, `fix(A3K9QP): …`. That handle is what
  jaira derives the ticket's commit list from; without it the move into the last
  lane is refused. The ticket file is not yours to write or stage: it is a copy
  of the ticket's ref, and jaira's git hook puts it into the commit. `git show
  --stat` lacks it on a shared board? Run `jaira export <id>`, which stages it,
  and let your next commit with code take it along. On a board without a remote
  the file is the ticket itself: `git add` it by path with the code.
- **did you change no code? Then commit nothing.** A lane that only left a note
  and a lane change has nothing to show a reviewer, and a commit for that alone
  turns the branch history into one entry per lane with the actual work buried
  in it. What you wrote is on the ticket's ref; the next commit that carries code
  takes it along; if no further code commit follows, the commit that files the
  ticket away with `jaira logbook <id>` carries its final state.
- **the version and the changelog** belong to whoever the board says:
  `jaira roles list --json | jaira json get release`. `teamlead` — the
  board's `.jaira/release` says so — means you touch neither: no version
  field (`package.json`, `pyproject.toml`, `Cargo.toml`, a `VERSION` file), no
  changelog entry, no tag. The version is set once, when the release is cut,
  and a bump in every ticket conflicts with every other ticket merged into the
  same build. It outranks a line in the repository's instructions that asks
  for a bump per change: the board was set this way on purpose. `worker`, the
  default, means the repository's instructions decide, as before
- **format only the files you changed.** Hand the formatter your own paths —
  `git diff --name-only --diff-filter=d HEAD` and your new files from
  `git ls-files --others --exclude-standard` — never a task that formats the
  whole tree (`task code:format`, `ruff format .`, `npm run format`). A
  whole-tree run rewrites files nobody on this ticket opened, and every one of
  them is a conflict with somebody else's branch

## Is this ticket in conversational mode?

The same `show --for-lane --json` you already read carries a `mode` key beside
`model_tier`. Read it there — not out of the line that started you, which is
gone the moment your session is.

Empty is the normal case and everything above stands unchanged.

`conversational` means a person asked to read along while this ticket is
built. Two things change, and only these two:

**1. Are you the critique that runs beside the work? Then write nothing.**

In this mode the dispatcher starts a second worker on the same ticket at the
same time — `/jaira-role-lane <id> critique`, while the implementing lane is
still running — and that worker reads only. Tell which of the two you are from
the ticket, not from the line that started you, which is gone the moment your
session is: the `status` in the `jaira show <id> --json` you already read at the
top of this file, before you wrote anything.

Both halves have to hold: your lane argument is `critique`, **and** the
ticket's `status` is something else. Anything else is the lane the ticket is
actually in — work it as written above and below, including the ordinary
`critique` lane on a ticket whose `status` already says `critique`. The
dispatcher starts every worker before it moves the ticket into that worker's
lane, so a lane argument that merely differs from the `status` is the normal
case and says nothing; `pre-process` on a ticket still in `todo` is a
`pre-process` worker that claims, works and moves, not a silent reader. Only
`critique` beside a `status` that is not `critique` is this critique. Then
read, and hand every finding to the dispatcher in the moment you have it —
and write nothing at all: no `jaira claim`, no `jaira dod`, no `jaira note`, no
`jaira set`, no `jaira move`, no `review-summary`, no commit. Everything
this file tells a worker to write is off, claiming the ticket included. Exactly
one place writes those, and it is the dispatcher that started you.

**Read it once, and do not read it again.** The status moves under you: the
implementing worker ends its lane with `jaira move --to critique`, and from that
moment the ticket's status equals your lane argument. Ask a second time and the
answer flips — the running critique takes itself for the ordinary critique lane
and writes the `review-summary` the dispatcher is about to write, which is the
two writers on one field this whole point exists to prevent. So the first read
decides, and nothing later un-decides it.

That leaves one gap, and it has a rule of its own: if your session is restarted
or compacted and you can no longer tell from your own context which of the two
you were started as, **you are not the one that writes.** Say so to the
dispatcher and let it answer — it knows, it started you. Asking costs one line;
guessing wrong costs a second `review-summary` written over the first.

**What you judge is in the payload, and it is the `worktree_diff` key.**
The `--for-lane critique` payload you read at the top carries the uncommitted
work in a key of its own, beside `diff` and never inside it:

- `diff` is the committed history — the earlier rounds, finished, already
  judged, not yours.
- `worktree_diff` is the work running beside you, and that is your judgment
  object.

The worker beside you commits at the end of its lane, in this mode as in any
other, so a short lane can be committed before you read anything, and its
work is then in `diff` and not in `worktree_diff`. Do not go looking for it:
say to the dispatcher that the worktree held nothing to judge, and stop. The
critique lane that follows judges the whole committed diff, so nothing goes
unread — the early look is lost, not the review.

Read the key, do not search the text for a boundary. There used to be one, the
line `uncommitted work in the working tree` inside `diff`, and it could not be
told apart from a commit-message line quoted inside a patch: on one ticket's
payload it occurred nine times, the first of them some nine hundred lines above
the real split. Two keys cannot be confused that way, and there is no marker
left to look for.

On the first round `diff` is empty, because there are no commits yet, and
`worktree_diff` is everything there is. Read the two keys the way the payload
writes them: `diff` is always present and is an empty string when there is
nothing committed, while `worktree_diff` is left out entirely when the working
tree has nothing to show — so test `diff` for content and never for absence.
That sentence is about `diff` alone: `worktree_diff` is the other way round,
and the absence of the key is exactly what you test it for.
`commits_source` says which halves are there: it ends in `+worktree` when the
uncommitted half is present, and on the first round it is plain `worktree`.

`complete: false` on that first round is still normal, but not because the diff
is missing — it is not. The critique lane also requires `outcome-what` and
`outcome-resolves`, and those are written by the worker beside you when it ends
its lane. So: do not wait for the payload to fill, and do not report that you
had nothing to read.

One case leaves you without that half, and the payload names it: a
`worktree_error` key means git could not read the working tree, so there is no
`worktree_diff` at all however clean `commits_source` looks. That is when
you fall back to reading the disk yourself:

```bash
git status --short -- :/ ':(exclude,top).jaira/tickets'
git diff -- :/ ':(exclude,top).jaira/tickets'
git diff --cached -- :/ ':(exclude,top).jaira/tickets'
```

`git diff` is the work in progress, `--cached` anything already staged, and
`git status --short` the new files neither of them shows — read a `??` line's
file with `cat`. The pathspec is what keeps that readable: the worker beside
you may rewrite the ticket file with every `jaira dod` and every `jaira note` —
on a board without a remote the file is the ticket — and without it you get hundreds of lines of the ticket's own prose around the few
lines of code you came to judge. `:/` is the repository root and `,top` anchors
the exclusion there, so all three commands say the same thing from any
directory.

The goal, the definition of done and the notes in the same payload are the
ticket as it stands right now — the critique prompt asks for the notes before
anything else, and they are what says which findings are already closed. They
stay the measure. The one thing neither they nor the diff carry is what the
implementer has written onto the ticket since the payload was built: read that
with `jaira show <id> --json`, not out of a diff.

Report and stop. A running critique does not sit waiting for more work after it
has handed over its findings — it is done, and the dispatcher starts whatever
comes next.

This does not touch the ordinary critique lane: there the ticket's status is
`critique` at the moment that worker first reads it, and its lane argument is
`critique` too — the two match, and it writes its `review-summary` and moves the
ticket as always.

**2. Show the code after every definition-of-done item, not at the end.**

Work one item, then run **both** of these:

```bash
git status --short -- :/ ':(exclude,top).jaira/tickets'
git diff -- :/ ':(exclude,top).jaira/tickets'
```

The pathspec is not decoration either. On a board without a remote the ticket
file under `.jaira/tickets/` is modified from your first `jaira dod` onwards and
stays so for the rest of the lane, so a bare `git status --short` is never empty again: every later
item would pause, and what you would put in front of the person is the ticket's
own diff. Excluding that one directory is what keeps "no code, no pause" true
after the first item. `:/` is the repository root, so both commands say the same
thing from any directory.

`git diff` alone is blind to a file that does not exist in the index yet, and a
definition-of-done item made of one new file — a new test, a new package — is
the common case, not the corner. Take the empty diff as "nothing happened" and
that item passes the person by in silence, which is the one thing this mode is
here to prevent. `git status --short` is what sees it: an untracked file shows
there as `??`.

Both empty? No pause — a documentation item or one that only describes a check
produces no code, and pausing on it makes the mode slower than typing the change
by hand.

Otherwise pause. Show the diff itself, not a summary of it, and for every `??`
line show the new file's contents as well (`cat <path>`, or
`git diff --no-index /dev/null <path>` if you want it as a diff). Put it beside
the `--proof` you just recorded for the item, and wait for the person before
building anything on top of it.

Do not reach for `git add` to make the file visible — not even `-A -N`. Another
session may hold the same worktree, and this mode in particular runs the worker
in the checked-out directory rather than one of its own.

Late is the expensive time to disagree with a shape. That is the whole reason
the mode exists.

The mode does not take the commit away from you. Commit by the ordinary
rules, at the end of the lane — ticket handle in the subject — and not item by
item: until then the lane's work stays in
`worktree_diff`, where the critique beside you reads it. A commit line handed back instead left the ticket's
commit list empty until the person pasted it, and the move into the last lane
was refused meanwhile. A lane that changed no code commits nothing, in this
mode as in any other.

## You never ask the person yourself

Not with `AskUserQuestion`, not in prose in your pane. A worker runs in a tab
of its own, and a question asked there is one the person has to go looking
for. Questions go up the chain — to the dispatcher that started you, and from
there to the one session the person actually talks to.

A decision you cannot take from the ticket, the code or a sensible default
goes onto the ticket, and then you stop:

1. `jaira note <id> <text>` — the question, then two to four options as a
   numbered list, your recommendation first, each with a one-line trade-off.
   The note is what survives your tab dying.
2. `jaira set <id> question="<the question in one line>"` — this is what the
   dispatcher's wait notices. Leave the ticket in your lane; do not `jaira
   move` it, and do not move it into `human` either.
3. Report the same numbered list as the last thing in your pane, with only
   the status line (see "Boundaries") below it, and stop. Do not pick an
   option yourself because nobody answered.

The answer comes back as a `jaira note` on the ticket, and the lane runs again
in a fresh worker that reads it there.

The third send-back from one lane is such a decision too. Where the lane's
prompt or a `max_rounds` refusal tells you to move the ticket to `human`, do
the three steps above instead: the dispatcher and the teamlead above it decide
first, and only they take it on to a person.

A question about your role — which of the two critiques you are, see above —
is not one of these: only the dispatcher knows that answer, and the person does
not. You have no line to the dispatcher, though — nothing tells you its name.
So write it as the last line in your pane, with only the status line (see
"Boundaries") below it, set no `question` field and no note, and stop. The
dispatcher reads your pane when its wait comes back without the lane having
moved.

## A lane with several agents

When the lane you were handed says `agents: N` above 1, its prompt is run by N
agents, not one. jaira cannot tell whether a lane changes code, so you decide it
from the prompt:

- **The lane changes code** (it edits, implements, cleans up): run the agents one
  after another — agent 1, then 2, then 3 — each on the previous one's result,
  never two at once in one worktree. The last one's state is the lane's result.
- **The lane only reads** (it judges, reviews, tests): give each the same bounded
  input and run them in parallel. Run `free -h` before each start; under 2 GiB
  available, run them one after another, and never more than 4 at once. When they
  are all done, unite the findings: check each against the code, drop the
  duplicates and the wrong ones, and write ONE result and ONE verdict to the
  ticket, not one per agent. Do not count votes; a finding only one agent made
  stands when the code shows it.

Whether N agents make sense on a lane is the person's call, not yours.

## Tests, builds and npm runs

Every one goes through `jaira queue run`, without exception, and so do those of
every agent you start: with `--as suite`, `build` or `browser` when it is heavy,
without `--as` when it is quick, which then starts at once. Only a formatter or a
linter of one file is run directly. One beside the queue is counted by nobody,
and memory that is full ends sessions. A container runs outside the queue,
whatever started it, so it needs a limit of its own: `docker run --memory 2g
--oom-score-adj 900 ...`, or `mem_limit` and `oom_score_adj` in a compose file.
Without them Linux ended the sessions on 2026-12-28 and left the containers that
had filled the memory.

## Probes and test builds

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

## Boundaries

- **This lane only.** A problem you spot outside it is a `jaira note` or a new
  ticket, never a fix you slip in. The lane you were given is the deliverable.
- **Your worktree only.** `git worktree list` first; if you are not in your own
  worktree, say so and stop rather than touching what another session holds.
- A lane a person owns — `human`, `signoff` on the default board — is one you
  deliver into and stop at. `human` takes a ticket only with an open question
  (`--question`); with nothing to decide, move on to `next_lane` from `jaira
  show <id> --json`, which passes it by.
- When you are done, report in three lines: what changed, what the next lane is,
  what is still open. A teamlead reads your pane, so the last thing on screen
  should be that summary and not a wall of diff.
- Then one line more, always the last line of the report, in exactly the
  format `jaira-worker` describes under "Report" — the jaira-cockpit shortens
  a report to this line alone and shows only the ticket id when it is missing:

  ```
  jaira: <ID> <from> -> <to> · branch: <branch> · commits: <first>..<last> (<n>) · gates: ok|red|none · notes: <n> · verdict: <text>
  ```

  `<from>` is your lane, `<to>` the lane the ticket sits in when you stop —
  the same lane when you stopped on a question. `gates` is what you ran
  before a push, `none` where you pushed nothing; `verdict` is the outcome
  your lane produced (`review-verdict`, `test-verdict`, the critique's
  summary in a few words). A value you do not have is `-`, never a missing
  key. It comes after everything else, a question's list included. The
  critique beside the work writes no such line: it moved nothing.

## A shipment

Handed several ids of one shipment (`ships_with` in `jaira show <id> --json`)
for one lane, as a review is: read their common change once, then do the lane
for each ticket on its own - its own definition of done, its own outputs, its
own move. A finding that concerns one ticket goes on that ticket.
