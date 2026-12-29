package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/hook"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/milestone"
	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// refs is this process's link between the ticket store and the refs tickets
// travel on. It is a package variable for the same reason the store's Actor is
// set in one place: every command opens its store through openStore, and a
// command that had to remember to wire this up itself would be a command that
// silently stops carrying tickets to the team.
var refs *refsync.Syncer

// attachRefs makes every write through this store also queue the ticket for its
// ref. me is every name of this user in s, the first the one they act under.
func attachRefs(s *ticket.Store, me []string) {
	refs = newSyncer(s, me, shownName)
	// Asked right after a fetch, which may have brought a new people list: the
	// names shown from here on come from the same reading of it.
	refs.WhoIsMe = func() func(string) bool {
		list, git := coreidentity.Lookup(s.Root)
		peopleCache = list
		return coreidentity.MatcherOf(coreidentity.AliasesIn(list, git))
	}
	refs.PR = &refsync.PRPoll{Run: prRun, Look: prLook}
	openedStore = s
}

// newSyncer is the one place a store's ref syncer is wired: the settings'
// remote for this repository, "mine" through core/identity (aliases included,
// so this package holds no second opinion about who someone is), and the name
// func a refusal prints people by. The store records its writes through it and
// reads the tickets that have no file here from it, so list, next and show are
// never half a board. It touches nothing of the process: 'jaira web' has one per
// board. me is as for attachRefs, name is what the syncer prints a person as.
func newSyncer(s *ticket.Store, me []string, name func(string) string) *refsync.Syncer {
	// The machine-wide setting in settings.json is only a default, and this
	// resolves it against the repository actually in front of us. Everything
	// downstream reads the answer off Repo.Remote rather than resolving it again,
	// so a command costs the git calls once.
	y := refsync.New(s, settings.Load().RemoteFor(s.Root), s.Actor)
	y.IsMine = func(assignee string) bool {
		return assignee != "" && coreidentity.IsMe(s.Root, assignee)
	}
	y.Me = me
	y.WhoIsMe = func() func(string) bool { return coreidentity.Matcher(s.Root) }
	y.Name = name
	y.Kept = func(id, path string) {
		h := ticket.Handle(id)
		_ = warnRef(map[string]any{"ticket": h, "kept": path},
			"jaira: the file of %s here gave way to its ref, and held something the ref never had\n  your file is kept in %s", h, path)
	}
	s.Recorder = y
	s.Source = y
	return y
}

// fireHook calls the user's script for a move or a claim, for delivery that
// does not wait for the other side to fetch. It is best effort by design: see
// core/hook.
func fireHook(name string, s *ticket.Store, t *ticket.Ticket) {
	fireHookAs(name, s.Root, s.Actor, t)
}

// fireHookAs is fireHook for a caller that holds the actor and root itself:
// the page reads them under its lock and runs the script after releasing it.
func fireHookAs(name, root, actor string, t *ticket.Ticket) {
	script := settings.Load().Hook
	if script == "" || t == nil {
		return
	}
	hook.Run(script, hook.Event{
		Name: name, ID: t.ID, Title: t.Title, Status: t.Status,
		Assignee: t.Assignee, Actor: actor, Root: root,
	})
}

// fileOnRefOnly sends a ticket to its ref and, if the remote accepted it, takes
// the local file away again.
//
// This is the one place the two storage modes are decided, and it is decided
// once: a board with a remote keeps an unworked ticket on its ref only, a board
// without one keeps the file, exactly as before. Every other command reads
// whichever is there and does not need to know which mode it is in.
//
// Why the file goes: while nobody is working a ticket, a file in somebody's
// checkout is a copy that a merge can duplicate and that hides who the ticket
// belongs to. 'jaira pull' is what brings it back, for exactly one clone.
//
// A ticket that could not be sent keeps its file, but for a new one that only the
// network kept from going out: see newOnRef.
//
// The second return value is why the file stayed, and it is the whole point of
// the signature: a bare false is what let 'jaira create' choose the file mode in
// silence, so that seventeen tickets were written to disk and no command said
// so. The caller prints this.
func fileOnRefOnly(y *refsync.Syncer, t *ticket.Ticket) (onRefOnly bool, why error) {
	if t == nil {
		return false, nil
	}
	if err := y.Usable(); err != nil {
		return false, err
	}
	if err := sendFile(y, t); err != nil {
		return false, err
	}
	if err := os.Remove(t.Path); err != nil {
		return false, err
	}
	return true, nil
}

// newOnRef is fileOnRefOnly for a ticket just created. Without a network the
// ticket is on its ref in this clone and goes out with a later command, so its
// file goes as well; why then says that nobody else has it yet.
func newOnRef(y *refsync.Syncer, t *ticket.Ticket) (onRefOnly bool, why error) {
	onRefOnly, why = fileOnRefOnly(y, t)
	if !errors.Is(why, gitref.ErrOffline) {
		return onRefOnly, why
	}
	if b, err := os.ReadFile(t.Path); err != nil || !y.Repo.HadNewest(t.ID, b) || os.Remove(t.Path) != nil {
		return false, why
	}
	return true, why
}

// sendFile sends what is queued and says what became of t, a ticket just written
// here: nil once its ref on the remote has had what t says.
func sendFile(y *refsync.Syncer, t *ticket.Ticket) error {
	reports, err := y.Flush()
	if err != nil {
		printReports(reports)
		return err
	}
	// The same flush can meet OTHER tickets, and only this call ever hears of
	// one that is not on file.
	for _, r := range reports {
		if r.ID != t.ID && r.TicketLine() != "" {
			printReports([]refsync.Report{r})
		}
	}
	for _, r := range reports {
		switch {
		case r.ID != t.ID:
		case r.Outcome == outbox.Sent:
			return nil
		case r.TicketLine() != "":
			return errors.New(r.TicketLine())
		case r.Err != nil:
			return fmt.Errorf("the write is %s: %w", r.Outcome, r.Err)
		default:
			return fmt.Errorf("the write is %s", r.Outcome)
		}
	}
	if _, waits := y.Pending(t.ID); waits {
		// The queue stopped at an earlier write, for a reason that holds for
		// every write behind it.
		if len(reports) > 0 && reports[len(reports)-1].Err != nil {
			return fmt.Errorf("the write is %s: %w", outbox.Unsent, reports[len(reports)-1].Err)
		}
		return errors.New("the write waits to be sent")
	}
	// Another flush of this board may have taken it along: two tickets created at
	// once, and the first to send sends both. Whether that one lost is asked first:
	// a write that takes the one before it back within a second is, byte for byte,
	// a state the ref has had.
	content := bytes.ReplaceAll(t.Doc().Bytes(), []byte("\r\n"), []byte("\n"))
	if y.Box.Lost(t.ID, outbox.OpWrite, content) {
		return fmt.Errorf("the write is %s: %w", outbox.Rejected, gitref.ErrRaceLost)
	}
	if y.Repo.Had(t.ID, content) {
		return nil
	}
	if y.Box.Refused(t.ID) != "" {
		// That flush sent it, and somebody else had written first.
		return fmt.Errorf("the write is %s: %w", outbox.Rejected, gitref.ErrRaceLost)
	}
	return errors.New("nothing was queued for this ticket")
}

// putOnRef is fileOnRefOnly for a ticket that already exists as a file: it
// queues the bytes that are on disk now and then goes through the same send and
// remove.
//
// It is the way back for a ticket created while the board had no usable remote.
// Nothing about that is specific to how the ticket got here — Record leases the
// empty string for a ticket with no ref, which is exactly "I expect this ref not
// to exist", the same compare-and-swap a freshly created ticket makes.
func putOnRef(t *ticket.Ticket) (onRefOnly bool, why error) {
	if t == nil {
		return false, nil
	}
	if err := refs.Usable(); err != nil {
		return false, err
	}
	content, err := os.ReadFile(t.Path)
	if err != nil {
		return false, err
	}
	if err := refs.Record(t.ID, content); err != nil {
		return false, err
	}
	return fileOnRefOnly(refs, t)
}

// noRefReason renders why a ticket is not on a ref as the line a person can act
// on: which remote was looked for, and what git said about it. Every command
// that has to say it — 'jaira create' in its own words, 'jaira whoami', and the
// --json field beside them — says it from here, so the three cannot drift apart.
//
// The diagnostic itself is gitref's (Repo.NoRemoteHint names the remote, the
// remotes this repository does have, and the git config line that sets it).
// This only puts it where the state is created instead of at the end of the
// chain.
//
// It branches on the two halves of gitref.ErrNoRepo because they need opposite
// words. A repository whose remote is missing has a name that was looked for,
// remotes it does have, and a git config line that settles it — all of which
// gitref already writes. A directory that is no repository at all has none of
// that: naming a remote there is an invented problem, and the raw
// "gitref: no repository or no such remote" was the reader's only clue that the
// advice did not apply.
func noRefReason(why error) string {
	if why == nil {
		return "this board does not carry tickets on refs"
	}
	if errors.Is(why, gitref.ErrNoGitRepo) {
		return "this board is not in a git repository, so there is no remote to carry a ref"
	}
	if errors.Is(why, gitref.ErrNoGit) {
		return "git is not available on PATH, so nothing can be pushed to a ref"
	}
	if errors.Is(why, gitref.ErrOffline) {
		return "the remote could not be reached"
	}
	if errors.Is(why, gitref.ErrDenied) {
		return "the remote does not let you write"
	}
	// Everything a reader can act on is already in gitref's own sentence: the
	// remote name that was looked for, the remotes this repository really has,
	// and the git config line that settles it. So it is asked for by name —
	// Repo.NoRemoteHint — rather than cut back out of the error text, which tied
	// this line to how Usable concatenated it: a changed format would have missed
	// silently and left the reader with a line naming nothing. Nothing is wrapped
	// around it either: "no remote \"origin\" — this repository has no remotes"
	// already is the sentence, and a second framing in front of it only says the
	// same thing twice.
	if errors.Is(why, gitref.ErrNoRepo) && refs != nil && refs.Repo != nil {
		return refs.Repo.NoRemoteHint()
	}
	// Nothing to ask: no repo on this process (refsync.Syncer.Usable returns a
	// naked sentinel for a nil syncer), or an error from somewhere else. Say the
	// one thing still known instead of printing the sentinel at somebody.
	return "this board has no usable remote"
}

// canReachARef reports whether the board could carry tickets on refs once
// somebody configures a remote. It is false where there is no repository, and
// that is what keeps 'jaira create' from advising a command that cannot work
// there however the user answers.
func canReachARef(why error) bool {
	return !errors.Is(why, gitref.ErrNoGitRepo) && !errors.Is(why, gitref.ErrNoGit)
}

// openedStore is the store this command opened, remembered so the work that
// happens after the command — sending queued writes, and taking a backup when
// one is due — does not have to find the board a second time.
var openedStore *ticket.Store

// afterCommand is the background work that follows any command: send what this
// process queued, bring the refs up to date, and take the board's backup when
// one is due.
//
// None of it is on the command path. The flush only runs when this process
// actually wrote something or a typed 'jaira fetch' asked for it, and the other two only decide — a file read — and
// leave the work to a detached child. That is what lets a read command stay
// instant while somebody who only ever reads still learns that a ticket was
// assigned to them.
func afterCommand() {
	flushRefs()
	tellLostRaces(false)
	maybeFetch(openedStore)
	maybeSnapshot(openedStore)
}

// maybeFetch spawns a detached 'jaira fetch' when the last one is older than
// the configured interval.
//
// Deliberately not inside 'jaira list': a read command must never wait for a
// remote. The fetch happens beside the command, in another process, and its
// result is there for the next one.
func maybeFetch(s *ticket.Store) {
	if s == nil || refs.Usable() != nil {
		return
	}
	dir := refs.RepoState()
	every := settings.Load().FetchInterval()
	refs.SpawnFetch(dir, s.Root, every)
	spawnJournalSync(dir, s.Root, every)
	// What this command wrote has just been tried; anybody else's command is
	// the chance for what an earlier one could not send.
	if !refs.Dirty() {
		refs.SpawnResend(dir, s.Root)
	}
}

// resolveID turns whatever the user typed — a full id, a prefix, or the
// six-character handle the board prints everywhere — into the full id.
//
// The ref commands need this and the others do not: every other command reaches
// the ticket through the store, which resolves handles itself, while these
// address a ref by name and a ref named after a handle does not exist. Written
// as its own step rather than inside each command, because a handle failing for
// three commands and working for twenty is worse than it failing for all of
// them.
func resolveID(s *ticket.Store, arg string) string {
	if t, err := s.Load(arg); err == nil && t.ID != "" {
		return t.ID
	}
	// A ticket with neither file nor ref is still known by its unsent write.
	if refs != nil {
		queued, _ := refs.Box.List()
		for _, e := range queued {
			if e.Kind == outbox.KindTicket && strings.EqualFold(ticket.Handle(e.ID), arg) {
				return e.ID
			}
		}
	}
	return ticket.NormalizeIDPrefix(arg)
}

// flushRefs sends what this command queued, and is called once after the
// command has finished — including after it failed, because a ticket the
// command did manage to write is a ticket the team should see.
//
// It sends nothing, and touches no network, unless this process actually queued
// something. A read command therefore stays entirely off the network, which is
// what keeps 'jaira list' instant; what is still waiting then goes out from a
// detached fetch (maybeFetch).
//
// It sends what the other working trees of this clone could not send as well:
// each has a queue of its own, and the tree a ticket was worked in may never
// run a command again.
func flushRefs() {
	if !refs.Dirty() {
		return
	}
	reports, others, err := refs.FlushAll()
	printReports(reports)
	warnOtherTrees(others)
	if err != nil {
		warnRef(map[string]any{"error": err.Error()},
			"jaira: warning: the ticket could not be sent to the remote: %v\n  it stays queued; %s", err, whenSent)
	}
}

// warnOtherTrees says which other working trees of this clone could not send what
// waits in them. This tree's own writes are not concerned, so no command fails
// for it.
func warnOtherTrees(err error) {
	if err != nil {
		warnRef(map[string]any{"error": err.Error()},
			"jaira: warning: writes waiting in another worktree could not be sent: %v\n  what waits there stays queued; %s", err, whenSent)
	}
}

// whenSent is the promise every line about an unsent write ends in.
const whenSent = "it goes out with the next jaira command, from any worktree of this repository"

// printReports says what a send left in the queue, on stderr. What the remote
// refused is on file, and tellLostRaces says it: a ticket still held from an
// earlier send is not, and is said here every time.
func printReports(reports []refsync.Report) {
	var unsent []string
	why := ""
	for _, r := range reports {
		key, name := refSubject(r.Kind, r.ID, r.File)
		if r.TicketLine() != "" {
			if !r.OnFile {
				payload, text := lostLine(r, openedStore)
				warnRef(payload, "%s", text)
			}
			continue
		}
		switch r.Outcome {
		case outbox.Sent:
			// The normal case says nothing. A line on every write would be
			// noise on the one path every command takes.
		case outbox.Unsent:
			// One line for all of them, after the loop: the network is a
			// property of the machine, not of the ticket.
			unsent = append(unsent, name)
			if errors.Is(r.Err, gitref.ErrOffline) {
				why = "the remote was not reached; "
			}
			if g.jsonOut {
				warnRef(map[string]any{key: r.ID, "outcome": "unsent"}, "")
			}
		case outbox.Failed:
			warnRef(map[string]any{key: r.ID, "outcome": "failed", "error": errText(r.Err)},
				"jaira: %s could not be sent: %v\n  it stays queued; %s", name, r.Err, whenSent)
		}
	}
	if len(unsent) > 0 && !g.jsonOut {
		warnRef(nil, "jaira: %swritten here and not sent yet: %s\n  %s",
			why, strings.Join(unsent, ", "), whenSent)
	}
}

// refGoneLine is what a fetch and a pull say when they lift the refusal of a
// ticket somebody took off its ref.
func refGoneLine(id string) string {
	return ticket.Handle(id) + " was taken off its ref by somebody else; your file is unchanged, and the next write puts the ticket back"
}

// tellLostRaces prints the refused writes on file and then removes them, whoever
// met them: this command, one in another tree, the board or a detached fetch. In
// that order, and only when the printing succeeded: a command can die on its
// output ('2>&1 | head -n 1'), and a line two commands tell is better than one
// nobody has seen. Nothing else removes one, and this only what it printed.
//
// A --json command tells only what it met itself: the cockpit runs one on every
// refresh and reads nothing but its stdout. all is for the two that end a refusal,
// fetch and pull. They call it before they take the other version in, because
// told after that the advice would have the write made twice.
func tellLostRaces(all bool) {
	// The background fetch itself has nobody to tell.
	if openedStore == nil || refs.Usable() != nil || background {
		return
	}
	lost := refs.LostRaces()
	if g.jsonOut && !all {
		lost = slices.DeleteFunc(lost, func(l refsync.LostRace) bool { return !refs.FiledHere(l) })
	}
	var errs []error
	for _, l := range lost {
		if refs.Settled(l) {
			continue // resolved since: it goes from file unsaid
		}
		payload, text := lostLine(l.Report, openedStore)
		errs = append(errs, warnRef(payload, "%s", text))
	}
	if errors.Join(errs...) == nil {
		refs.Told(lost)
	}
}

// lostLine is what is said about a refused write: the payload for --json and the
// sentence with the next step. here is the board it is said on.
func lostLine(r refsync.Report, here *ticket.Store) (payload map[string]any, text string) {
	key, name := refSubject(r.Kind, r.ID, r.File)
	if line := r.TicketLine(); line != "" && r.Op != outbox.OpDelete {
		payload = map[string]any{key: r.ID, "outcome": r.Outcome, "root": r.Root}
		if r.Merged && r.Outcome != outbox.Held {
			payload["outcome"] = "merged"
		}
		if len(r.Fields) > 0 {
			payload["fields"] = r.Fields
		}
		if len(r.Notes) > 0 {
			payload["notes"] = r.Notes
		}
		if r.Winner != nil {
			payload["winner"] = r.Winner
		}
		if where := otherTree(r.Root, here); where != "" {
			line += "\n  this is about the file" + where
		}
		if r.Kept != "" {
			payload["kept"] = r.Kept
			line += "\n  your version is kept in " + r.Kept
		}
		return payload, "jaira: " + line
	}
	if r.Merged {
		return map[string]any{key: r.ID, "outcome": "merged", "conflicts": r.Conflicts},
			fmt.Sprintf("jaira: %s: someone else wrote it first; your edit was merged into their version and goes out with the next send%s",
				name, mergedClashes(r.Conflicts))
	}
	if r.Taken {
		who := "somebody else wrote it as well"
		if r.Winner != nil {
			who = r.Winner.Beside()
		}
		return map[string]any{key: r.ID, "outcome": "filed", "winner": r.Winner, "root": r.Root, "kept": r.Kept},
			// 'jaira show' would print the filed file, where this tree has it.
			fmt.Sprintf("jaira: %s was sent, but the file you filed away lacks a change: %s\n  'git show %s:%s.md' prints what the remote has; the filed version is kept in %s",
				ticket.Handle(r.ID), who, gitref.RefName(r.ID), r.ID, r.Kept)
	}
	line := "someone else wrote it first"
	if r.Winner != nil {
		line = r.Winner.Describe()
	} else if r.Kind == outbox.KindTicket {
		line = "somebody else took the ticket off its ref"
	}
	payload = map[string]any{key: r.ID, "outcome": "rejected", "winner": r.Winner, "root": r.Root}
	if r.Kept != "" {
		payload["kept"] = r.Kept
	}
	return payload, fmt.Sprintf("jaira: %s was not sent: %s\n  %s", name, line, rejectedAdvice(r, here))
}

// refSubject names what an outbox report is about: the key an agent reading
// --json looks it up under, and the word a person sees on the line.
//
// The two kinds are not interchangeable. A ticket is addressed by a handle,
// the last six characters of its id, which is what every other jaira message
// prints and what the user types back. A milestone is known by its name, which
// the file it travels under carries (<name>-<ID>.md); a name put through
// ticket.Handle comes out as its last six characters — 'next-release' printed
// as 'elease', a word that names nothing and that no command accepts. An entry
// an older build queued has no file and was keyed by its name. An epic is
// keyed by its name and has no file.
func refSubject(kind outbox.Kind, id, file string) (key, name string) {
	switch kind {
	case outbox.KindMilestone:
		if file == "" {
			return "milestone", id
		}
		return "milestone", milestone.FromBytes(file, nil).Name
	case outbox.KindEpic:
		return "epic", id
	case outbox.KindRoad:
		return "road", id
	}
	return "ticket", ticket.Handle(id)
}

// mergedClashes names the fields both sides changed in a merged milestone
// write: the winner's value was kept, and the other is in the file as a comment.
func mergedClashes(cs []milestone.Conflict) string {
	if len(cs) == 0 {
		return ""
	}
	var fields []string
	for _, c := range cs {
		fields = append(fields, c.Field)
	}
	return "\n  both changed " + strings.Join(fields, ", ") + ": theirs is kept, yours is written into the file as a comment"
}

// rejectedAdvice says what a lost race leaves behind, which differs by kind
// because the two are reconciled in different places.
//
// A ticket's refused write is normally merged (refsync.mergeRefusedTicket) and
// worded by Report.TicketLine. What reaches this could not be: a delete, a write
// of a removed working tree, one of an older state than this tree already sent,
// or one an older jaira refused. The local file is left alone until 'jaira fetch'
// puts the version that won into it (refsync.TakeRefused), so the command
// repeated after that lands on top of it. The fetch has to run in the tree that
// holds the file, which root names when it is not this one. A milestone has no card and no
// lane: its refused write stays queued and refsync merges it into the version
// that won, which flushRefs reports as merged. This advice is for one that was
// not merged this time: it is merged at the next send, or nothing of it was
// left to send. Telling a milestone writer their file is unchanged would be
// describing a ticket to them.
//
// An epic and a road are merged rather than lost (refsync.rebaseEpic and
// refsync.rebaseRoad), so they reach this line only when the merge could not be
// sent either; the merge stays queued.
func rejectedAdvice(r refsync.Report, here *ticket.Store) string {
	kept := ""
	if r.Kept != "" {
		kept = "\n  your version is kept in " + r.Kept
	}
	if r.Gone && r.Kept != "" {
		return "the worktree it was made in is gone: run 'jaira fetch', then repeat here what their version lacks" + kept
	}
	switch r.Kind {
	case outbox.KindMilestone:
		return "the remote's version wins; your edit stays queued and is merged into it at the next send, unless there is nothing of it left to send"
	case outbox.KindEpic, outbox.KindRoad:
		return "your change is merged onto theirs and stays queued; it goes out with the next command that writes, or with 'jaira fetch'"
	}
	if r.Op == outbox.OpDelete {
		// The file went with the command, so there is none a fetch could fill.
		h := ticket.Handle(r.ID)
		return "the ticket is still there, 'jaira show " + h + "' prints their version; to delete it all the same, run 'jaira delete " + h + "' again"
	}
	return "run 'jaira fetch'" + otherTree(r.Root, here) + " to take their version into your file, then repeat your command" + kept
}

// otherTree is " in <root>" for a working tree that is not here.
func otherTree(root string, here *ticket.Store) string {
	if root == "" || here != nil && (&ticket.Store{Root: root}).RealRoot() == here.RealRoot() {
		return ""
	}
	return " in " + root
}

// warnRef writes to stderr in whichever shape the caller asked for. Never
// stdout: a command's stdout is its result, and an agent parsing --json output
// must not find a status line in the middle of it.
func warnRef(payload map[string]any, format string, args ...any) error {
	if g.jsonOut {
		if b, err := json.Marshal(payload); err == nil {
			_, err = fmt.Fprintf(os.Stderr, "%s\n", b)
			return err
		}
	}
	_, err := fmt.Fprintf(os.Stderr, format+"\n", args...)
	return err
}

func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
