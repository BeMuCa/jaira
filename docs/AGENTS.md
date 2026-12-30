# Using jaira with a coding agent

jaira is not tied to Claude Code. Anything that can run a shell command and read
JSON can work the board — Claude Code, Codex, Aider, Cursor, a local model behind
Ollama, or a shell script.

The whole integration surface is: **run a command, read the JSON, branch on the
exit code.** There is no SDK and nothing to keep in sync. Extending jaira
works the same way: a plugin is a program of its own that `jaira <id>` starts
and that writes through the same commands — see [PLUGINS.md](PLUGINS.md).

## The loop

```bash
# 1. What should I work on?
jaira next --json

# 2. What exactly does this step want from me?
jaira show <id> --for-lane in-progress --json
#    → { "prompt": "...", "input": { "goal": "...", "plan": "..." },
#        "produces": ["outcome-what", ...], "missing": [], "model_tier": "cheap" }

# 3. Say where you are, as you go.
jaira dod <id> 2 --doing --plan
jaira dod <id> 2 --done --plan
jaira dod <id> 3 --done --proof "internal/x.go:12; TestX"   # tick it and record why in one call
jaira dod <id> 3 --text "the wording it should have had"    # reword it; unticks it and drops the proof (--keep for a typo)
jaira dod <id> 4 --superseded                               # [-] it will not happen; never tick a stale item instead

# 4. Record what a later session would have to rediscover.
jaira note <id> "writeAll buffers the whole file; flushing per 5k rows works"

# 5. Hand the work on.
jaira move <id> --to review \
  --what "streamed the writer" \
  --why "it buffered the whole export" \
  --resolves "a 40MB export now completes on a throttled link" \
  --commits "$(git rev-parse HEAD)" \
  --executed-by <your-model-name>
```

If a gate refuses, the message says what to do and exit code 3 says it was a
refusal rather than a crash. An agent can act on it without a human translating.

`jaira next` hands back the furthest-along ticket, which is the right answer when
you are finishing work and the wrong one when you are looking for it: a deep
queue in a late lane hides every earlier lane. `jaira next --per-lane --json`
reports every lane that has work, in pipeline order, with its `agentic` flag —
use it to find the front line, then `--lane <id>` to work one.

Carry a started ticket forward rather than stopping at each lane: after finishing
a step, move it to its `next_lane` and keep going until the next lane is a human
step (`requires-human-exit` or `requires-question` in `jaira lanes show <id>`),
a gate refuses, or the work is blocked. Those are the only three places an agent
should hand a ticket back.

Do not work out the route from the column order. Every `--json` ticket names
`next_lane` — the lane this ticket goes to next, with its own Options applied and
the parking and question lanes left out. It is empty for a ticket that is itself
parked or waiting on an answer, because such a ticket goes back to whatever
raised the question rather than onward. A lane that sends work back also names
where: `rejects-to` in `jaira lanes show <id>`.

A review hands the reader something they can act on. `review-check` is the steps
a person follows to check the change themselves, as a flow, and the review lane
declares it as an output — so a review that skips it cannot leave the lane.

**The ticket rides with the code, and jaira puts it there.** Move it first, then
stage your source changes and commit. The file under `.jaira/tickets/` is a copy
of the ticket's ref, and a git hook that `jaira claim`, `pull`, `take` and
`share` install writes it into every commit that carries code, so a reviewer
reading that commit sees the change and what it was for at once. Nobody writes,
stages or repairs that file by hand. The hook takes the ticket the branch is
named after and every ticket whose file is staged; `jaira export <id>` does the
same by hand, for a second ticket on the branch or where the project has a
pre-commit hook of its own — jaira never writes over one, it names the line to
add. On a board without a remote the file is the ticket itself: stage it with
the code. On a board that has not been shared yet (`jaira init` keeps `.jaira/`
out of git until `jaira share`) there is no ticket file in a commit: the ticket
handle in the subject is the link.

**A lane that changed no code commits nothing.** critique, testing and review
leave a note and a lane change and no source change, and a commit carrying only
that is bookkeeping — a branch with one per lane hides the work inside it. Their
writes are on the ref already; the next commit that carries code takes them
along, and if none follows, the commit that files the ticket away with `jaira
logbook <id>` carries its final state. Nothing is lost by waiting, because the
commit list is derived from the ticket id in the commit message as much as from
the ticket file's own history: name the handle in every subject,
`fix(A3K9QP): …`, and the list fills itself in even for a ticket file git has
not seen since. A ticket you create commits nothing either: it travels on its
ref, everybody sees it there, and `jaira pull <id>` brings it into the branch
that works it. Only when `jaira create` reports it as a file on your disk — the
board has no usable remote — commit it, or nobody but its author knows it
exists. CI refuses a commit that adds or changes a ticket file without touching
anything outside `.jaira/` (`scripts/check-ticket-commits.sh`), and a ticket file
that was never a state of its ref (`scripts/check-ticket-refs.sh`). jaira never
commits for you.

The loop ends past the last lane, not at it: an accepted ticket comes off the
board with `jaira archive <id>` once the work is pushed, and in that order. A
board archived ahead of its push has forgotten a ticket whose code has not
arrived at the teammate who pulls it. An agent does not push on its own
initiative, so it does not archive on its own initiative either; when the user
has pushed, or asks for it, take the ticket off the board. A follow-up keeps its
`follows` link to a logged or archived predecessor, so nothing is lost by clearing them.

When something outside the repository stops the work, park the ticket rather
than abandoning it: `jaira move <id> --to blocked --reason "<what it is waiting
on>"`. The blocked lane refuses a ticket that cannot say what it is waiting on
(`blocked-by` naming another ticket counts as the answer), and parking is exempt
from the leaving lane's output contract — a ticket stopped mid-work has not
produced its output yet, and that is not held against it.

Lanes before the first lane that declares itself the start of the specified
zone (`requires-specified: true` — the built-in `todo` lane, by default) are for
tickets that are not specified yet: a scrap, an idea, something being thought
through. The promotion gate fires when a ticket crosses into that zone, not
when it leaves a lane with a particular name.

## Before creating a ticket

Before `jaira create`, search the board for what it already decided.
`jaira list -q <term> --json` matches over title, goal, context, definition of
done, assignee and status — not just the title — and on a small board a single
`jaira list --json` returns everything in one call. Read anything that looks
close with `jaira show <id> --json` before judging it.

```bash
jaira list -q "session cookie" --json
jaira show <id> --json
```

Related tickets are normal; a contradiction is not — an existing ticket whose
goal, definition of done or context already decided the same question a
different way. When one turns up, stop and put it to the user: name both ids,
quote the line that contradicts, and offer the ways forward — adjust the new
ticket to match the existing decision, create it anyway as a deliberate
supersession with `--follows <id>`, or drop it. A pure duplicate is the same
check's easy case: point at the existing ticket instead of writing a twin.

Nothing in the binary enforces this. It is a judgment call, so it is on the
agent to make it before writing.

## Before tagging anything

A tag is the subject a ticket belongs to, so a backlog can be read one subject
at a time. Read the vocabulary before adding to it:

```bash
jaira tags --json                     # name, color, open tickets per tag
jaira tag <id> ui backend             # add tags; also 'jaira create --tag ui'
jaira list --tag ui --json            # every ticket carrying it
```

Reuse the name that is already there for that subject. Never invent a synonym —
"ui", "frontend" and "gui" on one board are three names for one thing, and a
filter on any of them finds a third of the tickets. `jaira tag` reports each name
as new or reused (`tags_new` / `tags_reused` under `--json`): if it says new and
you expected it to exist, you have just invented a synonym, so check `jaira tags`
and use the existing name.

Names are stored lowercase-kebab; anything outside `[a-z0-9-]` is refused rather
than trimmed down. Colors live once per board in `.jaira/tags`, one
`name: <ansi256>` line per tag, hand-editable.

## Before creating a milestone

A milestone is the set of tickets that belong to one round of work, kept in
`.jaira/milestones/<name>-<ID>.md`, one ticket id per line; the six characters
after the last dash are the ID, which stays when the name changes. The file
travels on `refs/jaira/milestones/<ID>` and never in a commit: do not `git add`
it. Read the list before starting one:

```bash
jaira milestone ls --json                # id, name, color, ticket count, goal, place on the roadmap
jaira milestone create <name> [id...]    # start one; 'add' and 'rm <milestone> <id>...' change it
jaira milestone rename <old> <new>       # changes the name only; the ID and the ref stay
jaira list --milestone <name> --json     # every ticket in it
```

Reuse the milestone that is already there for that round of work — "q4" and
"quarter-four" on one board are two names for one round, and each filters to
half of it. `create` on a name that exists is refused (exit 3) and points at
`jaira milestone add`. Every command takes a milestone as its name, its ID or
`<name>-<ID>`; a command that writes (`add`, `rm`, `set`, `rename`, `jaira logbook`) refuses a name two milestones carry with exit 3 and names both forms, while `jaira list --milestone <name>` is a filter and shows both.

`--after <a,b>` on `create` or `jaira milestone set` places a milestone on the
Milestone Roadmap under those milestones (`--after ""` makes it the top of a
swimlane of its own); `jaira milestone set <name> --no-roadmap` takes it off. An
unknown predecessor exits 5, an arrow that would close a loop exits 3. A
milestone leaves the board only through `jaira logbook <name>`, once every ticket
in it is finished; emptying it with `rm` leaves it standing.

## Leaving a trail

Write `jaira note <id> <text>` before you stop, or when something did not
work — anything not written down is lost once the session ends. Three parts:
what you were doing, what you found — especially what did not work — and what
the next step is. Write it as if the reader has mild ADHD and knows none of what
you know: what you were doing first, short concrete lines with one point each,
names and paths rather than adjectives, no jargon and no preamble.

## Starting a session

```bash
jaira resume --json
```

Returns every ticket left mid-flight — a step still marked in progress, an
expired claim, a ticket parked in a working lane — with the notes written against
it and the step it was on. A session that died to a usage limit leaves nothing
behind except what was written down; this is how the next one picks it up.

## Working in parallel

```bash
jaira claim <id>        # a 30-minute lease, so two sessions do not collide
jaira checkpoint --focus "chunking the CSV writer" --ticket <id>
```

Claims are advisory leases, not locks: an abandoned one expires rather than
needing an unlock. `jaira sessions` shows what every session in the tree is on,
and the board's compact view (`v`) counts them per step.

## What an agent cannot do

Three things, deliberately:

- **Move work on out of the human review lane.** It is a human checkpoint. A review agent writes
  `review-summary`, `review-gaps` and `review-verdict`, then moves the ticket to
  human review and stops; a person accepts the work in the board or raises a
  follow-up. Attempting the move exits 3, with `--force` too unless the person is
  away and has `jaira mandate` on, and so does a move
  from an earlier lane that goes past the checkpoint. The person accepts in the
  board, the cockpit or `jaira web`, or runs the move in a terminal of their own.
  Sending the work back to an earlier lane is not an acceptance and is not
  refused: `jaira move <id> --to in-progress` needs no `--force`.
- **Close a ticket without meeting its definition of done.** Every criterion must
  be marked done, the plan finished if the ticket has one, and the commits that
  carry the change recorded on the ticket. There is no evidence flag to pass.
  `--force` exists, is reported in the command's output, and is the user's call
  rather than the agent's.
- **Write to someone else's ticket.** A ticket belongs to its `assignee`; a move
  by anyone else exits 3, naming the owner. The human checkpoint lanes are
  exempt — reviewing and signing off someone else's work is the whole point of
  them — and taking a ticket over with `jaira set <id> assignee=<you>` is always
  allowed, so a ticket is never frozen by an owner who has gone quiet. `--force`
  overrides and is reported in the output, same as any other gate refusal. In the
  board the same override is `f`, which asks once more before it writes.

Ownership here is a guard rail, not a lock: tickets are still plain markdown
files in git, so a hand edit or an offline merge can produce two versions of a
ticket regardless of what this binary would have refused. The merge rules
handle that case and are unchanged by any of this.

## Telling an agent the board exists

There is no single convention for this. `jaira init` writes the same short
section into both **`AGENTS.md`** — the closest thing to a cross-tool standard, and what
Codex reads — and **`CLAUDE.md`**, between markers:

```
<!-- jaira:start -->
## Task tracking: jaira
This repository has a jaira board (`.jaira/`) …
<!-- jaira:end -->
```

The section holds only what every session needs; the rest of the rules and what
each lane does are printed by `jaira guide`. Where one of the two files includes
the other with a line that is only `@AGENTS.md` (or `@CLAUDE.md`), only the
included one carries it.

For anything else, copy that block into whatever your tool reads:

| Tool | File |
|---|---|
| Codex, and increasingly others | `AGENTS.md` — written for you |
| Claude Code | `CLAUDE.md` — written for you, plus the `jaira` skill from `jaira roles install` |
| Gemini CLI | `GEMINI.md` |
| Cursor | `.cursorrules` or `.cursor/rules/` |
| Aider | the conventions file named in its config |

Re-running `jaira init` updates the block in place and leaves the rest of each
file alone.

For Claude Code there is also the `jaira` skill. `jaira roles install --project`
writes it to `.claude/skills/jaira/` and `jaira roles install --global` to
`~/.claude/skills/jaira/`, to have it available in every repository.

The roles that drive a board — teamlead, dispatcher, worker and the lane
agents — are skills too, and `jaira roles install` writes them where your agent
reads skills. `--agent` names the agent, `claude` by default:

| Agent | `--project` | `--global` |
|---|---|---|
| `claude` | `.claude/skills` | `~/.claude/skills` |
| `copilot` | `.github/skills` | `~/.copilot/skills` |

GitHub Copilot (VS Code, Copilot CLI and the cloud agent) also reads
`.claude/skills` and `.agents/skills` in a repository, and `~/.agents/skills` at
home. When the roles already sit in one of those, `--agent copilot` writes
nothing and says where they are: a second copy would register every role
twice. For any other agent, `--into <dir>` names its skills directory.

## A note on model tiers

A lane can declare `model-tier: cheap` or `strong`. jaira does not run models and
does not know what those names mean on your setup — it passes the tier through in
`--for-lane` output, and the thing driving the agent decides what to launch. A
project can name a model per tier in `.jaira/models`, a machine in
`~/.jaira/settings.json`; the output then carries it as `model` and `effort`.

## A note on the conversational mode

A ticket can carry `mode: conversational` in its frontmatter. jaira does not act
on it — like the model tier, it passes it through in `--for-lane` output (a
`mode` key beside `model_tier`) and in `jaira show --json`, and the thing
driving the agent decides what to do with it. The shipped roles set it only
when the person asks to read along — an answered design question is a note and
a definition-of-done item, and leaves the mode empty. What they do with it:
show the diff after every definition-of-done item instead of at the end, wait
for the person, and still commit themselves by the ordinary rules, at the end
of the lane. A lane that
changed no code commits nothing, in this mode as in any other.

It lives on the ticket rather than in the command that starts an agent so that
it survives a killed session: the next agent reads it off disk instead of
silently running autonomously. `jaira set <id> mode=conversational` writes it,
the empty string is the only other accepted value, and nothing clears it for
you.

## A note on lane order

A board's column order follows each lane's `after:` anchor, never `precedence`
— unless the project has its own order file (see below), in which case the
order file decides the position of every lane it names, and `after:` is no
longer consulted for those. `precedence` is the rank a merge uses to decide
which lane wins when two clones moved the same ticket — `jaira lanes` and
`jaira lanes show` label it accordingly, not as a position.

A project can also add, remove or reorder the lanes it uses, independently of
its column order file's day-to-day up-keep: `jaira lanes add <id>`,
`jaira lanes remove <id>` (refused, naming them, if a ticket is in it), and
`jaira lanes move <id> --left|--right`. All three take `--json`, and all three
are the exact calls the settings screen's board makes — a lane added,
removed or moved from either place is the same fact from the other. If the
project has no lane directory of its own yet, the first such change writes
one holding every lane the board currently shows, so it never drops to a
single column because one lane was touched.

## Building and sharing a lane without the TUI

`jaira lanes path` finds where a lane file belongs, `jaira lanes template`
prints its skeleton, and `jaira lanes` (or `jaira lanes show <id>`) confirms it
loaded cleanly once written. `jaira lanes use <id>` puts it to work in this
project, and `jaira lanes publish <id>` hands it to teammates, who pick it up
with `jaira lanes adopt <path>` — the path `jaira lanes shared` prints.
