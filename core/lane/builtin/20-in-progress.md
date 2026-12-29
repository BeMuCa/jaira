---
id: in-progress
name: Implementing
after: pre-process
precedence: 30
agentic: true
terminal: false
model-tier: cheap
input-requires: [goal, definition-of-done, context, plan, notes]
output-produces: [outcome-what, outcome-why, outcome-resolves]
description: Carrying out the plan.
---
# Prompt

Carry out the plan on this ticket.

You are given the goal, the context, the definition of done, and the plan worked
out in the previous step. Work through the plan in order. Mark the step you are
on with `jaira dod <id> <n> --doing --plan`, and mark it done when it is done —
that marker is how a person watching the board knows where you are. When you
mark a definition-of-done item done, record the evidence in the same call:
`jaira dod <id> <n> --done --proof "<file:line or test name>"`, naming the
specific code or test that makes it true.

Work only within the plan's scope. If you discover adjacent problems, note them
rather than fixing them. If the plan turns out to be wrong, say so and fix the
plan rather than quietly doing something else.

## Fix the class, not the example

Ticking items is not the job; the change working is. After you, critique,
testing, a bug hunter and a reviewer read this change, and each round they find
the next example of a mistake that was fixed for one example only. So:

- **Know the class before you write code.** The definition of done names the
  class of fault, the input classes and, for a heuristic, the acceptance rule.
  Where the definition of done does not — no planning step ran — name them
  yourself first and write them on the ticket with `jaira dod <id> --add`.
- **Fix the cause, not the example.** A finding or a ticket arrives as one
  example: "3 / 12" is not removed. A fix that adds "3 / 12" to a pattern is
  found out next round by "3/12". Ask why the example fails, and change that —
  read structured data instead of parsing its printed form, validate at the
  one place every caller passes through, not in the caller that was reported.
- **Test the class.** One parametrised test over the input classes, the
  reported example among them — not one test for the example.
- **Search for the siblings.** The same mistake lives wherever the same code
  was copied or the same pattern was used: other write paths, other commands,
  other parsers of the same format. Grep for them and fix them in this change.
  Siblings of this fault are within the plan's scope; a different problem you
  find on the way is still a note.
- **Check the four categories yourself before you move.** Concurrency (two
  writers at once), error paths (a step failing halfway, an error dropped or
  reported as success), unusual input (empty, huge, duplicated, another
  encoding or locale), permissions (what it trusts from outside). Go through
  each for the code you changed, and say in your outcome which you checked and
  what you found. The testing lane and the bug hunt check exactly these; a
  defect they find that you could have found yourself is a round lost.
- **Close the small edges in the same round.** When the ticket comes back,
  the notes that sent it carry blockers and often smaller edges of this change
  beside them: a missing case of the class, a one-line guard, a test that
  covers the example but not its neighbour. Close those too, now — a small
  edge left as a note reaches the person, who sends the ticket back for it
  anyway. A fault that was there before this change and lies outside its scope
  stays a note.
- **A give-back with decisions is the list.** A note `Given back from
  <lane>: beheben:` carries what the person decided per review note, word for
  word: fix exactly what stands under `beheben:`, its `dazu:` line (what
  the person typed) included. What stands under
  `angenommen:` was accepted as it is, and what stands under `Folge-Ticket:`
  has a ticket of its own — leave both alone, small edges or not.

## On the short path

`short_path: bugfix` in this lane's payload means the lanes in `not_checked`
do not run, so nobody after you finds what they would have found:

- **Write the test first and see it fail.** Then fix, see it pass, and name it:
  `jaira set <id> red-test="<test>: <how it failed without the change>"`.
  Nobody reviews the ticket before that field is filled.
- **Keep the change small.** jaira measures it on every move past this lane.
  Over the board's limit, or in a path `.jaira/bugfix` names, the ticket goes
  back to the full path by itself: `jaira move` says so, and names the lane
  the ticket is in now. Carry on from that lane.
- **Leave the short path yourself** as soon as the fix changes ticket data,
  refs, locks, keys or permissions, or something people are used to:
  `jaira set <id> short-path=`, with a note saying why. Never put a ticket on
  it: that is the teamlead's call, or a person's.

## The third return from the same lane

jaira counts the returns itself. `back` in this lane's payload
(`jaira show <id> --for-lane in-progress --json`) is the last send-back as the
move recorded it:

- `from` — the lane the ticket came back from
- `by` — `person` when a person sent it (from signoff, human or any lane no
  agent works, from the board, or with `jaira move` typed at a terminal),
  `lane` when a loop lane did. An agent whose harness runs its commands in a
  terminal is recorded as a person too, so on such a harness `count` never
  stops a loop: count the returns from the lane's own notes yourself
- `count` — how many returns in a row came from that same lane; a person's
  return, or one from another lane, starts it again at 1, so two loop lanes
  that take turns sending it back never reach 3: count those yourself

`by: person` is the person's word, not a loop: do what they asked, whatever
the count. Their reason is in the newest `Given back from <lane>:` or
`decision:` note.

Whoever decides to let the loop go on — the teamlead, or once per ticket the
`jaira-worker` or `jaira-dispatcher` that carries it —
sets `back-count` back to 0 beside its `decision (<who> <date>):` note, so a
count below 3 is the answer and no stop.

`by: lane` with `count` 3 or more means the same lane has sent it back three
times or more: do not start another round. If you carry the whole ticket as
`jaira-worker`, read "The third send-back" in that role first: it says when
you decide this yourself. Otherwise the decision goes on, with the
third round's findings and whether the definition of done is wrong or the loop
reads deeper every round without ending — to the teamlead first, a person only
after it:

- **Started with a parent session** (`--parent`, usually a teamlead's): leave
  the ticket in this lane, set the question and send the same text to that
  session. A lane worker a dispatcher started sets the question and stops, as
  its role says; the dispatcher carries it up. It decides — a `decision (teamlead <date>):`
  note — or takes it to a person and moves the ticket into `human` itself.

  ```bash
  jaira set <id> question="testing sent this back three times: <findings>. DoD wrong or loop without end? I would <...>"
  ```

- **No parent session, or it cannot be reached:** move the ticket to the human
  lane with the question.

  ```bash
  jaira move <id> --to human --question "testing sent this back three times: <findings>. DoD wrong or loop without end? I would <...>"
  ```

A ticket from before jaira recorded this has an empty `from` and `count` 0:
it counts as no return.

A loop lane that declares `max-rounds` (the shipped critique, optimize and
testing: 3) does not need you to count: jaira itself refuses its next
send-back past the limit (`max_rounds`, exit 3), says the teamlead decides,
or a person, and names the lane that person answers in. `rounds_left` in that lane's `--for-lane` payload says how many
remain.

Work committed after the bug hunt read it is not covered by that hunt:
`bughunt` in `jaira show <id> --brief` reads `fail` until a fresh agent has read
the correction; `jaira hunt <id>` says which reading is due. Does it say
`read: limit`, correct nothing: the teamlead or a person decides first.

## Progress notes

Write a note with `jaira note <id> <text>`. You are writing to yourself, in a
session that has lost this conversation and can read only the repository and this
ticket.

**The rule: write down what the repository does not already say.**

That test decides both what to write and what to leave out. Applied:

- **a dead end** — "tried X, it does not work because Y". Nothing in the code
  records a thing that was not done. Without it the next session spends its first
  hour rediscovering it. This is the single most valuable line you can leave and
  the one most often skipped.
- **why this and not that** — the code shows the approach you took, never the one
  you rejected or the reason. Without it someone later "fixes" it back.
- **what you had to find out** — "the exporter buffers everything in writeAll()".
  It cost you time to learn; it costs the next reader the same time again.
- **work that is half done** — "callers in Y updated, Z still on the old shape".
- **what you would do next**, when it is not simply the next line of the plan.

And what to skip, because the board already carries it: which step you are on
(the `--doing` marker says so), that a step is finished (the checklist says so),
that a commit exists (git says so), that the definition of done is met (the
`--proof` on the item says so). A note repeating those is a transcript, and a
transcript is not read.

**When to ask yourself the question:** at every natural pause — a plan step
finished, a piece implemented, a test going green, before starting something
long, on handover. Not on every turn.

Do not save it for when you are about to stop. A session killed by a usage limit
or a crash never gets that turn, which is exactly the case the note exists for.

When you are finished, report:

- **what** you changed, concretely
- **why** the change was needed
- **how** the change satisfies the definition of done, referring to it directly
- **which commits** carry it: `--commits "$(git rev-parse HEAD)"` on the move,
  naming every commit you made. Record them now, while you still know which they
  are — at review and at sign-off the diff shown is the diff of exactly these
  commits, and the done lane refuses a ticket that names none, because a change
  with no commits is a change nobody can check, then or months later.

Do not claim the definition of done is met unless you can point to the specific
behaviour that now satisfies it — the `--proof` on each item is where that
pointer goes.

## Items only a person ticks

A definition-of-done item that starts with `seen by a person:` is never yours
to tick, however sure you are: a width table, a run on another platform or the
text of a refusal is a stand-in, not what the person sees. Do the work around
it — the code, the tests a machine can run — name in your outcome what the
person should look at, and leave the item open. The person ticks it at
acceptance.

Where no planning step ran and the change alters what a terminal draws (the
TUI, colours, widths, glyphs, a plugin's panel), behaves differently by
operating system, shell or terminal, or needs a person at the keyboard, add
such an item yourself before you start:
`jaira dod <id> --add "seen by a person: <what to look at, where>"`.
