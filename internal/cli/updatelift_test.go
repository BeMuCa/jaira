package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

// liftBoard is exportBoard with the ticket's file in the checkout and committed.
func liftBoard(t *testing.T) (clone, h, id, file string) {
	t.Helper()
	clone, h, id = exportBoard(t)
	mustCLI(t, clone, "dod", h, "--add", "first")
	mustCLI(t, clone, "dod", h, "--add", "second")
	mustCLI(t, clone, "export", h)
	gitRun(t, clone, "commit", "--quiet", "-m", "the ticket")
	return clone, h, id, ticketFiles(t, clone)[0]
}

func editFile(t *testing.T, file string, change func(string) string) {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	now := change(string(b))
	if now == string(b) {
		t.Fatal("the edit changed nothing")
	}
	if err := os.WriteFile(file, []byte(now), 0o644); err != nil {
		t.Fatal(err)
	}
}

func set(key, value string) func(string) string {
	line := regexp.MustCompile(`(?m)^` + key + `:.*\n`)
	return func(s string) string {
		s = line.ReplaceAllString(s, "")
		end := "\n---\n"
		if !strings.Contains(s, end) {
			end = "\n---\r\n" // git checked it out on Windows
		}
		return strings.Replace(s, end, "\n"+key+": "+value+end, 1)
	}
}

func refState(t *testing.T, clone, id string) string {
	t.Helper()
	b, _, err := (&gitref.Repo{Dir: clone}).ReadNewest(id)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func update(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := runUpdate(t, dir, args...)
	if err != nil {
		t.Fatalf("update %v: %v\n%s", args, err, out)
	}
	flushRefs() // what the program does after every command
	return out
}

func keptFiles(t *testing.T, clone, id string) []string {
	t.Helper()
	k, err := filepath.Glob(filepath.Join(stateDirOf(t, clone), "outbox", "refused", id+"-*.md"))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func wantAll(t *testing.T, what, text string, want ...string) {
	t.Helper()
	for _, w := range want {
		if !strings.Contains(text, w) {
			t.Errorf("%s lacks %q:\n%s", what, w, text)
		}
	}
}

const nextSecond = 1100 * time.Millisecond // the stamp has seconds

// structure is what jaira reads out of a ticket's text: its headings and items.
func structure(text string) []string {
	return regexp.MustCompile(`(?m)^(## .*|\s*[-*+] \[.\].*)$`).FindAllString(text, -1)
}

func unstamped(text string) string {
	return regexp.MustCompile(`(?m)^updated-(at|by):.*\n`).ReplaceAllString(strings.ReplaceAll(text, "\r", ""), "")
}

func TestUpdateLiftsWhatOnlyTheFileHolds(t *testing.T) {
	later := func(s string) string {
		return set("updated-at", time.Now().UTC().Add(time.Minute).Format(time.RFC3339))(s)
	}
	everything := func(s string) string {
		s = strings.Replace(s, "- [ ] first\n- [ ] second\n", "- [x] second\n  proof: file proof\n", 1)
		return set("goal", "file goal")(set("links", "[{url: a}] # why")(s)) + "typed line\n"
	}
	for _, tt := range []struct {
		name  string
		ref   [][]string // jaira commands that move the ref on, behind the file
		file  func(string) string
		taken bool
		want  []string // in the note
	}{
		{"typed into the state of the ref", nil, everything, true, nil},
		{"written by an older jaira on the state of the ref", nil,
			func(s string) string { return later(everything(s)) }, true, nil},
		{"typed into the state of the ref, which is not committed", [][]string{{"note", "", "on the ref"}, {"export", ""}}, everything, false,
			[]string{"  > +goal: file goal", "on the ref"}},
		{"with the line endings of Windows", nil,
			func(s string) string { return strings.ReplaceAll(everything(s), "\n", "\r\n") }, true, nil},
		{"typed into an old state", [][]string{{"note", "", "on the ref"}}, everything, false,
			[]string{"  > +goal: file goal", "  > +links: [{url: a}] # why", "  > -- [ ] first", "  > +- [x] second", "  > +  proof: file proof", "  > +typed line", "on the ref"}},
		{"both changed the same", [][]string{{"set", "", "goal=ref goal"}, {"dod", "", "2", "--done", "--proof", "ref proof"}},
			func(s string) string { return later(everything(s)) }, false,
			[]string{"  > -goal: ref goal", "  > +goal: file goal", "  > -  proof: ref proof", "  > +typed line"}},
		{"with text that looks like parts of a ticket", [][]string{{"note", "", "on the ref"}},
			func(s string) string {
				return s + "\n## Progress\n\n- [ ] an item\n- **2026-01-01 10:00 · eve** — a note\n---\n## Definition of Done\n- [x] done\n"
			}, false,
			[]string{"  > +## Progress", "  > +- [ ] an item", "  > +- **2026-01-01 10:00 · eve**", "  > +---"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clone, h, id, file := liftBoard(t)
			time.Sleep(nextSecond)
			for _, c := range tt.ref {
				c[1] = h
				mustCLI(t, clone, c...)
			}
			flushRefs()
			editFile(t, file, tt.file)
			had, _ := os.ReadFile(file)
			was := refState(t, clone, id)

			before := gitOut(t, clone, "for-each-ref")
			out := update(t, clone, "--dry-run")
			would, did := "Would leave "+h, "Left "+h+" as it is"
			if tt.taken {
				would, did = "Would take over the file of "+h, "Took over the file of "+h
			}
			wantAll(t, "the dry run", out, would)
			if now := gitOut(t, clone, "for-each-ref"); now != before || len(keptFiles(t, clone, id)) != 0 {
				t.Errorf("--dry-run wrote:\n%s", now)
			}

			out = update(t, clone)
			kept := keptFiles(t, clone, id)
			if len(kept) != 1 {
				t.Fatalf("kept: %v", kept)
			}
			if k, _ := os.ReadFile(kept[0]); string(k) != string(had) {
				t.Errorf("the copy is not the file:\n%s", k)
			}
			wantAll(t, "update", out, did, kept[0])
			ref := refState(t, clone, id)
			if tt.taken {
				if !strings.HasPrefix(unstamped(ref), unstamped(string(had))) || !slices.Equal(structure(ref), structure(unstamped(string(had)))) {
					t.Errorf("the ref is not the file:\n%s", ref)
				}
				wantAll(t, "the note", ref, "and took it over", ticket.HideHomeIn(kept[0]), "  > +goal: file goal", "  > -- [ ] first", "  > +typed line")
			} else {
				wantAll(t, "the ref", ref, append(tt.want, ticket.HideHomeIn(kept[0]))...)
				if !strings.HasPrefix(unstamped(ref), strings.TrimRight(unstamped(was), "\n")) {
					t.Errorf("the ref did not stand:\n%s", ref)
				}
				if a, b := structure(was), structure(ref); !slices.Equal(a, b) {
					t.Errorf("the note is read as a part of the ticket: %q, was %q", b, a)
				}
			}
			if r := gitOut(t, clone, "ls-remote", "origin", "refs/jaira/tickets/"+id); !strings.HasPrefix(r, strings.TrimSpace(gitOut(t, clone, "rev-parse", "refs/jaira/tickets/"+id))) ||
				!strings.Contains(gitOut(t, clone, "show", "refs/jaira/tickets/"+id+":"+id+".md"), strings.TrimSpace(ref)) {
				t.Errorf("the remote lacks it: %s", r)
			}
			if now, _ := os.ReadFile(file); string(now) != string(had) {
				t.Errorf("update changed the file:\n%s", now)
			}

			before = gitOut(t, clone, "for-each-ref")
			out = update(t, clone)
			if now := gitOut(t, clone, "for-each-ref"); now != before || strings.Contains(out, h) || len(keptFiles(t, clone, id)) != 1 {
				t.Errorf("the second update did something:\n%s", out)
			}
			// Whoever writes next writes on the ref, and the file is a mere copy.
			mustCLI(t, clone, "note", h, "after it")
			wantAll(t, "the ref", refState(t, clone, id), append(tt.want, "after it")...)
			if len(keptFiles(t, clone, id)) != 1 {
				t.Error("the lifted file was kept once more")
			}
		})
	}
}

// Two states written in one second have one stamp: it does not say which of them a
// file was made from.
func TestUpdateTakesNoFileWhoseStampTwoStatesHave(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	update(t, clone) // sends what waits
	bare := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
	one := set("updated-at", time.Now().UTC().Add(time.Minute).Format(time.RFC3339))(remoteTicketFile(t, bare, id))
	secondWriter(t, bare, t.TempDir(), id, one)
	secondWriter(t, bare, t.TempDir(), id, one+"a line of hers\n")
	if err := os.WriteFile(file, []byte(one+"typed line\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Not the state committed here, or git would settle it.
	wantAll(t, "update", update(t, clone), "Left "+h+" as it is")
	wantAll(t, "the ref", refState(t, clone, id), "\na line of hers", "  > -a line of hers", "  > +typed line")
}

// A state jaira made of a teammate's and the one here has the stamp of the one here, and
// a file from before does not know the teammate's.
func TestUpdateTakesNoFileFromBeforeAMerge(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	update(t, clone) // sends what waits
	bare := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
	hers := set("updated-at", time.Now().UTC().Format(time.RFC3339))(set("goal", "her goal")(remoteTicketFile(t, bare, id)))
	time.Sleep(nextSecond)
	url := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
	gitRun(t, clone, "remote", "set-url", "origin", "http://127.0.0.1:1/board.git")
	mustCLI(t, clone, "note", h, "written here")
	flushRefs()
	mustCLI(t, clone, "export", h)
	gitRun(t, clone, "remote", "set-url", "origin", url)
	secondWriter(t, bare, t.TempDir(), id, hers)
	editFile(t, file, func(s string) string { return s + "typed line\n" })
	wantAll(t, "update", update(t, clone), "Left "+h+" as it is")
	wantAll(t, "the ref", refState(t, clone, id), "\ngoal: her goal", "written here", "  > +typed line")
}

// A change by hand leaves the stamp: two files with one stamp say nothing of each other.
func TestUpdateKeepsWhatWasTypedIntoOneOfTwoFiles(t *testing.T) {
	for _, typed := range [][]string{{"main"}, {"tree"}, {"main", "tree"}} {
		t.Run(strings.Join(typed, "+"), func(t *testing.T) {
			clone, _, _, file := liftBoard(t)
			path, id := strange(t, clone, file)
			gitRun(t, clone, "add", ".jaira/tickets")
			gitRun(t, clone, "commit", "--quiet", "-m", "the file")
			tree := filepath.Join(t.TempDir(), "tree")
			gitRun(t, clone, "worktree", "add", "--quiet", "-b", "tree", tree)
			files := map[string]string{"main": path, "tree": filepath.Join(tree, ".jaira", "tickets", filepath.Base(path))}
			var want []string
			for _, where := range typed {
				editFile(t, files[where], func(s string) string { return s + "typed in " + where + "\n" })
				want = append(want, "typed in "+where)
			}
			said := func(out string) (n [2]int) {
				for i, w := range [][]string{{"Would take over", "Took over"}, {"Would leave", " as it is, a note"}} {
					n[i] = strings.Count(out, w[0]) + strings.Count(out, w[1])
				}
				return n
			}
			dry := update(t, clone, "--dry-run")
			if out := update(t, clone); said(out) != said(dry) {
				t.Errorf("the dry run said:\n%s\nand it did:\n%s", dry, out)
			}
			wantAll(t, "the ref", refState(t, clone, id), want...)
			if !strings.Contains(refState(t, clone, id), "\ntyped in ") {
				t.Errorf("neither is in the ticket itself:\n%s", refState(t, clone, id))
			}
		})
	}
}

// HEAD can move without the file. What a file taken over by mistake replaces is in the
// note then, and the dry run foresees every file.
func TestUpdateReplacesNothingWithoutAWord(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	old, _ := os.ReadFile(file)
	time.Sleep(nextSecond)
	mustCLI(t, clone, "note", h, "gained since")
	mustCLI(t, clone, "export", h)
	gitRun(t, clone, "commit", "--quiet", "-m", "newer")
	tree := filepath.Join(t.TempDir(), "tree")
	gitRun(t, clone, "worktree", "add", "--quiet", "-b", "tree", tree)
	editFile(t, ticketFiles(t, tree)[0], func(s string) string { return s + "typed there\n" })
	stale := set("updated-at", time.Now().UTC().Add(time.Hour).Format(time.RFC3339))(string(old)) + "typed line\n"
	if err := os.WriteFile(file, []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}
	dry := update(t, clone, "--dry-run")
	wantAll(t, "the dry run", dry, "Would take over the file of "+h+": "+resolved(t, file), "Would leave "+h+" as it is and note on it how its file differs: "+resolved(t, tree))
	wantAll(t, "update", update(t, clone), "Took over the file of "+h, "Left "+h+" as it is")
	wantAll(t, "the ref", refState(t, clone, id), "\ntyped line", "gained since", "  > +typed there")
}

// Two files that say the same are one change, whenever each was written: the second
// gets no note, and the dry run does not name it either.
func TestUpdateNotesNoFileThatDiffersOnlyInItsStamp(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	if strings.Contains(refState(t, clone, id), "** — ") {
		t.Fatal("the ticket has a note, so nothing trims the blank line under Progress")
	}
	tree := filepath.Join(t.TempDir(), "tree")
	gitRun(t, clone, "worktree", "add", "--quiet", "-b", "tree", tree)
	for i, f := range []string{file, ticketFiles(t, tree)[0]} {
		editFile(t, f, func(s string) string {
			s = set("updated-at", time.Now().UTC().Add(time.Duration(i+1)*time.Hour).Format(time.RFC3339))(s)
			return set("goal", "typed in both")(s)
		})
	}
	for _, args := range [][]string{{"--dry-run"}, nil} {
		out := update(t, clone, args...)
		if strings.Count(out, "the file of "+h) != 1 || strings.Contains(out, h+" as it is") {
			t.Errorf("update %v does not name one file:\n%s", args, out)
		}
	}
	if n := strings.Count(refState(t, clone, id), "jaira update found a ticket file"); n != 1 {
		t.Errorf("%d notes, want 1:\n%s", n, refState(t, clone, id))
	}
}

// What somebody typed below a note of update is theirs, and the next note shows it. The
// note above it is on the ticket already, and is no line of the file alone.
func TestUpdateShowsWhatWasTypedBelowItsNote(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	editFile(t, file, set("goal", "first goal"))
	update(t, clone)
	mustCLI(t, clone, "export", h)
	noted, _ := os.ReadFile(file)
	gitRun(t, clone, "commit", "--quiet", "-am", "with the note")
	editFile(t, file, func(s string) string { return s + "HAND TEXT\n" })
	wantAll(t, "update", update(t, clone), "Took over the file of "+h)
	mustCLI(t, clone, "note", h, "moved on")
	if err := os.WriteFile(file, []byte(set("goal", "second goal")(string(noted))), 0o644); err != nil {
		t.Fatal(err)
	}
	wantAll(t, "update", update(t, clone), "Left "+h+" as it is")
	ref := refState(t, clone, id)
	last := ref[strings.LastIndex(ref, "jaira update found a ticket file"):]
	wantAll(t, "the last note", last, "  > -HAND TEXT", "  > +goal: second goal")
	if strings.Contains(last, "  > +- **") {
		t.Errorf("it lists a note the ref has as only in the file:\n%s", last)
	}
}

// Text put inside a note of update makes the file another one, whatever it looks like.
func TestUpdateShowsWhatWasTypedIntoItsNote(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	editFile(t, file, set("goal", "first goal"))
	update(t, clone)
	mustCLI(t, clone, "export", h)
	noted, _ := os.ReadFile(file)
	if err := os.WriteFile(file, []byte(strings.TrimRight(string(noted), "\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	if out := update(t, clone); strings.Contains(out, h) {
		t.Errorf("a last newline is no difference:\n%s", out)
	}
	for i, change := range []func(string) string{
		func(s string) string { return s + "  > reply\n" },
		func(s string) string {
			return strings.Replace(s, "  > +goal: first goal", "  > +goal: first goal reply", 1)
		},
		func(s string) string { return s + "a\rreply\n" },
	} {
		mustCLI(t, clone, "note", h, fmt.Sprint("moved on ", i))
		now := change(string(noted))
		if now == string(noted) {
			t.Fatal("the edit changed nothing")
		}
		if err := os.WriteFile(file, []byte(now), 0o644); err != nil {
			t.Fatal(err)
		}
		wantAll(t, "update", update(t, clone), "Left "+h+" as it is")
		ref := refState(t, clone, id)
		last := ref[strings.LastIndex(ref, "\n- **"):]
		if !regexp.MustCompile(`(?m)^  > \+?.*reply$`).MatchString(last) || strings.Contains(last, "\nreply") {
			t.Errorf("%d: the last note does not show the reply:\n%s", i, last)
		}
	}
}

// A note of update deleted by hand from a file made from the ref's state goes from the
// ticket too, and the new note has it.
func TestUpdateTakesTheRemovalOfItsOwnNote(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	before, _ := os.ReadFile(file)
	// By somebody else, as update writes its own name: within one second the file without
	// the note is otherwise, byte for byte, the one taken here, and a known state is left alone.
	editFile(t, file, func(s string) string { return set("updated-by", "somebody")(set("goal", "first goal")(s)) })
	update(t, clone)
	mustCLI(t, clone, "export", h)
	gitRun(t, clone, "commit", "--quiet", "-am", "with the note")
	editFile(t, file, func(s string) string {
		at := strings.Index(s, "- **")
		if at < 0 || strings.Contains(string(before), "- **") {
			t.Fatalf("not one note:\n%s", s)
		}
		return s[:at]
	})
	wantAll(t, "update", update(t, clone), "Took over the file of "+h)
	wantAll(t, "the ref", refState(t, clone, id), "  > -- **", "  > -  A copy of the file: ")
}

// The newest file makes the ref, whichever checkout it lies in.
func TestUpdatePutsTheNewestFileOnTheRef(t *testing.T) {
	clone, _, _, file := liftBoard(t)
	path, id := strange(t, clone, file)
	gitRun(t, clone, "add", ".jaira/tickets")
	gitRun(t, clone, "commit", "--quiet", "-m", "the file")
	tree := filepath.Join(t.TempDir(), "newer")
	gitRun(t, clone, "worktree", "add", "--quiet", "-b", "newer", tree)
	editFile(t, filepath.Join(tree, ".jaira", "tickets", filepath.Base(path)), func(s string) string {
		return set("updated-at", time.Now().UTC().Add(time.Hour).Format(time.RFC3339))(set("goal", "newer goal")(s))
	})
	h := ticket.Handle(id)
	wantAll(t, "the dry run", update(t, clone, "--dry-run"), "Would put "+h+" on a ref, it has none: "+resolved(t, tree), "Would leave "+h)
	wantAll(t, "update", update(t, clone), "Put "+h+" on a ref, it had none: "+resolved(t, tree), "Left "+h+" as it is")
	wantAll(t, "the ref", refState(t, clone, id), "\ngoal: newer goal")
}

// A committed file from before the ticket had a ref may be an old state of the ticket or
// one of a branch of its own, and git cannot tell: 'jaira export' writes the ref into any
// commit. Neither is lost, and nothing taken out since comes back.
func TestUpdateNotesFilesFromBeforeTheRef(t *testing.T) {
	for _, mergedBefore := range []bool{false, true} {
		t.Run(fmt.Sprintf("merged %v", mergedBefore), func(t *testing.T) { oldAndOwn(t, mergedBefore) })
	}
}

func oldAndOwn(t *testing.T, mergedBefore bool) {
	clone, _, _, file := liftBoard(t)
	path, id := strange(t, clone, file)
	commit := func(dir string) {
		gitRun(t, dir, "add", ".jaira/tickets")
		gitRun(t, dir, "commit", "--quiet", "-m", "the file")
	}
	at := func(d time.Duration, line string) func(string) string {
		return func(s string) string {
			return set("updated-at", time.Now().UTC().Add(d).Format(time.RFC3339))(s) + line + "\n"
		}
	}
	editFile(t, path, at(-3*time.Hour, "taken out later"))
	commit(clone)
	trees := map[string]string{}
	for _, name := range []string{"old", "own"} {
		trees[name] = filepath.Join(t.TempDir(), name)
		gitRun(t, clone, "worktree", "add", "--quiet", "-b", name, trees[name])
	}
	editFile(t, filepath.Join(trees["own"], ".jaira", "tickets", filepath.Base(path)), at(-2*time.Hour, "written on the other branch"))
	commit(trees["own"])
	editFile(t, path, func(s string) string {
		return strings.Replace(at(-time.Hour, "written here")(s), "taken out later\n", "", 1)
	})
	commit(clone)
	if mergedBefore {
		mustCLI(t, clone, "note", id, "makes the ref")
		gitRun(t, clone, "merge", "--quiet", "--no-commit", "-s", "ours", "own")
		mustCLI(t, clone, "export", id)
		gitRun(t, clone, "commit", "--quiet", "-m", "merge own")
	}
	out := update(t, clone)
	if n := strings.Count(out, "Left "+ticket.Handle(id)+" as it is"); n != 2 {
		t.Errorf("%d files were noted:\n%s", n, out)
	}
	ref := refState(t, clone, id)
	wantAll(t, "the ref", ref, "\nwritten here", "  > +taken out later", "  > +written on the other branch")
	if n := strings.Count(ref, "jaira update found"); n != 2 {
		t.Errorf("a note quotes the one before it, %d times:\n%s", n, ref)
	}
	if strings.Contains(ref, "\ntaken out later") {
		t.Errorf("it came back:\n%s", ref)
	}
	if out := update(t, clone); strings.Contains(out, ticket.Handle(id)) {
		t.Errorf("the second update:\n%s", out)
	}
}

func TestUpdateLeavesACopyOfTheRefAlone(t *testing.T) {
	clone, h, id, _ := liftBoard(t)
	mustCLI(t, clone, "note", h, "on the ref")
	flushRefs()
	before := gitOut(t, clone, "for-each-ref")
	out := update(t, clone)
	if now := gitOut(t, clone, "for-each-ref"); now != before || strings.Contains(out, h) || len(keptFiles(t, clone, id)) != 0 {
		t.Errorf("update did something with an old copy:\n%s", out)
	}
}

// Newlines at the end of a file are no change: neither of the state its ref is in, nor
// of an earlier one.
func TestUpdateTakesNewlinesAtTheEndForNoChange(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	ends := []func(string) string{
		func(s string) string { return strings.TrimRight(s, "\n") },
		func(s string) string { return strings.TrimRight(s, "\n") + "\n" },
		func(s string) string { return s + "\n\n" },
		func(s string) string { return strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\r\n") },
	}
	for _, note := range []string{"", "first note", "second note"} {
		if note != "" {
			mustCLI(t, clone, "note", h, note) // the file is an earlier state now
		}
		if note == "second note" {
			mustCLI(t, clone, "export", h)
			mustCLI(t, clone, "note", h, "third note") // and here one with notes
		}
		update(t, clone) // sends what waits
		text, _ := os.ReadFile(file)
		before := gitOut(t, clone, "for-each-ref")
		for i, end := range ends {
			if err := os.WriteFile(file, []byte(end(string(text))), 0o644); err != nil {
				t.Fatal(err)
			}
			out := update(t, clone)
			if now := gitOut(t, clone, "for-each-ref"); now != before || strings.Contains(out, h) || len(keptFiles(t, clone, id)) != 0 {
				t.Errorf("ref ahead by %q, end %d: update did something:\n%s", note, i, out)
			}
		}
		if err := os.WriteFile(file, text, 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// strange is a ticket file no ref knows, as an older jaira or a hand left it.
func strange(t *testing.T, clone, file string) (path, id string) {
	t.Helper()
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	old := ticket.IDFromFilename(filepath.Base(file))
	id = ticket.NewID(time.Now())
	path = filepath.Join(clone, ".jaira", "tickets", id+"-strange.md")
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(b), old, id)), 0o644); err != nil {
		t.Fatal(err)
	}
	return path, id
}

func TestUpdateGivesATicketWithoutARefOne(t *testing.T) {
	clone, _, _, file := liftBoard(t)
	path, id := strange(t, clone, file)
	wantAll(t, "the dry run", update(t, clone, "--dry-run"), "Would put "+ticket.Handle(id)+" on a ref")
	if _, _, err := (&gitref.Repo{Dir: clone}).ReadNewest(id); err == nil {
		t.Fatal("--dry-run made the ref")
	}
	wantAll(t, "update", update(t, clone), "Put "+ticket.Handle(id)+" on a ref")
	b, _ := os.ReadFile(path)
	if got := refState(t, clone, id); got != string(b) {
		t.Errorf("the ref:\n%s", got)
	}
	remoteTicket(t, clone, id)
	if out := update(t, clone); strings.Contains(out, ticket.Handle(id)) {
		t.Errorf("the second update:\n%s", out)
	}
}

// Nothing brings a ticket back that has left the board, whichever way it left and
// however little this clone saw of it.
func TestUpdateBringsNoTicketBack(t *testing.T) {
	fresh := func(t *testing.T, clone string) string {
		dir := filepath.Join(t.TempDir(), "fresh")
		gitRun(t, clone, "clone", "--quiet", strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin")), dir)
		return dir
	}
	push := func(t *testing.T, clone string) {
		gitRun(t, clone, "push", "--quiet", "origin", "HEAD:refs/heads/main")
	}
	dropRef := func(t *testing.T, clone, id string) {
		flushRefs()
		gitRun(t, clone, "push", "--quiet", "origin", ":refs/jaira/tickets/"+id)
	}
	for _, tt := range []struct {
		name string
		off  func(t *testing.T, clone, h, id, file string) (dir string)
	}{
		{"filed away here", func(t *testing.T, clone, h, id, file string) string {
			b, _ := os.ReadFile(file)
			mustCLI(t, clone, "archive", h)
			dropRef(t, clone, id)
			if err := os.WriteFile(file, append(b, "typed\n"...), 0o644); err != nil {
				t.Fatal(err)
			}
			return clone
		}},
		{"deleted here", func(t *testing.T, clone, h, id, file string) string {
			b, _ := os.ReadFile(file)
			mustCLI(t, clone, "delete", h, "--force")
			flushRefs()
			if err := os.WriteFile(file, b, 0o644); err != nil {
				t.Fatal(err)
			}
			return clone
		}},
		{"taken off by somebody else", func(t *testing.T, clone, h, id, file string) string {
			mustCLI(t, clone, "fetch")
			dropRef(t, clone, id)
			return clone
		}},
		{"landed, and this clone never saw the ref", func(t *testing.T, clone, h, id, file string) string {
			push(t, clone)
			dir := fresh(t, clone)
			gitRun(t, dir, "checkout", "--quiet", "main")
			mustCLI(t, clone, "archive", h)
			gitRun(t, clone, "add", "-A")
			gitRun(t, clone, "commit", "--quiet", "-m", "filed")
			push(t, clone)
			dropRef(t, clone, id)
			return dir
		}},
		{"deleted by a commit, and this clone never saw the ref", func(t *testing.T, clone, h, id, file string) string {
			push(t, clone)
			dir := fresh(t, clone)
			gitRun(t, dir, "checkout", "--quiet", "main")
			gitRun(t, clone, "rm", "--quiet", "-f", file)
			gitRun(t, clone, "commit", "--quiet", "-m", "deleted")
			push(t, clone)
			dropRef(t, clone, id)
			return dir
		}},
		{"only a snapshot knows it", func(t *testing.T, clone, h, id, file string) string {
			push(t, clone)
			dir := fresh(t, clone)
			gitRun(t, dir, "checkout", "--quiet", "main")
			mustCLI(t, clone, "snapshot")
			dropRef(t, clone, id)
			return dir
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			clone, h, id, file := liftBoard(t)
			flushRefs()
			dir := tt.off(t, clone, h, id, file)
			if len(ticketFiles(t, dir)) != 1 {
				t.Fatal("no file left to test with")
			}
			for range 2 {
				wantAll(t, "update", update(t, dir), "Left alone, filed away or deleted although a file is still here: "+h+"\n")
			}
			if r := gitOut(t, dir, "ls-remote", "origin", "refs/jaira/tickets/*"); r != "" {
				t.Errorf("the ticket is back: %s", r)
			}
			if r := gitOut(t, dir, "for-each-ref", "refs/jaira/tickets", "refs/jaira-local/tickets"); r != "" {
				t.Errorf("the ticket is back here: %s", r)
			}
		})
	}
}

// Filed away with its ref still there: what the file has goes to the ref, and the
// ticket stays in the lane it was filed in.
func TestUpdateKeepsAFiledTicketInItsLane(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	b, _ := os.ReadFile(file)
	mustCLI(t, clone, "move", h, "--to", "done", "--force")
	mustCLI(t, clone, "logbook", h)
	flushRefs()
	time.Sleep(nextSecond)
	stamp := time.Now().UTC().Add(time.Minute).Format(time.RFC3339)
	if err := os.WriteFile(file, []byte(set("updated-at", stamp)(set("status", "todo")(string(b)+"typed line\n"))), 0o644); err != nil {
		t.Fatal(err)
	}
	update(t, clone)
	wantAll(t, "the ref", refState(t, clone, id), "status: done", "typed line")
}

// A write an older jaira queued, which put it on no local ref.
func TestUpdateSendsWhatWaitsFirst(t *testing.T) {
	for _, raced := range []string{"", "context", "body"} {
		clone, _, id, file := liftBoard(t)
		flushRefs()
		time.Sleep(nextSecond)
		editFile(t, file, func(s string) string {
			return set("updated-at", time.Now().UTC().Format(time.RFC3339))(set("goal", "queued goal")(s))
		})
		b, _ := os.ReadFile(file)
		repo := &gitref.Repo{Dir: clone}
		sha, err := repo.SHA(id)
		if err != nil {
			t.Fatal(err)
		}
		if raced != "" {
			theirs := set("context", "first on the ref")
			if raced == "body" { // which the queued file lacks a change of
				theirs = func(s string) string { return s + "first on the ref\n" }
			}
			bare := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
			secondWriter(t, bare, t.TempDir(), id, set("updated-by", "grace")(set("updated-at", time.Now().UTC().Format(time.RFC3339))(theirs(remoteTicketFile(t, bare, id)))))
		}
		if err := refs.Box.Queue(id, "write", b, sha, "ada"); err != nil {
			t.Fatal(err)
		}
		out := update(t, clone)
		e, waits := refs.Box.Pending(id)
		if raced == "body" {
			if len(e.Held()) == 0 || !strings.Contains(out, "jaira resolve "+ticket.Handle(id)) {
				t.Errorf("not held on the body, or not said:\n%s", out)
			}
			wantAll(t, "the held write", e.Content, "queued goal", "first on the ref")
			continue
		}
		if waits {
			t.Errorf("raced %q: it still waits:\n%s", raced, out)
		}
		want := []string{"queued goal"}
		if raced != "" {
			want = append(want, "first on the ref")
		}
		wantAll(t, "the ref", refState(t, clone, id), want...)
		remoteTicket(t, clone, id)
	}
}

func TestUpdateLiftsTheFilesOfEveryWorktree(t *testing.T) {
	for _, sub := range []string{"", "sub"} {
		t.Run("board in "+sub, func(t *testing.T) {
			clone, _, id, file := liftBoard(t)
			if sub != "" {
				t.Setenv("JAIRA_NO_FETCH", "1")
				clone = subfolderBoard(t)
				mustCLI(t, clone, "create", "in a subfolder")
				flushRefs()
				id = onlyRefID(t, clone)
				mustCLI(t, clone, "share")
				mustCLI(t, clone, "export", id)
				gitRun(t, clone, "add", "-A", ":/")
				gitRun(t, clone, "commit", "--quiet", "-m", "board")
				file = ticketFiles(t, clone)[0]
			}
			top := filepath.Join(t.TempDir(), "other")
			gitRun(t, clone, "worktree", "add", "--quiet", "-b", "other", top)
			tree := filepath.Join(top, sub)
			mustCLI(t, clone, "note", id, "on the ref")
			flushRefs()
			editFile(t, file, func(s string) string { return set("goal", "goal of the main checkout")(s) })
			editFile(t, ticketFiles(t, tree)[0], func(s string) string { return set("goal", "goal of the worktree")(s) + "typed there\n" })
			_, noRef := strange(t, tree, ticketFiles(t, tree)[0])
			update(t, clone)
			remoteTicket(t, clone, noRef)
			wantAll(t, "the ref", refState(t, clone, id), "goal of the main checkout", "goal of the worktree", "typed there", "on the ref")
			remoteTicket(t, clone, id)
			for _, dir := range []string{tree, clone} {
				if out := update(t, dir); strings.Contains(out, ticket.Handle(id)) || strings.Contains(out, ticket.Handle(noRef)) {
					t.Errorf("another update in %s:\n%s", dir, out)
				}
			}
			// Gone from its ref, with nothing but git to tell: the way through the
			// history has to start in the board's folder.
			gitRun(t, clone, "rm", "--quiet", "-f", file)
			gitRun(t, clone, "commit", "--quiet", "-m", "deleted")
			if why, err := (&gitref.Repo{Dir: clone}).TakenOff(id); err != nil || !strings.Contains(why, "removed in commit") {
				t.Errorf("taken off: %q (%v)", why, err)
			}
		})
	}
}

func TestUpdateWithoutANetworkLiftsNothing(t *testing.T) {
	clone, _, id, file := liftBoard(t)
	flushRefs()
	editFile(t, file, func(s string) string { return s + "typed line\n" })
	url := strings.TrimSpace(gitOut(t, clone, "remote", "get-url", "origin"))
	gitRun(t, clone, "remote", "set-url", "origin", "http://127.0.0.1:1/board.git")
	wantAll(t, "update", update(t, clone), "the remote was not reached")
	if strings.Contains(refState(t, clone, id), "typed line") {
		t.Error("it was lifted without asking the remote")
	}
	gitRun(t, clone, "remote", "set-url", "origin", url)
	update(t, clone)
	wantAll(t, "the ref", refState(t, clone, id), "typed line")
}

// One file that cannot be read does not keep the others from their refs.
func TestUpdateNamesAFileItCannotRead(t *testing.T) {
	clone, h, id, file := liftBoard(t)
	path, other := strange(t, clone, file)
	if err := os.WriteFile(path, []byte("<<<<<<< ours\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	editFile(t, file, func(s string) string { return s + "typed line\n" })
	wantAll(t, "update", update(t, clone), "Left "+ticket.Handle(other)+" alone", "Took over the file of "+h)
	wantAll(t, "the ref", refState(t, clone, id), "typed line")
}
