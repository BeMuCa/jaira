package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// logbook is the path of the logbook endpoints beside b.base.
func (b *writeBoard) logbook(code int, method, body string) map[string]any {
	b.t.Helper()
	all := b.base
	b.base = strings.TrimSuffix(all, "/tickets") + "/logbook"
	defer func() { b.base = all }()
	return b.want(code, method, "", body)
}

// listed is the logbook endpoint's tickets, "title place day by kind why".
func (b *writeBoard) listed() []string {
	b.t.Helper()
	got := []string{}
	for _, e := range b.logbook(200, "GET", "")["tickets"].([]any) {
		m := e.(map[string]any)
		got = append(got, fmt.Sprintf("%v|%v|%v|%v|%v|%v", m["title"], m["place"], m["day"], m["by"], m["kind"], m["why"]))
		if m["handle"] != ticket.Handle(m["id"].(string)) {
			b.t.Errorf("handle = %v of %v", m["handle"], m["id"])
		}
	}
	return got
}

func TestWebListsTheLogbook(t *testing.T) {
	b := newWriteBoard(t)
	if got := b.listed(); len(got) != 0 {
		t.Fatalf("empty logbook = %v", got)
	}
	s := webSrc(t, b.dir).s
	file := func(title, dir, extra string) string {
		id := b.create(title)
		fileAway(t, s, id, dir, extra)
		return id
	}
	rejected := func(kind, at string) string {
		return "rejected-kind: " + kind + "\nrejected-why: because " + kind + "\nrejected-by: grace\nrejected-at: " + at + "\n"
	}
	file("Old", filepath.Join(ticket.LogbookSubdir, "al-20261001"), "")
	file("Undated", filepath.Join(ticket.LogbookSubdir, "misc"), "")
	file("Dup", ticket.ArchiveSubdir, rejected("duplicate", "2026-10-02T12:00:00Z"))
	file("Obsolete", ticket.ArchiveSubdir, rejected("obsolete", "2026-10-03T12:00:00Z"))
	file("Wontfix", ticket.ArchiveSubdir, rejected("wontfix", "2026-10-04T12:00:00Z"))
	archived := b.create("Archived")
	b.want(200, "POST", "/"+archived+"/archive", `{}`)

	// On the board and filed at once, unchanged since: a copy left behind, so
	// the filed one is what there is.
	both := b.create("Both")
	copyFiled(t, s, both, filepath.Join(ticket.LogbookSubdir, "al-20261001"))

	// A milestone file and a file that does not parse are not tickets.
	for _, p := range []string{
		filepath.Join(s.LogbookDir(), "al-20261001", ticket.MilestonesSubdir, "round-01ARZ3NDEKTSV4RRFFQ69G5FAV.md"),
		filepath.Join(s.LogbookDir(), "al-20261001", "01ARZ3NDEKTSV4RRFFQ69G5FAV-broken.md"),
	} {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("not frontmatter at all"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	today := time.Now().Format("2006-01-02")
	want := []string{
		"Archived|archive|" + today + "|ada||",
		"Wontfix|archive|2026-10-04|grace|wontfix|because wontfix",
		"Obsolete|archive|2026-10-03|grace|obsolete|because obsolete",
		"Dup|archive|2026-10-02|grace|duplicate|because duplicate",
		"Both|logbook|2026-10-01|ada||",
		"Old|logbook|2026-10-01|ada||",
		"Undated|logbook||ada||",
	}
	got := b.listed()
	if !slices.Equal(got, want) {
		t.Errorf("list =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// copyFiled puts a copy of a board ticket's file into dir under .jaira.
func copyFiled(t *testing.T, s *ticket.Store, id, dir string) {
	t.Helper()
	tk, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(tk.Path)
	if err != nil {
		t.Fatal(err)
	}
	to := filepath.Join(s.Root, ticket.DirName, dir, filepath.Base(tk.Path))
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(to, raw, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWebListsATicketRejectedOnItsRef(t *testing.T) {
	ada, _ := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	id := createTicket(t, ada, "On the ref")
	if out, err := runAndSend(t, ada, "reject", id, "--why", "never", "--force"); err != nil {
		t.Fatalf("reject: %v\n%s", err, out)
	}
	b := hubOver(t, ada)
	want := []string{"On the ref|ref|" + time.Now().Format("2006-01-02") + "|ada|wontfix|never"}
	if got := b.listed(); !slices.Equal(got, want) {
		t.Errorf("list = %v; want %v", got, want)
	}
	b.want(404, "POST", "/"+id+"/restore", `{}`)
}

func idList(ids ...string) string { return quote2(ids) }

// titles is the answer's filed tickets by title.
func titles(ans map[string]any) []string {
	out := []string{}
	for _, f := range ans["filed"].([]any) {
		out = append(out, f.(map[string]any)["title"].(string))
	}
	slices.Sort(out)
	return out
}

func keptText(ans map[string]any) string {
	var out []string
	for _, k := range ans["kept"].([]any) {
		out = append(out, k.(string))
	}
	return strings.Join(out, "\n")
}

// File away files what its question counted and nothing else.
func TestWebFilesTheCountedTicketsOfTheLastLane(t *testing.T) {
	b := newWriteBoard(t)
	src := webSrc(t, b.dir)
	lanes := filepath.Join(b.dir, ticket.DirName, "lanes")
	two := filepath.Join(b.dir, ticket.DirName, "boards", "two", "lanes")
	if err := os.CopyFS(two, os.DirFS(lanes)); err != nil {
		t.Fatal(err)
	}
	done := func(title string) string {
		id := b.create(title)
		editTicketFile(t, src, id, "done", "", "")
		return id
	}
	one, holds, left, arrived, clash := done("One"), done("Holds"), done("Left"), done("Arrived"), done("Clash")
	other := done("Other board")
	if out, err := runCLI(t, b.dir, "set", other, "board=two"); err != nil {
		t.Fatalf("set board: %v\n%s", err, out)
	}
	b.want(200, "POST", "/"+holds+"/dod", `{"section":"after-done","items":["close `+ticket.Handle(left)+` and `+ticket.Handle(other)+`"]}`)
	// Left the lane between the question and the answer.
	editTicketFile(t, src, left, "todo", "", "")
	// The folder holds the name already, so this one cannot be filed.
	folder := filepath.Join(ticket.LogbookSubdir, coreidentity.LogbookFolder("ada", time.Now()))
	copyFiled(t, src.s, clash, folder)
	// Older than the board's file: an unchanged copy would instead mark the
	// board's file as left behind and take it off the board.
	olderCopy, err := filepath.Glob(filepath.Join(b.dir, ticket.DirName, folder, clash+"*"))
	if err != nil || len(olderCopy) != 1 {
		t.Fatalf("filed copy: %v %v", olderCopy, err)
	}
	raw, err := os.ReadFile(olderCopy[0])
	if err != nil {
		t.Fatal(err)
	}
	raw = regexp.MustCompile(`(?m)^updated-at: .*$`).ReplaceAll(raw, []byte("updated-at: 2000-01-01T00:00:00Z"))
	if err := os.WriteFile(olderCopy[0], raw, 0o644); err != nil {
		t.Fatal(err)
	}

	b.logbook(400, "POST", `{"board":"","ids":[]}`)
	b.logbook(400, "POST", ``)
	b.logbook(400, "POST", `{"ids":["x"],"nope":1}`)
	b.logbook(404, "POST", `{"board":"nine","ids":["x"]}`)

	body := `{"board":"default","ids":` + idList(one, holds, left, clash, other, one) + `}`
	ans := b.logbook(200, "POST", body)
	if ans["lane"] != "done" || !slices.Equal(titles(ans), []string{"One"}) {
		t.Errorf("answer = %v", ans)
	}
	kept := keptText(ans)
	if strings.Contains(kept, ticket.Handle(arrived)) || strings.Contains(kept, ticket.Handle(one)) {
		t.Errorf("kept names a ticket not asked for, or a filed one:\n%s", kept)
	}
	for id, want := range map[string]string{holds: "after-done", left: "no longer in done", clash: "exists", other: "no longer in done"} {
		named := func(line string) bool {
			return strings.Contains(line, ticket.Handle(id)) && strings.Contains(line, want)
		}
		if !slices.ContainsFunc(strings.Split(kept, "\n"), named) {
			t.Errorf("kept does not say %q of %s:\n%s", want, ticket.Handle(id), kept)
		}
	}
	for id, status := range map[string]string{holds: "done", left: "todo", arrived: "done", clash: "done", other: "done"} {
		if got := b.load(id).Status; got != status {
			t.Errorf("%s = %q, want %q", id, got, status)
		}
	}

	again := b.logbook(200, "POST", body)
	if len(titles(again)) != 0 {
		t.Errorf("a second identical request filed %v", titles(again))
	}
	if !strings.Contains(keptText(again), ticket.Handle(one)+" is no longer in done") {
		t.Errorf("kept = %s", keptText(again))
	}

	// The other board's last lane is its own.
	ans = b.logbook(200, "POST", `{"board":"two","ids":`+idList(other, arrived)+`}`)
	if !slices.Equal(titles(ans), []string{"Other board"}) || b.load(arrived).Status != "done" {
		t.Errorf("board two = %v", ans)
	}
}

// On a board with a remote: a ticket on its ref is not filed, filing is queued
// and pushed, and Restore brings a filed one back.
func TestWebFilesAndRestoresOnASharedBoard(t *testing.T) {
	ada, _ := twoBoards(t)
	t.Setenv("JAIRA_USER", "ada")
	id, ref := createTicket(t, ada, "Here"), createTicket(t, ada, "On the ref")
	if out, err := runCLI(t, ada, "pull", id); err != nil {
		t.Fatalf("pull: %v\n%s", err, out)
	}
	editTicketFile(t, webSrc(t, ada), id, "done", "", "")
	b := hubOver(t, ada)
	ans := b.logbook(200, "POST", `{"board":"","ids":`+idList(id, ref)+`}`)
	if !slices.Equal(titles(ans), []string{"Here"}) || ans["push_error"] != nil {
		t.Fatalf("answer = %v", ans)
	}
	if !strings.Contains(fmt.Sprint(ans["queued"]), id) {
		t.Errorf("queued = %v", ans["queued"])
	}
	if got := b.listed(); len(got) != 1 || !strings.HasPrefix(got[0], "Here|logbook|") {
		t.Errorf("list = %v", got)
	}
	b.want(200, "POST", "/"+id+"/restore", `{}`)
	if got := b.load(id).Status; got != "done" {
		t.Errorf("restored into %q", got)
	}
}

// The place of a filed ticket is read from the folder that holds it, never from
// the folders the repository itself lies under.
func TestWebPlacesDoNotDependOnWhereTheRepositoryLies(t *testing.T) {
	for _, under := range []string{"archive", "logbook", filepath.Join(ticket.DirName, "archive", "x")} {
		t.Run(under, func(t *testing.T) {
			b := newWriteBoardIn(t, filepath.Join(t.TempDir(), under))
			s := webSrc(t, b.dir).s
			fileAway(t, s, b.create("Old"), filepath.Join(ticket.LogbookSubdir, "al-20261001"), "")
			if got, want := b.listed(), []string{"Old|logbook|2026-10-01|ada||"}; !slices.Equal(got, want) {
				t.Errorf("list = %v; want %v", got, want)
			}
			open := b.create("Open")
			tk, err := s.Load(open)
			if err != nil {
				t.Fatal(err)
			}
			if got := filedAway(tk, tk.Path); got != "" {
				t.Errorf("filedAway of a ticket on the board = %q", got)
			}
		})
	}
}

// The answer names every asked ticket that did not move, judged by the view the
// sweep took: the ref, unless the file is newer. A handle means the same as the id.
func TestWebFileAwayNamesATicketWhoseFileAndRefDisagree(t *testing.T) {
	for _, c := range []struct{ name, ref, file string }{
		{"ref moved back", "todo", "done"},
		{"file moved back", "done", "todo"},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Setenv("JAIRA_USER", "ada")
			clone := cloneWithRemotes(t, "origin")
			h := ticketIn(t, clone, "stale")
			for _, args := range [][]string{{"pull", h}, {"move", h, "--to", c.ref, "--force"}} {
				if out, err := runCLI(t, clone, args...); err != nil {
					t.Fatalf("%v: %v\n%s", args, err, out)
				}
			}
			flushRefs()
			src := webSrc(t, clone)
			tk, err := src.s.Load(h)
			if err != nil {
				t.Fatal(err)
			}
			fileSays(t, tk.Path, c.file, "2026-09-10T08:00:00Z")
			ans, err := src.FileAway("", []string{tk.ID})
			if c.ref == "done" {
				// Filed as the ref has it; the older file is kept, and that is said.
				var said *web.RecordedError
				if len(ans.Filed) != 1 || !errors.As(err, &said) || !strings.Contains(err.Error(), "a copy is in") {
					t.Errorf("filed %v kept %q, %v; want it filed and the file kept", ans.Filed, ans.Kept, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			// One line, and it names the ticket: the sweep's own reason where it
			// has one.
			if len(ans.Filed) != 0 || len(ans.Kept) != 1 || !strings.HasPrefix(ans.Kept[0], ticket.Handle(tk.ID)) {
				t.Errorf("filed %v kept %q; want none filed and one line for %s", ans.Filed, ans.Kept, ticket.Handle(tk.ID))
			}
		})
	}
}

// Only the asked tickets are spoken of: a broken file and a duplicate elsewhere
// on the board are not this answer's business. An asked one that does not parse
// is named with the reason, and a handle files what the id does.
func TestWebFileAwaySpeaksOfTheAskedTicketsOnly(t *testing.T) {
	b := newWriteBoard(t)
	src := webSrc(t, b.dir)
	done := func(title string) string {
		id := b.create(title)
		editTicketFile(t, src, id, "done", "", "")
		return id
	}
	one, bystander, broken := done("One"), done("Bystander"), done("Broken")
	copyFiled(t, src.s, bystander, filepath.Join(ticket.LogbookSubdir, "al-20261001"))
	if err := os.WriteFile(filepath.Join(src.s.TicketsDir(), "01ARZ3NDEKTSV4RRFFQ69G5FAV-junk.md"), []byte("junk"), 0o644); err != nil {
		t.Fatal(err)
	}
	ans := b.logbook(200, "POST", `{"board":"","ids":`+idList(ticket.Handle(one))+`}`)
	if !slices.Equal(titles(ans), []string{"One"}) || keptText(ans) != "" {
		t.Errorf("filed %v kept %q", titles(ans), keptText(ans))
	}
	tk, err := src.s.Load(broken)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tk.Path, []byte("junk"), 0o644); err != nil {
		t.Fatal(err)
	}
	ans = b.logbook(200, "POST", `{"board":"","ids":`+idList(broken)+`}`)
	if kept := keptText(ans); len(titles(ans)) != 0 || !strings.Contains(kept, ticket.Handle(broken)) || strings.Contains(kept, "01ARZ3") || strings.Contains(kept, ticket.Handle(bystander)) {
		t.Errorf("filed %v kept %q", titles(ans), kept)
	}
}

// A rejected ticket whose file is still among the tickets is not "on its ref".
func TestWebListsARejectedLeftoverAsOnTheBoard(t *testing.T) {
	b := newWriteBoard(t)
	src := webSrc(t, b.dir)
	id := b.create("Leftover")
	editTicketFile(t, src, id, "", "rejected-kind: wontfix\nrejected-why: never\nrejected-by: grace\nrejected-at: 2026-10-04T12:00:00Z\n", "")
	if got, want := b.listed(), []string{"Leftover|board|2026-10-04|grace|wontfix|never"}; !slices.Equal(got, want) {
		t.Errorf("list = %v; want %v", got, want)
	}
}

// The Logbook page reads again on a change, so a file arriving in the archive
// must be one.
func TestWebSeesTheArchiveChange(t *testing.T) {
	b := newWriteBoard(t)
	src := webSrc(t, b.dir)
	if !slices.Contains(src.WatchDirs(), src.s.ArchiveDir()) {
		t.Errorf("the archive is not watched: %v", src.WatchDirs())
	}
	id := b.create("Away")
	b.want(200, "POST", "/"+id+"/archive", `{}`)
	scan := func() string {
		got, err := src.Scan()
		if err != nil {
			t.Fatal(err)
		}
		return got.Fingerprint
	}
	before := scan()
	if err := os.WriteFile(filepath.Join(src.s.ArchiveDir(), "01ARZ3NDEKTSV4RRFFQ69G5FAV-pulled.md"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if scan() == before {
		t.Error("the fingerprint did not move")
	}
}

// A hand copy carries the ticket's id in a file of another name. The page keys
// its rows by id, so two rows of one id blank it.
func TestWebListsEachTicketOnceWhateverItsFilesAreNamed(t *testing.T) {
	b := newWriteBoard(t)
	s := webSrc(t, b.dir).s
	dir := filepath.Join(ticket.LogbookSubdir, "al-20261001")
	renameAsCopy := func(id, dir string) {
		t.Helper()
		m, err := filepath.Glob(filepath.Join(s.Root, ticket.DirName, dir, id+"-*.md"))
		if err != nil || len(m) != 1 {
			t.Fatalf("files of %s: %v %v", id, m, err)
		}
		if err := os.Rename(m[0], filepath.Join(filepath.Dir(m[0]), "copy of "+filepath.Base(m[0]))); err != nil {
			t.Fatal(err)
		}
	}

	filed := b.create("Filed")
	copyFiled(t, s, filed, ticket.ArchiveSubdir)
	renameAsCopy(filed, ticket.ArchiveSubdir)
	fileAway(t, s, filed, dir, "")

	board := b.create("On the board")
	copyFiled(t, s, board, ticket.ArchiveSubdir)
	renameAsCopy(board, ticket.ArchiveSubdir)

	lone := b.create("Only a copy")
	fileAway(t, s, lone, dir, "")
	renameAsCopy(lone, dir)

	want := []string{"Only a copy|logbook|2026-10-01|ada||", "Filed|logbook|2026-10-01|ada||"}
	// The files are read in no fixed order.
	for range 20 {
		if got := b.listed(); !slices.Equal(got, want) {
			t.Fatalf("list =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
		}
	}
	b.want(200, "POST", "/"+filed+"/restore", `{}`)
	if _, err := s.Load(filed); err != nil {
		t.Errorf("restored ticket: %v", err)
	}
}
