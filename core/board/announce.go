package board

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/agentfile"
	"github.com/BeMuCa/jaira/core/release"
)

// jairaMarker bounds the block jaira manages, so the note can be updated or
// removed later without touching anything the user wrote around it.
const (
	jairaMarkerStart = agentfile.MarkerStart
	jairaMarkerEnd   = agentfile.MarkerEnd
	jairaMarkerLocal = agentfile.MarkerLocal
)

// agentNote is what an agent reads on entering the repository, with every
// request it makes: only what holds without board work, the few commands that
// carry a ticket, and where the rest is (agentGuide, 'jaira guide'). Every word
// here is paid for again and again; a new rule belongs in the guide unless an
// agent that never opens the board can break it.
//
// The skill's own description already says to use it in a repository with a
// .jaira directory, but that relies on the model noticing. A line in the file
// the agent is given at the start of every session does not.
const agentNote = "## Task tracking: jaira\n" +
	"\n" +
	"This repository has a jaira board (`.jaira/`). Multi-step work is tracked\n" +
	"there as markdown tickets so it survives session boundaries.\n" +
	"\n" +
	"**Run `jaira guide` once before you create, claim, work, move, tag or group a\n" +
	"ticket, or file one away.** It prints every command and rule, and what each\n" +
	"lane of this board does. A session that touches no ticket needs only this block.\n" +
	"\n" +
	"Always, with or without board work:\n" +
	"\n" +
	"- every commit names the ticket id it belongs to: `fix(A3K9QP): ...`\n" +
	"- never write, stage or repair a file under `.jaira/tickets/`; the CLI is the\n" +
	"  write path, and jaira's git hook puts the ticket file into the commit\n" +
	"- a lane that changed no code commits nothing\n" +
	"- a person accepts work: never move a ticket on out of a person's lane, and\n" +
	"  `jaira reject` is a person's call\n" +
	"\n" +
	"Working a ticket:\n" +
	"\n" +
	"- `jaira next --json` finds one, `jaira claim <id>` takes it before you work it\n" +
	"- `jaira show <id> --for-lane <lane> --json` gives the lane's prompt and input,\n" +
	"  `jaira move <id> --to <lane>` passes it on; drive it lane by lane until a\n" +
	"  person's lane\n" +
	"- `jaira dod <id> <n> --done --proof \"<file:line or test name>\"` ticks each\n" +
	"  criterion, `jaira note <id> <text>` records what the repository does not say\n" +
	"- `jaira create <title> --goal <...> --context <...> --dod <...>` files a ticket\n" +
	"\n" +
	"Text added by hand behind a `jaira:local` HTML comment inside this block\n" +
	"survives its regeneration."

// noPRRule is the block's line about pull requests on a board that says nothing
// else; arrivalSection replaces it where .jaira/pr does.
const noPRRule = "\n\nPush your branch and stop: open no pull request unless a person asks, and\n" +
	"never merge or approve one."

// agentGuide is everything else, printed by 'jaira guide' and not written into
// any file.
const agentGuide = "## Task tracking: jaira\n" +
	"\n" +
	"This repository has a jaira board (`.jaira/`). Multi-step work is tracked\n" +
	"there as markdown tickets so it survives session boundaries.\n" +
	"\n" +
	"Capturing and picking work:\n" +
	"\n" +
	"- `jaira create <title> --goal <...> --context <...> --dod <...>` — one call files a\n" +
	"  complete ticket; without a goal, a definition of done, the context it came from\n" +
	"  and an assignee it cannot leave the backlog\n" +
	"- the context is the only record of why a ticket exists. Write it for someone who\n" +
	"  was not in this conversation and reads it weeks from now: what is wrong today,\n" +
	"  what triggered it, what is already known or ruled out. Write it as if that\n" +
	"  reader has mild ADHD and knows none of what you know — lead with what is wrong,\n" +
	"  short concrete lines with one point each, names and paths rather than\n" +
	"  adjectives, no jargon and no preamble. It may span several lines, but someone\n" +
	"  should be able to act after the first two. If acting on it would need a\n" +
	"  question answered first, it is not finished\n" +
	"- a ticket you find while working another one follows on from it: on that\n" +
	"  ticket's branch (`feat/a3k9qp`) `jaira create` sets `follows` to it by itself and\n" +
	"  says so; `--follows none` when the new ticket is unrelated\n" +
	"- a ticket changes after capture through the CLI, never through a note:\n" +
	"  `jaira set <id> goal=\"<...>\" context=\"<...>\"` rewrites the goal and the\n" +
	"  context, `jaira dod <id> --add \"<criterion>\"` appends a definition-of-done\n" +
	"  item and `jaira dod <id> <n> --text \"<...>\"` rewords one; the numbers and\n" +
	"  proofs of the items already there stay as they are\n" +
	"- `jaira list --actionable --json` — everything that could be started right now\n" +
	"- `jaira next --json` — the single next actionable ticket\n" +
	"- `jaira tags` — the tags this board already uses, with how many open tickets\n" +
	"  carry each. **Read it before you tag anything** and reuse the name that is\n" +
	"  already there for that subject; never invent a synonym — \"ui\", \"frontend\" and\n" +
	"  \"gui\" on one board are three names for one thing and filter to nothing.\n" +
	"  `jaira tag <id> <name>...` adds tags, and `jaira create --tag <name>` sets them\n" +
	"  at capture. A name jaira has not seen is new and gets a colour in the\n" +
	"  hand-editable `.jaira/tags`; the board filter and `jaira list --tag <name>`\n" +
	"  read them back\n" +
	"- `jaira milestone ls` — the milestones this board already has, with how many\n" +
	"  tickets each holds. **Read it before you create one** and reuse the name that\n" +
	"  is already there; \"q4\" and \"quarter-four\" are two names for one round of work.\n" +
	"  `jaira milestone create <name> [id...]` starts one, `add`/`rm <milestone> <id>...`\n" +
	"  put tickets in and take them out, `rename <old> <new>` changes only its name,\n" +
	"  and `jaira logbook <milestone>` files it once its tickets are finished. A\n" +
	"  milestone lives in `<name>-<ID>.md`; give a command its name, its ID or\n" +
	"  `<name>-<ID>` — a command that writes refuses a name two carry (exit 3) and\n" +
	"  names both forms, while `jaira list --milestone <name>` shows both.\n" +
	"  `jaira milestone create|set <name> --after <a,b>` places it on the Milestone\n" +
	"  Roadmap, and `jaira milestone set <name> --no-roadmap` takes it off again\n" +
	"- `jaira epic ls` — the features this board is built out of, each with done X of Y\n" +
	"  (follow-ups counted); an epic is a description plus a ticket list on its own\n" +
	"  ref, not a ticket. `jaira epic show <name>` lists its tickets, `jaira epic add\n" +
	"  <name> <id>...` sorts tickets in, `jaira epic ls --unassigned` lists the rest\n" +
	"- `jaira boards` — the boards of this repository and what each is for. A ticket\n" +
	"  runs through the lanes of the board it is on, so where this lists more than\n" +
	"  `default`, **read it before you create one** and file the ticket on the board\n" +
	"  its subject belongs to: `jaira create --board <name>`. `list` and `next` show\n" +
	"  today's board; `--board <name>` shows another, and `jaira set <id>\n" +
	"  board=<name>` moves a ticket across. `jaira boards create <name>\n" +
	"  --description <which tickets belong here> [--type <type>]` adds a board;\n" +
	"  `jaira boards types` lists the types\n" +
	"\n" +
	"Working a ticket:\n" +
	"\n" +
	"- when `jaira next`, `resume` or `claim` says on stderr that no jaira name is set,\n" +
	"  or asks about it, ask the person and run the `jaira whoami` command it names;\n" +
	"  never make a name up\n" +
	"- `jaira claim <id>` — take it first; other sessions read this board too\n" +
	"- `jaira show <id> --for-lane <lane> --json` — the lane's prompt, the bounded input,\n" +
	"  the model tier, the outputs the lane expects back, and `mode`. Empty — the\n" +
	"  usual case — means the lanes run autonomously. `conversational` means a person\n" +
	"  asked to read along: show the diff after every definition-of-done item instead\n" +
	"  of at the end and wait for them; you still commit yourself as always. Answering\n" +
	"  a design question does not make a ticket conversational; only that request does.\n" +
	"  Read it off the ticket, never off the line that started you — that is what\n" +
	"  makes it survive a killed session\n" +
	"- `jaira dod <id> <n> --done --proof \"<file:line or test name>\"` — tick an\n" +
	"  acceptance criterion and say what makes it true. These are what the terminal\n" +
	"  lane's gate reads: one left unticked refuses the move however finished the\n" +
	"  work is, and it refuses it at the end, when the cost of finding out is\n" +
	"  highest\n" +
	"- `jaira dod <id> <n> --doing|--done --plan` — the method, a second and\n" +
	"  separate list. Ticking the plan does not tick the definition of done\n" +
	"- `jaira note <id> <text>` — at every pause, write down what the repository does\n" +
	"  not already say: dead ends, why this and not that, what you had to find out.\n" +
	"  Not what the checklist and git already record. A killed session never gets a\n" +
	"  turn to write anything down, so do not save it for the end\n" +
	"- `jaira move <id> --to <lane> --what <...> --why <...> --resolves <...>` — finish\n" +
	"  the step. The three outcome flags belong to the lane that produces the outcome\n" +
	"  (in-progress); every later lane reads it, moves without them, and is refused\n" +
	"  when it would replace it. jaira works out the commit list itself from git\n" +
	"  history — the union of the ticket file's own history and commits naming its\n" +
	"  id — so nothing needs to be typed here; it is written onto the ticket once,\n" +
	"  when the ticket leaves the board\n" +
	"- `jaira resume` — work left in progress, with everything recorded about it\n" +
	"- when jaira reports a newer release (`jaira next`, `resume`, `claim` and `move`\n" +
	"  print it on stderr), first run `jaira self upgrade --check` and\n" +
	"  `jaira update --roles --lanes --dry-run`, which write nothing,\n" +
	"  show the user what they report and ask the user once whether to update.\n" +
	"  Only on a yes run `jaira self upgrade`, then `jaira update --roles --lanes`;\n" +
	"  without one run neither, and after a no do not ask again in this session\n" +
	"- **every commit names the ticket id** — `fix(A3K9QP): ...`. jaira derives a\n" +
	"  ticket's commit list from two sources: the history of the ticket file itself,\n" +
	"  and the commits that name its id. The first source is thin by design (see the\n" +
	"  point on lanes that change no code), and on a board that has not been shared\n" +
	"  yet (`jaira init` keeps `.jaira/` out of git until `jaira share`) it does not\n" +
	"  exist at all — so the handle in the subject line is what the list is actually\n" +
	"  built from. Leave it out and the list stays empty and the move into the last\n" +
	"  lane is refused\n" +
	"- **the ticket rides with the code, and jaira puts it there.** Move the ticket\n" +
	"  first, then `git add` your source changes and commit. The file under\n" +
	"  `.jaira/tickets/` is a copy of the ticket's ref: a git hook that `jaira claim`\n" +
	"  and `jaira pull` install writes it into that commit, so a reviewer sees the\n" +
	"  change and what it was for in one place. Never write, stage or repair that\n" +
	"  file yourself. The hook takes the ticket the branch is named after\n" +
	"  (`feat/a3k9qp`) and every ticket whose file you staged; for a second ticket on\n" +
	"  the branch, or where `claim` says a hook of the project's own is in the way,\n" +
	"  `jaira export <id>` writes and stages the file, to be committed with code. On\n" +
	"  a board without a remote the file is the ticket itself: `git add` it with your\n" +
	"  code. On a board not shared yet (`.jaira/` stays out of git from `jaira init`\n" +
	"  until `jaira share`) there is no ticket file in a commit, and the handle in\n" +
	"  its subject is the whole link\n" +
	"- **a lane that changed no code commits nothing.** critique, testing and review\n" +
	"  leave a note and a lane change and no source change; a commit carrying only\n" +
	"  that is bookkeeping, and a branch with one of them per lane hides the work\n" +
	"  inside it. Nothing is lost by waiting: the lane's writes are on the ticket's\n" +
	"  ref already, the next commit that carries code takes them along, and if none\n" +
	"  follows, the commit that files the ticket away with `jaira logbook <id>`\n" +
	"  carries its final state. A ticket you create commits nothing either: it\n" +
	"  travels on its ref, everybody sees it there, and `jaira pull <id>` brings it\n" +
	"  into the branch that works it. Only when `jaira create` reports it as a file\n" +
	"  on your disk — the board has no usable remote — commit it, or nobody but you\n" +
	"  knows it exists\n" +
	"- `jaira logbook <id>` — once a ticket reaches the terminal lane, stamps its\n" +
	"  commits and files it under `.jaira/logbook/<you>-<date>/`, taking it off the\n" +
	"  board. `jaira restore <file>` brings it back\n" +
	"- `jaira reject <id> --why <text>` — a ticket that will not be done is\n" +
	"  rejected, not archived, so the archive says why. That is a person's call:\n" +
	"  without `--force` it refuses with exit 3, and `--force` is not yours to\n" +
	"  pass — move the ticket to the human lane with `--question \"reject? reason:\n" +
	"  ...\"` instead\n" +
	"\n" +
	"`jaira <command> --help` for everything else.\n" +
	"\n" +
	"Do not edit files under `.jaira/tickets/` directly; the CLI is the write path.\n" +
	"An agent cannot move work on out of the human review lane — a person accepts it there.\n" +
	"Sending it back to an earlier lane is not an acceptance and needs no --force.\n" +
	"\n" +
	"A `jaira:local` marker — an HTML comment of that name — added by hand anywhere\n" +
	"inside the jaira block of AGENTS.md or CLAUDE.md makes everything between it and\n" +
	"the end marker survive the next regeneration. Nothing writes it for you;\n" +
	"project-specific rules belong behind it rather than fighting the block from\n" +
	"outside."

// LaneFact is what the generated note says about one lane of this board.
//
// A struct of plain fields rather than *lane.Lane, so this package keeps the
// stdlib-only promise its own doc comment makes and stays callable from both
// internal/cli and internal/tui without a cycle. The caller reads the board and
// hands the facts over; nothing here knows how a lane is stored.
type LaneFact struct {
	ID          string
	Name        string
	Description string
	ModelTier   string
	Agentic     bool
	Terminal    bool
	HumanExit   bool
	Question    bool
	Parking     bool
	RejectsTo   []string
	Produces    []string
	// Skill, Script and Receipt are what the lane declares for the agent that
	// runs it. Each mark is written only when declared, so a board without them
	// gets the same note as before.
	Skill   string
	Script  string
	Receipt bool
	// MaxRounds is how many send-backs in a row the lane may make; 0 is no limit.
	MaxRounds int
	// Fresh marks a lane a new agent works, not the one carrying the ticket.
	Fresh bool
}

// OrList writes lane ids as a reader would say them — "in-progress",
// "in-progress or human", "in-progress, human or blocked" — because a lane with
// two back edges has two of them for a reason (a flaw goes back to be fixed, a
// decision goes to a person) and "in-progress, human" reads like a sequence.
//
// Exported for 'jaira lanes show', which prints the same back edges to a person
// and must not describe them differently from the note generated here: one
// rendering, or the two drift and a reader has to work out that "in-progress,
// human" and "in-progress or human" are the same fact.
func OrList(ids []string) string {
	switch len(ids) {
	case 0:
		return ""
	case 1:
		return ids[0]
	}
	return strings.Join(ids[:len(ids)-1], ", ") + " or " + ids[len(ids)-1]
}

// laneSection renders this board's own lanes into the note.
//
// The static half of the note teaches the commands; it cannot teach the board,
// because every board's lanes are different — a project that adopted critique
// and optimize has a loop that a stock board does not, and nothing in a
// generated-once text could say so. An agent that has to discover the route by
// running 'jaira lanes' will often not run it, and then work stops at whatever
// lane it happens to land in. That is not hypothetical: twelve tickets sat in a
// critique lane with nothing ever produced for them.
//
// Empty facts render nothing at all, so a caller that has no board yet writes
// exactly the note it wrote before this existed.
func laneSection(facts []LaneFact) string {
	if len(facts) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("\n\n## This board's lanes\n\n")

	// The route first, on one line, because "where does this go next" is the
	// question being answered and a reader should not have to assemble it from
	// the list below.
	names := make([]string, 0, len(facts))
	for _, f := range facts {
		names = append(names, f.ID)
	}
	b.WriteString("Order: " + strings.Join(names, " → ") + "\n")

	// A declared back edge is the loop, and the loop is the part a reader
	// cannot infer from an ordered list.
	for _, f := range facts {
		if len(f.RejectsTo) > 0 {
			fmt.Fprintf(&b, "Loop: %s sends work back to %s, and that repeats until %s has nothing left to say.",
				f.ID, OrList(f.RejectsTo), f.ID)
			if f.MaxRounds > 0 {
				fmt.Fprintf(&b, " At most %d times in a row: the next send-back is refused, and the teamlead decides, or a person.", f.MaxRounds)
			}
			b.WriteString("\n")
		}
	}

	b.WriteString("\n")
	for _, f := range facts {
		var marks []string
		switch {
		case f.Agentic && f.Fresh:
			// Said where the lane is listed, because the agent carrying a
			// ticket reads this list to learn where its own part stops.
			marks = append(marks, "**fresh context** — an agent's, but not the one that carried the ticket here: hand it to a new agent")
		case f.Agentic:
			marks = append(marks, "yours to work")
		case f.HumanExit:
			marks = append(marks, "**a person's, not yours** — you may move work in, or send it back to an earlier lane, never on")
		case f.Question:
			// Nothing in the gate holds a ticket here — requires-question
			// guards the way in, not the way out — so the line says what the
			// lane is for, and that leaving it waits on the answer, not on a
			// refusal.
			marks = append(marks, "**a person answers here** — you may move work in, and move it on once the question is answered")
		default:
			marks = append(marks, "no agent step; move through it")
		}
		if f.ModelTier != "" {
			marks = append(marks, "tier "+f.ModelTier)
		}
		if len(f.Produces) > 0 {
			marks = append(marks, "must produce "+strings.Join(f.Produces, ", "))
		}
		if f.Skill != "" {
			marks = append(marks, "runs skill "+f.Skill)
		}
		if f.Script != "" {
			marks = append(marks, "runs script "+f.Script+" (JAIRA_IDEMPOTENCY_KEY from --for-lane)")
		}
		if f.Receipt {
			marks = append(marks, "leaving needs a receipt: jaira receipt <id> <result>")
		}
		if f.Terminal {
			marks = append(marks, "terminal")
		}
		if f.Parking {
			marks = append(marks, "parking: work returns to the lane it left")
		}
		if f.Question {
			// Not a station on the route: a ticket with nothing to decide passes it
			// by, or a person is asked twice — here and again at the sign-off.
			marks = append(marks, "only with an open question (`--question`); without one, work passes it by")
		}
		fmt.Fprintf(&b, "- `%s` — %s\n", f.ID, strings.Join(marks, "; "))
		if d := strings.TrimSpace(f.Description); d != "" {
			fmt.Fprintf(&b, "  %s\n", FirstSentence(d))
		}
	}

	b.WriteString("\nNothing moves a ticket for you. There is no daemon and no runner: a lane's\n" +
		"prompt runs because a session ran it. Drive the board from the session you are\n" +
		"in — `jaira next --per-lane --json` says which lanes have work waiting and\n" +
		"which of them you are allowed to work, `jaira show <id> --for-lane <lane> --json`\n" +
		"hands you that lane's prompt and its bounded input, and `jaira move` puts the\n" +
		"result in the next lane. Work one lane to empty before starting the next, or\n" +
		"the lane nobody drives is the one that fills up.\n" +
		"\n" +
		"Told to start or work a ticket, drive it this way yourself — lane by lane,\n" +
		"loops included — until it sits in a human lane, then continue once the human\n" +
		"has answered. The next lane is `next_lane` in `jaira show <id> --json`: it\n" +
		"passes a lane that only takes a question by, so a ticket with nothing to\n" +
		"decide goes on to the model review and reaches a person once, at the end.\n" +
		"It also walks past an optional lane whose option the ticket leaves unticked;\n" +
		"`unchosen_lanes` beside it names each one and the `jaira dod <id> --option <name>`\n" +
		"that puts it on the path.\n" +
		"Told an agent should work it, hand it to a subagent that babysits the ticket\n" +
		"through the same route.")
	return b.String()
}

// shortLaneSection is what the block itself says about this board's lanes: the
// route and where an agent's part stops. The rest is laneSection, in the guide.
func shortLaneSection(facts []LaneFact) string {
	if len(facts) == 0 {
		return ""
	}
	var names, people, asks, fresh []string
	for _, f := range facts {
		names = append(names, f.ID)
		switch {
		case f.Agentic && f.Fresh:
			fresh = append(fresh, "`"+f.ID+"`")
		case f.Agentic:
		case f.HumanExit:
			people = append(people, "`"+f.ID+"`")
		case f.Question:
			asks = append(asks, "`"+f.ID+"`")
		}
	}
	s := "\n\n## This board's lanes\n\nOrder: " + strings.Join(names, " → ")
	if len(people) > 0 {
		s += "\n\nA person's lane (move in or send back, never on): " + strings.Join(people, ", ") + "."
	}
	if len(asks) > 0 {
		s += "\n\nOnly with an open question (`--question`), a person answers: " + strings.Join(asks, ", ") + "."
	}
	if len(fresh) > 0 {
		s += "\n\nHand to a new agent that did not carry the ticket: " + strings.Join(fresh, ", ") + "."
	}
	return s
}

// FirstSentence keeps a description to its opening claim, so an entry with a
// paragraph of prose does not push the rest of the section off the screen.
//
// The cut is at ". " and not at every ".", so a description naming a path or an
// abbreviation ("writes into .claude/skills") survives it whole.
func FirstSentence(s string) string {
	if i := strings.Index(s, ". "); i > 0 {
		return s[:i+1]
	}
	return s
}

// NoteIsCurrent reports whether every agent file's managed block already says
// what lanes would generate today, and names the ones that do not.
//
// The block is regenerated whenever a lane command changes the board, but a
// lane file edited by hand — which is how a board's own review lane came to be
// a human lane on one real project — changes nothing that would trigger that.
// This is what lets 'jaira validate' say the note has drifted rather than
// leaving an agent to read a pipeline that no longer exists.
func NoteIsCurrent(root string, lanes []LaneFact) (current bool, stale []string) {
	for _, name := range agentFiles {
		path := filepath.Join(root, name)
		existing, err := os.ReadFile(path)
		if err != nil {
			// A file that is not there is not out of date. 'jaira update'
			// creates it; nothing here should nag about a file nobody wrote.
			continue
		}
		bare := withoutVersion(string(existing))
		want, ok := managedBlock(bare, noteFor(root, lanes))
		if !ok {
			continue // no managed block: this file is somebody else's entirely
		}
		if want != bare {
			stale = append(stale, name)
		}
	}
	return len(stale) == 0, stale
}

// noteFor is the note as it would be written for these lanes on the board at
// root: the rules, the route, and how work arrives there (.jaira/pr).
func noteFor(root string, lanes []LaneFact) string {
	arrival := arrivalSection(PRModeFor(root))
	note := agentNote
	if arrival == "" {
		note += noPRRule
	}
	return note + shortLaneSection(lanes) + arrival
}

// Guide is what 'jaira guide' prints: what the block leaves out, for the board
// at root and these lanes.
func Guide(root string, lanes []LaneFact) string {
	return agentGuide + laneSection(lanes) + arrivalSection(PRModeFor(root))
}

// versionLine opens the block with the version of jaira that last changed its
// text, so an older jaira can tell it is looking at a newer block and leave it
// alone (RenewInAgentFiles). It sits on a line of its own after the start
// marker rather than inside it, because jaira before it finds the block by the
// start marker's exact text and would append a second block otherwise.
//
// A CRLF file (a Windows checkout with core.autocrlf) carries the line as
// '-->\r\n'; read as LF-only, its version would be lost and the guard gone.
const versionLinePrefix = "<!-- jaira:version "

var versionLineRe = regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(versionLinePrefix) + `(\S+) -->\r?\n`)

// versioned is note as it is written: under the version line, except from a
// dev build, whose version says nothing about what it would write.
func versioned(note string) string {
	if release.Current == "dev" {
		return note
	}
	return versionLinePrefix + release.Current + " -->\n" + note
}

// BlockVersion is the version that last changed the managed block of s, ""
// when it carries none — written by a jaira from before the line existed.
func BlockVersion(s string) string {
	start, end, ok := agentfile.Bounds(s)
	if !ok {
		return ""
	}
	if m := versionLineRe.FindStringSubmatch(s[start:end]); m != nil {
		return m[1]
	}
	return ""
}

// withoutVersion is s without the version line of its managed block. Whether
// a block is current is judged on this: the line alone changing is no reason
// to rewrite a file, or every release would leave a one-line diff behind.
func withoutVersion(s string) string {
	start, end, ok := agentfile.Bounds(s)
	if !ok {
		return s
	}
	loc := versionLineRe.FindStringIndex(s[start:end])
	if loc == nil {
		return s
	}
	return s[:start+loc[0]] + s[start+loc[1]:]
}

// managedBlock returns what s would become if its managed block were rewritten
// with note, and whether s has such a block at all. One definition, used by the
// writer and by the drift check, so the two can never disagree about what
// "already current" means.
//
// A file with CRLF line endings — a Windows checkout with core.autocrlf — gets
// the block in CRLF too. Built in LF, it never equals what is on disk, so the
// drift check would call the file out of date straight after 'jaira update',
// and the update would leave the file with mixed endings.
func managedBlock(s, note string) (string, bool) {
	start, end, ok := agentfile.Bounds(s)
	if !ok {
		return "", false
	}
	// The file's own lines decide, not the block: a CRLF file whose block an
	// older build wrote in LF would otherwise keep it in LF for good.
	outside := s[:start] + s[end+len(jairaMarkerEnd):]
	if strings.TrimSpace(outside) == "" {
		outside = s // nothing but the block: it is the file
	}
	nl := lineEnding(outside)
	note = strings.ReplaceAll(note, "\n", nl)
	newBlock := jairaMarkerStart + nl + note + nl + jairaMarkerEnd
	if localRel := strings.Index(s[start:end], jairaMarkerLocal); localRel >= 0 {
		localIdx := start + localRel
		preserved := strings.TrimRight(s[localIdx+len(jairaMarkerLocal):end], "\r\n")
		newBlock = jairaMarkerStart + nl + note + nl + nl + jairaMarkerLocal + preserved + nl + jairaMarkerEnd
	}
	return s[:start] + newBlock + s[end+len(jairaMarkerEnd):], true
}

// agentFiles are the instruction files coding agents read.
var agentFiles = agentfile.Names

// The choices 'jaira update --agent-file' takes.
const (
	AgentFileAgents = "agents"
	AgentFileClaude = "claude"
	AgentFileBoth   = "both"
)

// agentFileChoices maps a choice to the files that carry the block under it.
var agentFileChoices = map[string][]string{
	AgentFileAgents: {"AGENTS.md"},
	AgentFileClaude: {"CLAUDE.md"},
	AgentFileBoth:   agentFiles,
}

// claudeImport is what makes Claude Code read AGENTS.md while a CLAUDE.md
// exists: Claude Code reads AGENTS.md only where there is no CLAUDE.md, and
// otherwise only through an import line. The comment above it is what lets a
// later choice take the import out again without touching one the user wrote.
const claudeImport = "<!-- jaira: the jaira block lives in AGENTS.md -->\n@AGENTS.md\n"

// includedFile is the agent file the other one includes with an '@' line of
// its own ('@AGENTS.md' in CLAUDE.md), "" where neither does. A reader of the
// including file gets the included one as well, so the block belongs there
// alone, or every request carries it twice. Where both include each other,
// AGENTS.md, which more tools read, is the one. An import of a file that is not
// there counts only when this run is about to write it (planned).
func includedFile(root string, planned []string) string {
	for i, name := range agentFiles {
		other := agentFiles[(i+1)%len(agentFiles)]
		b, err := os.ReadFile(filepath.Join(root, other))
		if err != nil || !includes(string(b), name) {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, name)); err != nil && !slices.Contains(planned, name) {
			continue // an import of a file that is not there gives nothing
		}
		return name
	}
	return ""
}

// includes reports whether s imports the file name at its side.
func includes(s, name string) bool {
	// The block's own text is jaira's and imports nothing; its local area is
	// somebody's and does.
	if start, end, ok := agentfile.Bounds(s); ok {
		s = s[:start] + "\n" + agentfile.Local(s) + "\n" + s[end+len(jairaMarkerEnd):]
	}
	return regexp.MustCompile(`(?m)(^|\s)@(\./)?` + regexp.QuoteMeta(name) + `($|\s|[.,;:)](\s|$))`).MatchString(prose(s))
}

var fenceRe = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")

// prose is s without what markdown reads as code or as a comment: fenced and
// indented blocks, code spans and HTML comments. An '@' in those imports
// nothing.
func prose(s string) string {
	var lines []string
	fence := ""
	blank, indented := true, false
	for _, line := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		m := fenceRe.FindStringSubmatch(line)
		if fence != "" {
			// Closed by the same sign, at least as long, and nothing after it.
			if m != nil && strings.HasPrefix(m[1], fence) && strings.TrimSpace(m[2]) == "" {
				fence = ""
			}
			continue
		}
		// A run of backticks with a backtick after it is a code span, not a fence.
		if m != nil && (m[1][0] == '~' || !strings.Contains(m[2], "`")) {
			fence, blank = m[1], false
			continue
		}
		empty := strings.TrimSpace(line) == ""
		// Indented code starts after a blank line; further down a paragraph
		// or a list the indent is only layout.
		indented = !empty && (strings.HasPrefix(line, "    ") || strings.HasPrefix(line, "\t")) && (blank || indented)
		blank = empty
		if !indented {
			lines = append(lines, line)
		}
	}
	s = strings.Join(lines, "\n")

	// Spans and comments, whichever opens first: a '<!--' inside code opens no
	// comment, and a backtick inside a comment opens no code.
	var b strings.Builder
	for i := 0; i < len(s); {
		switch {
		case strings.HasPrefix(s[i:], "<!--"):
			end := strings.Index(s[i+4:], "-->")
			if end < 0 {
				return b.String()
			}
			i += 4 + end + 3
			b.WriteByte(' ')
		case s[i] == '`':
			n := backticks(s[i:])
			j := i + n
			for j < len(s) && !(s[j] == '`' && backticks(s[j:]) == n) {
				if s[j] == '`' {
					j += backticks(s[j:])
				} else {
					j++
				}
			}
			if j >= len(s) || strings.Contains(s[i:j], "\n\n") {
				i += n // no partner: the backticks are text
			} else {
				i = j + n
			}
			b.WriteByte(' ')
		default:
			b.WriteByte(s[i])
			i++
		}
	}
	return b.String()
}

func backticks(s string) int {
	return len(s) - len(strings.TrimLeft(s, "`"))
}

// sameFile reports whether a and b at root are one file, as a link from one to
// the other makes them: taking the block out of one would take it out of both.
func sameFile(root, a, b string) bool {
	ia, errA := os.Stat(filepath.Join(root, a))
	ib, errB := os.Stat(filepath.Join(root, b))
	return errA == nil && errB == nil && os.SameFile(ia, ib)
}

// announceOnce writes the block into names, or, where one agent file includes
// the other, into the included one alone, and takes the second copy out of the
// including one. The write comes first: a failure in between leaves two blocks,
// not none.
func announceOnce(root string, names []string, lanes []LaneFact, dry bool) (written []string, err error) {
	one := includedFile(root, names)
	if one == "" || len(names) == 0 {
		return announceIn(root, names, lanes, dry)
	}
	written, err = announceIn(root, []string{one}, lanes, dry)
	if err != nil {
		return written, err
	}
	for _, name := range agentFiles {
		if name == one || sameFile(root, name, one) {
			continue
		}
		action, rerr := dropSecondBlock(root, name, one, dry)
		if rerr != nil {
			return written, rerr
		}
		if action != "" {
			written = append(written, name+" ("+action+")")
		}
	}
	return written, nil
}

// dropSecondBlock takes the block out of name, whose reader gets the one in
// keep. A local area written by hand stays in name as ordinary text, unless
// the local area of keep says exactly the same.
func dropSecondBlock(root, name, keep string, dry bool) (action string, err error) {
	path := filepath.Join(root, name)
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", nil
	} else if err != nil {
		return "", err
	}
	s := string(b)
	start, end, ok := agentfile.Bounds(s)
	if !ok {
		return "", nil
	}
	nl := lineEnding(s)
	local := strings.Trim(strings.TrimPrefix(agentfile.Local(s), jairaMarkerLocal), "\r\n")
	if local != "" {
		kept, err := os.ReadFile(filepath.Join(root, keep))
		if err != nil && !os.IsNotExist(err) {
			return "", err
		}
		lf := func(t string) string { return strings.ReplaceAll(t, "\r\n", "\n") }
		if lf(local) == lf(strings.Trim(strings.TrimPrefix(agentfile.Local(string(kept)), jairaMarkerLocal), "\r\n")) {
			local = ""
		}
	}
	var parts []string
	for _, p := range []string{s[:start], local, s[end+len(jairaMarkerEnd):]} {
		if p = strings.Trim(p, "\r\n"); p != "" {
			parts = append(parts, p)
		}
	}
	if !dry {
		if err := os.WriteFile(path, []byte(strings.Join(parts, nl+nl)+nl), 0o644); err != nil {
			return "", err
		}
	}
	return "second block removed, " + keep + " carries it", nil
}

// chosenAgentFiles is where the block goes when nobody says: the files that
// already carry it. The choice lives in the files themselves rather than in a
// setting — a board whose CLAUDE.md has no block is a board somebody chose to
// keep it out of, and every teammate's clone reads that the same way. With no
// block anywhere, both get one, which is what jaira always did.
func chosenAgentFiles(root string) []string {
	if have := filesWithBlock(root); len(have) > 0 {
		return have
	}
	return agentFiles
}

// filesWithBlock are the agent instruction files at root that carry the block.
func filesWithBlock(root string) []string {
	var have []string
	for _, name := range agentFiles {
		b, err := os.ReadFile(filepath.Join(root, name))
		if err == nil && strings.Contains(string(b), jairaMarkerStart) {
			have = append(have, name)
		}
	}
	return have
}

// AnnounceInAgentFiles writes the note into the agent instruction files that
// carry it — see chosenAgentFiles.
func AnnounceInAgentFiles(root string, lanes []LaneFact) (written []string, err error) {
	return announceOnce(root, chosenAgentFiles(root), lanes, false)
}

// RenewInAgentFiles rewrites the block in the files that already carry it and
// nowhere else. It is what a board brought up to date without anybody asking
// may do: refreshing a block somebody keeps is expected, creating AGENTS.md or
// CLAUDE.md in a repository that has neither is not — that stays the act of
// 'jaira init' and 'jaira update'.
//
// A block a newer jaira wrote (BlockVersion) is left byte for byte and named
// in newer: two people on two versions in one repository would otherwise
// rewrite it back and forth, one commit each.
func RenewInAgentFiles(root string, lanes []LaneFact) (written, newer []string, err error) {
	var names []string
	for _, name := range filesWithBlock(root) {
		b, _ := os.ReadFile(filepath.Join(root, name))
		if v := BlockVersion(string(b)); v != "" && release.Current != "dev" && release.Newer(v, release.Current) {
			newer = append(newer, name+" ("+v+")")
			continue
		}
		names = append(names, name)
	}
	// Beside a newer block nothing is moved: that jaira says where it goes.
	if len(newer) > 0 {
		written, err = announceIn(root, names, lanes, false)
	} else {
		written, err = announceOnce(root, names, lanes, false)
	}
	return written, newer, err
}

// PreviewAgentFiles reports what AnnounceInAgentFiles (choice "") or ChooseAgentFiles(choice)
// would write, in the same words, and writes nothing.
func PreviewAgentFiles(root, choice string, lanes []LaneFact) ([]string, error) {
	if choice == "" {
		return announceOnce(root, chosenAgentFiles(root), lanes, true)
	}
	return chooseAgentFiles(root, choice, lanes, true)
}

// ChooseAgentFiles puts the note into the files of one choice and takes it out
// of the others, so the next write without a choice keeps to it.
func ChooseAgentFiles(root, choice string, lanes []LaneFact) (written []string, err error) {
	return chooseAgentFiles(root, choice, lanes, false)
}

func chooseAgentFiles(root, choice string, lanes []LaneFact, dry bool) (written []string, err error) {
	keep, ok := agentFileChoices[choice]
	if !ok {
		return nil, fmt.Errorf("unknown agent file %q: want %s, %s or %s",
			choice, AgentFileAgents, AgentFileClaude, AgentFileBoth)
	}
	// Under an include somebody wrote, the choice cannot put a second block
	// in, nor move the only one into the including file. jaira's own import
	// does not count: this choice removes it.
	if one := includedFile(root, keep); one != "" && !(one == "AGENTS.md" && choice != AgentFileAgents && jairaImportOnly(root)) {
		if !slices.Contains(keep, one) {
			return nil, fmt.Errorf("%s is included by the other agent file, so the block belongs in it; take that '@%s' line out first", one, one)
		}
		return announceOnce(root, keep, lanes, dry)
	}
	written, err = announceIn(root, keep, lanes, dry)
	if err != nil {
		return written, err
	}
	claudeGone := false
	for _, name := range agentFiles {
		if slices.Contains(keep, name) || sameFile(root, name, keep[0]) {
			continue
		}
		action, rerr := removeBlock(filepath.Join(root, name), dry)
		if rerr != nil {
			return written, rerr
		}
		if action != "" {
			written = append(written, name+" ("+action+")")
		}
		// A dry run leaves the file the real run would have deleted, and
		// setClaudeImport would then report an import into it.
		if dry && name == "CLAUDE.md" && action == "deleted" {
			claudeGone = true
		}
	}
	if claudeGone {
		return written, nil
	}
	action, ierr := setClaudeImport(filepath.Join(root, "CLAUDE.md"), choice == AgentFileAgents, dry)
	if ierr != nil {
		return written, ierr
	}
	if action != "" {
		written = append(written, "CLAUDE.md ("+action+")")
	}
	return written, nil
}

// jairaImportOnly reports whether CLAUDE.md includes AGENTS.md through the
// import jaira wrote and no other.
func jairaImportOnly(root string) bool {
	b, err := os.ReadFile(filepath.Join(root, "CLAUDE.md"))
	if err != nil {
		return false
	}
	// In LF: a CRLF checkout turns jaira's own lines into CRLF.
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	return strings.Contains(s, claudeImport) && !includes(strings.Replace(s, claudeImport, "", 1), "AGENTS.md")
}

// removeBlock takes the managed block out of a file and deletes the file when
// nothing else is left in it — a file holding only jaira's block is one jaira
// created, and an empty CLAUDE.md would still hide AGENTS.md from Claude Code.
func removeBlock(path string, dry bool) (action string, err error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	s := string(b)
	start := strings.Index(s, jairaMarkerStart)
	end := strings.Index(s, jairaMarkerEnd)
	if start < 0 || end <= start {
		return "", nil
	}
	if strings.Contains(s[start:end], jairaMarkerLocal) {
		// The local area is the one part of the block somebody wrote by hand.
		// Taking the block out would delete it, so it is refused instead.
		return "", fmt.Errorf("%s: its jaira block has a %s area written by hand; move that text out of the block first",
			filepath.Base(path), jairaMarkerLocal)
	}
	before := strings.TrimRight(s[:start], "\n")
	after := strings.TrimLeft(s[end+len(jairaMarkerEnd):], "\n")
	rest := before + "\n"
	if before != "" && after != "" {
		// A blank line, or the paragraphs either side would run into one.
		rest += "\n"
	}
	rest += after
	if strings.TrimSpace(rest) == "" {
		if !dry {
			if err := os.Remove(path); err != nil {
				return "", err
			}
		}
		return "deleted", nil
	}
	if strings.TrimSpace(s[:start]) == "" {
		rest = strings.TrimLeft(rest, "\n")
	}
	if !dry {
		if err := os.WriteFile(path, []byte(rest), 0o644); err != nil {
			return "", err
		}
	}
	return "block removed", nil
}

// setClaudeImport adds or removes jaira's import of AGENTS.md in an existing
// CLAUDE.md. It never creates the file: with no CLAUDE.md, Claude Code reads
// AGENTS.md on its own. An import the user wrote themselves is left alone.
func setClaudeImport(path string, want bool, dry bool) (action string, err error) {
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return "", nil
		}
		return "", err
	}
	s := string(b)
	nl := lineEnding(s)
	ours := claudeImport
	if crlf := strings.ReplaceAll(claudeImport, "\n", "\r\n"); strings.Contains(s, crlf) {
		ours = crlf
	}
	has := strings.Contains(s, ours)
	switch {
	case want && !has && !hasLine(s, "@AGENTS.md"):
		s = strings.ReplaceAll(claudeImport+"\n", "\n", nl) + s
		action = "imports AGENTS.md"
	case !want && has:
		s = strings.TrimLeft(strings.Replace(s, ours, "", 1), "\r\n")
		action = "import of AGENTS.md removed"
	default:
		return "", nil
	}
	if dry {
		return action, nil
	}
	return action, os.WriteFile(path, []byte(s), 0o644)
}

func hasLine(s, line string) bool {
	for _, l := range strings.Split(s, "\n") {
		if strings.TrimSpace(l) == line {
			return true
		}
	}
	return false
}

func announceIn(root string, names []string, lanes []LaneFact, dry bool) (written []string, err error) {
	for _, name := range names {
		path, action, ferr := announceInAgentFile(root, name, lanes, dry)
		if ferr != nil {
			return written, ferr
		}
		if action != "unchanged" {
			written = append(written, filepath.Base(path)+" ("+action+")")
		}
	}
	return written, nil
}

// announceInAgentFile writes the note into one file, creating it if absent.
//
// It reports what it did rather than doing it quietly, because editing a file
// the user wrote is not something a tool should do invisibly.
func announceInAgentFile(root, name string, lanes []LaneFact, dry bool) (path string, action string, err error) {
	path = filepath.Join(root, name)
	note := noteFor(root, lanes)
	block := jairaMarkerStart + "\n" + versioned(note) + "\n" + jairaMarkerEnd + "\n"

	existing, readErr := os.ReadFile(path)
	if readErr != nil {
		if !os.IsNotExist(readErr) {
			return path, "", readErr
		}
		if !dry {
			if err := os.WriteFile(path, []byte(block), 0o644); err != nil {
				return path, "", err
			}
		}
		return path, "created", nil
	}

	s := string(existing)
	// The local marker only counts when it sits strictly inside the managed
	// block; one written before the start marker or after the end marker is
	// ordinary user text, not the boundary, and is left alone. That rule lives
	// in managedBlock, which the drift check reads too.
	bare := withoutVersion(s)
	if updated, ok := managedBlock(bare, note); ok {
		if updated == bare {
			return path, "unchanged", nil
		}
		updated, _ = managedBlock(bare, versioned(note))
		if !dry {
			if err := os.WriteFile(path, []byte(updated), 0o644); err != nil {
				return path, "", err
			}
		}
		return path, "updated", nil
	}

	sep := "\n"
	if !strings.HasSuffix(s, "\n") {
		sep = "\n\n"
	}
	// In the file's own line endings, as managedBlock rewrites it, or the
	// block just appended reads as drifted at once.
	nl := lineEnding(s)
	sep = strings.ReplaceAll(sep, "\n", nl)
	block = strings.ReplaceAll(block, "\n", nl)
	if !dry {
		if err := os.WriteFile(path, []byte(s+sep+block), 0o644); err != nil {
			return path, "", err
		}
	}
	return path, "appended", nil
}
