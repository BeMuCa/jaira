package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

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
// ref.
func attachRefs(s *ticket.Store) {
	set := settings.Load()
	// The machine-wide setting in settings.json is only a default, and this is
	// the one place per process that resolves it against the repository actually
	// in front of us. Everything downstream reads the answer
	// off refs.Repo.Remote rather than resolving it again, so a command costs the
	// git calls once.
	refs = refsync.New(s, set.RemoteFor(s.Root), s.Actor)
	// "Me" includes the aliases a person recorded, so core/identity answers it
	// rather than this package holding a second opinion about who someone is.
	refs.IsMine = func(assignee string) bool {
		return assignee != "" && coreidentity.IsMe(s.Root, assignee)
	}
	refs.Name = shownName
	s.Recorder = refs
	// And the same syncer supplies what the board can see without having a
	// file for it, so list, next and show are never half a board.
	s.Source = refs
	openedStore = s
}

// fireHook calls the user's script for a move or a claim, for delivery that
// does not wait for the other side to fetch. It is best effort by design: see
// core/hook.
func fireHook(name string, s *ticket.Store, t *ticket.Ticket) {
	script := settings.Load().Hook
	if script == "" || t == nil {
		return
	}
	hook.Run(script, hook.Event{
		Name: name, ID: t.ID, Title: t.Title, Status: t.Status,
		Assignee: t.Assignee, Actor: s.Actor, Root: s.Root,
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
// A ticket that could not be sent keeps its file. It is then correct here,
// carries the 'unsent' marker, and goes out with the next command — losing the
// file for a write that never left the machine would lose the ticket.
//
// The second return value is why the file stayed, and it is the whole point of
// the signature: a bare false is what let 'jaira create' choose the file mode in
// silence, so that seventeen tickets were written to disk and no command said
// so. The caller prints this.
func fileOnRefOnly(t *ticket.Ticket) (onRefOnly bool, why error) {
	if t == nil {
		return false, nil
	}
	if err := refs.Usable(); err != nil {
		return false, err
	}
	reports, err := refs.Flush()
	if err != nil {
		return false, err
	}
	for _, r := range reports {
		if r.ID != t.ID {
			continue
		}
		if r.Outcome != outbox.Sent {
			if r.Err != nil {
				return false, fmt.Errorf("the write is %s: %w", r.Outcome, r.Err)
			}
			return false, fmt.Errorf("the write is %s", r.Outcome)
		}
		if err := os.Remove(t.Path); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, errors.New("nothing was queued for this ticket")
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
	return fileOnRefOnly(t)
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
// actually wrote something, and the other two only decide — a file read — and
// leave the work to a detached child. That is what lets a read command stay
// instant while somebody who only ever reads still learns that a ticket was
// assigned to them.
func afterCommand() {
	tellLostRaces()
	flushRefs()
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
	refs.SpawnFetch(dir, s.Root, settings.Load().FetchInterval())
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
	reports, err := refs.FlushAll()
	printReports(reports)
	if err != nil {
		warnRef(map[string]any{"error": err.Error()},
			"jaira: warning: the ticket could not be sent to the remote: %v\n  it stays queued; %s", err, whenSent)
	}
}

// whenSent is the promise every line about an unsent write ends in.
const whenSent = "it goes out with the next jaira command, from any worktree of this repository"

// printReports says what a send did not deliver, on stderr. The error is that of
// the writing, for a caller that has to know the lines arrived.
func printReports(reports []refsync.Report) error {
	var errs []error
	warn := func(payload map[string]any, format string, args ...any) {
		errs = append(errs, warnRef(payload, format, args...))
	}
	var unsent []string
	why := ""
	for _, r := range reports {
		key, name := refSubject(r.Kind, r.ID, r.File)
		switch r.Outcome {
		case outbox.Sent:
			// The normal case says nothing. A line on every write would be
			// noise on the one path every command takes.
		case outbox.Rejected:
			if r.Merged {
				warn(map[string]any{key: r.ID, "outcome": "merged", "conflicts": r.Conflicts},
					"jaira: %s: someone else wrote it first; your edit was merged into their version and goes out with the next send%s",
					name, mergedClashes(r.Conflicts))
				continue
			}
			line := "someone else wrote it first"
			if r.Winner != nil {
				line = r.Winner.Describe()
			} else if r.Kind == outbox.KindTicket {
				line = "somebody else took the ticket off its ref"
			}
			payload := map[string]any{key: r.ID, "outcome": "rejected", "winner": r.Winner}
			if r.Root != "" {
				payload["root"] = r.Root
			}
			if r.Kept != "" {
				payload["kept"] = r.Kept
			}
			warn(payload, "jaira: %s was not sent: %s\n  %s", name, line, rejectedAdvice(r))
		case outbox.Unsent:
			// One line for all of them, after the loop: the network is a
			// property of the machine, not of the ticket.
			unsent = append(unsent, name)
			if errors.Is(r.Err, gitref.ErrOffline) {
				why = "the remote was not reached; "
			}
			if g.jsonOut {
				warn(map[string]any{key: r.ID, "outcome": "unsent"}, "")
			}
		case outbox.Failed:
			warn(map[string]any{key: r.ID, "outcome": "failed", "error": errText(r.Err)},
				"jaira: %s could not be sent: %v\n  it stays queued; %s", name, r.Err, whenSent)
		}
	}
	if len(unsent) > 0 && !g.jsonOut {
		warn(nil, "jaira: %swritten here and not sent yet: %s\n  %s",
			why, strings.Join(unsent, ", "), whenSent)
	}
	return errors.Join(errs...)
}

// lostRacesFile is where a background send leaves the conflicts it met. It has
// no terminal, and a conflict nobody is told about is a lost write.
func lostRacesFile() string { return filepath.Join(refs.RepoState(), "lost-races.json") }

// keepLostRaces files the refused writes of a background send for the next
// command to tell. What is merely waiting is told by nobody here: the command
// that wrote it has said so.
func keepLostRaces(s *ticket.Store, reports []refsync.Report) error {
	var lost []refsync.Report
	for _, r := range reports {
		if r.Outcome != outbox.Rejected {
			continue
		}
		if r.Root == "" {
			r.Root = s.Root
		}
		r.Err = nil // an error does not survive JSON, and Winner says it
		lost = append(lost, r)
	}
	if len(lost) == 0 {
		return nil
	}
	path := lostRacesFile()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	unlock, err := ticket.LockFile(path + ".lock")
	if err != nil {
		return err
	}
	defer unlock()
	var had []refsync.Report
	if b, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(b, &had)
	}
	b, err := json.Marshal(append(had, lost...))
	if err != nil {
		return err
	}
	return ticket.WriteAtomic(path, b)
}

// takeLostRaces hands the filed refusals that match to tell and then removes
// them from the file. In that order, and only when tell succeeded: a command can
// die on its output ('2>&1 | head -n 1'), and a line told twice is better than
// one nobody has seen.
func takeLostRaces(match func(refsync.Report) bool, tell func([]refsync.Report) error) {
	path := lostRacesFile()
	if _, err := os.Stat(path); err != nil {
		return
	}
	unlock, err := ticket.LockFile(path + ".lock")
	if err != nil {
		return // still on file for the next command
	}
	defer unlock()
	b, err := os.ReadFile(path)
	if err != nil {
		return // another command has just told it
	}
	var all, taken, left []refsync.Report
	_ = json.Unmarshal(b, &all) // an unreadable file goes: it can tell nobody
	for _, r := range all {
		if match(r) {
			taken = append(taken, r)
		} else {
			left = append(left, r)
		}
	}
	if tell(taken) != nil {
		return
	}
	if len(left) == 0 {
		_ = os.Remove(path)
	} else if b, err = json.Marshal(left); err == nil && len(taken) > 0 {
		_ = ticket.WriteAtomic(path, b)
	}
}

// forgetLostRace drops the filed refusals of a ticket's writes in this tree: a
// fetch or a pull has told how they ended, and the filed advice would have the
// write made twice. So it is called after that was printed. Nothing else removes a line untold; a refused delete
// stays too, for neither command says anything about it.
func forgetLostRace(root, id string) {
	takeLostRaces(func(r refsync.Report) bool {
		return r.Kind == outbox.KindTicket && r.Op == outbox.OpWrite && r.Root == root && r.ID == id
	}, func([]refsync.Report) error { return nil })
}

// refGoneLine is what a fetch and a pull say when they lift the refusal of a
// ticket somebody took off its ref.
func refGoneLine(id string) string {
	return ticket.Handle(id) + " was taken off its ref by somebody else; your file is unchanged, and the next write puts the ticket back"
}

// tellLostRaces prints what keepLostRaces filed, once.
func tellLostRaces() {
	// The background fetch itself has nobody to tell.
	// Nor has a --json command for certain: the cockpit runs one on every
	// refresh and reads nothing but its stdout.
	if openedStore == nil || refs.Usable() != nil || background || g.jsonOut {
		return
	}
	// A reader that has gone away is then an error of the write rather than the
	// end of the process, which would leave the file's lock behind.
	signal.Ignore(syscall.SIGPIPE)
	defer signal.Reset(syscall.SIGPIPE)
	takeLostRaces(func(refsync.Report) bool { return true }, printReports)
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
// A ticket's local file is left alone until 'jaira fetch' puts the version that
// won into it (refsync.TakeRefused), so the command repeated after that lands on
// top of it. The fetch has to run in the tree that holds the file, which root
// names when it is not this one. A milestone has no card and no
// lane: its refused write stays queued and refsync merges it into the version
// that won, which flushRefs reports as merged. This advice is for one that was
// not merged this time: it is merged at the next send, or nothing of it was
// left to send. Telling a milestone writer their file is unchanged would be
// describing a ticket to them.
//
// An epic is merged rather than lost (refsync.rebaseEpic), so it reaches this
// line only when the merge could not be sent either; the merge stays queued.
func rejectedAdvice(r refsync.Report) string {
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
	case outbox.KindEpic:
		return "your change is merged onto theirs and stays queued; it goes out with your next command"
	}
	where := ""
	if r.Root != "" && (openedStore == nil || r.Root != openedStore.Root) {
		where = " in " + r.Root
	}
	return "run 'jaira fetch'" + where + " to take their version into your file, then repeat your command" + kept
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
