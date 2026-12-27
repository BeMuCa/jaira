package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// editTicketFile rewrites one open ticket's file by hand, the way a person
// editing it would: extra goes into the frontmatter, body is appended.
func editTicketFile(t *testing.T, src *webSource, id, status, extra, body string) {
	t.Helper()
	_, path, err := src.s.LoadAnywhere(id)
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	s := string(raw)
	if status != "" {
		i := strings.Index(s, "\nstatus: ") + 1
		j := i + strings.Index(s[i:], "\n")
		s = s[:i] + "status: " + status + s[j:]
	}
	// a key the file already has is replaced, never written twice
	for _, line := range strings.Split(extra, "\n") {
		if k, _, ok := strings.Cut(line, ":"); ok && !strings.HasPrefix(line, " ") {
			s = strings.Replace(s, "\n"+k+": []\n", "\n", 1)
		}
	}
	s = strings.Replace(s, "\n---\n", "\n"+extra+"---\n", 1)
	s += body
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The detail answers every key 'jaira show --json' has and one more, panel:
// what the terminal detail screen works out for itself - the notes, the body
// without its checklists, what is owed and by whom, the commits with their
// git stat (a foreign one named, a failing stat left empty) and the links,
// the logbook's and the archive's among them.
func TestWebDetailCarriesThePanel(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("JAIRA_USER", "Ada Lovelace")
	t.Setenv("JAIRA_HOME", filepath.Join(dir, "home"))
	gitRun(t, dir, "init", "-q")
	gitRun(t, dir, "config", "user.name", "t")
	gitRun(t, dir, "config", "user.email", "t@t")
	gitRun(t, dir, "commit", "-q", "--allow-empty", "-m", "base")
	if out, err := runCLI(t, dir, "init"); err != nil {
		t.Fatalf("init: %v\n%s", err, out)
	}
	logged := createTicket(t, dir, "Logged blocker")
	archived := createTicket(t, dir, "Archived blocker")
	id := createTicket(t, dir, "Panel subject")
	src := webSrc(t, dir)
	fileAway(t, src.s, logged, filepath.Join(ticket.LogbookSubdir, "al-20261001"), "")
	fileAway(t, src.s, archived, ticket.ArchiveSubdir, "rejected-kind: wontfix\nrejected-why: no\n")
	sha := strings.TrimSpace(gitOut(t, dir, "rev-parse", "HEAD"))
	editTicketFile(t, src, id, "review",
		"commits:\n  - "+sha+"\n  - other@"+sha+"\nblocked-by:\n  - "+logged+"\n  - "+archived+"\n",
		"\n- **2026-12-19 20:13 · Ada** — a note\n")
	hub := webHubFor(dir)
	t.Cleanup(hub.Close)
	hub.Reconcile()
	hh := hub.Handler()
	key := web.ProjectKey(project.Canonical(dir))

	var d map[string]any
	webGet(t, hh, "/api/repos/"+key+"/tickets/"+id, &d)
	for k := range jsonOf(t, dir, "show", id) {
		if _, ok := d[k]; !ok {
			t.Errorf("detail lacks %q that 'jaira show --json' has", k)
		}
	}
	p, ok := d["panel"].(map[string]any)
	if !ok {
		t.Fatalf("no panel in %v", d)
	}
	if n := p["notes"].([]any); len(n) != 1 || n[0].(map[string]any)["author"] != "Ada" {
		t.Errorf("notes = %v", p["notes"])
	}
	if rest := p["rest"].(string); !strings.Contains(rest, "## Options") || strings.Contains(rest, "Progress") || strings.Contains(rest, "Definition of Done") {
		t.Errorf("rest = %q", rest)
	}
	if owed := p["owed"].(map[string]any); owed["outcome-what"] == nil {
		t.Errorf("owed = %v; want outcome-what owed by a lane", owed)
	}
	if p["waiting"] != "" && p["waiting"] != "sign-off" && p["waiting"] != "answer" {
		t.Errorf("waiting = %v", p["waiting"])
	}
	c := p["commits"].(map[string]any)
	if stat := c["stat"].(string); !strings.Contains(stat, "base") || !strings.Contains(stat, "(in repository other)") {
		t.Errorf("stat = %q", stat)
	}
	if len(c["shas"].([]any)) != 2 || c["source"] == "" {
		t.Errorf("commits = %v", c)
	}
	links := p["links"].(map[string]any)
	got := map[string]string{}
	for _, es := range links {
		for _, e := range es.([]any) {
			m := e.(map[string]any)
			got[m["id"].(string)] = m["place"].(string)
		}
	}
	if got[logged] != "logbook" || got[archived] != "archive" {
		t.Errorf("links = %v; want the logbook and the archive ticket with their place", got)
	}
	if _, ok := p["lane_fields"].([]any); !ok {
		t.Errorf("lane_fields = %v; want a list", p["lane_fields"])
	}

	// a stat git cannot produce leaves it empty; the shas stay
	editTicketFile(t, src, id, "", "", "")
	_, path, _ := src.s.LoadAnywhere(id)
	raw, _ := os.ReadFile(path)
	bad := strings.ReplaceAll(string(raw), sha, strings.Repeat("0", 40))
	if err := os.WriteFile(path, []byte(bad), 0o644); err != nil {
		t.Fatal(err)
	}
	webGet(t, hh, "/api/repos/"+key+"/tickets/"+id, &d)
	c = d["panel"].(map[string]any)["commits"].(map[string]any)
	if c["stat"] != "" && !strings.Contains(c["stat"].(string), "(in repository other)") || len(c["shas"].([]any)) == 0 {
		t.Errorf("failing stat: commits = %v", c)
	}

	// a title-only ticket: every optional part is empty, none missing as a key
	bare := createTicket(t, dir, "Bare")
	webGet(t, hh, "/api/repos/"+key+"/tickets/"+bare, &d)
	p = d["panel"].(map[string]any)
	for _, k := range []string{"notes", "owed", "sources", "lane_fields", "missing", "commits", "links"} {
		if p[k] == nil {
			t.Errorf("panel.%s is null for a bare ticket; want an empty value", k)
		}
	}
}

// What the panel's actions need and the page cannot work out: where Accept
// goes (the terminal lane of the ticket's own board, only from a human-exit
// lane), what Raise follow-up starts with, and who holds the claim.
func TestWebPanelNamesAcceptFollowUpAndClaim(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Sign me off")
	panel := func() map[string]any {
		var d map[string]any
		webGet(t, b.h, b.base+"/"+id, &d)
		return d["panel"].(map[string]any)
	}
	p := panel()
	if p["accept_to"] != "" || p["follow_up"] != nil {
		t.Errorf("backlog: accept_to = %v, follow_up = %v; want neither", p["accept_to"], p["follow_up"])
	}
	if c := p["claim"].(map[string]any); c["by"] != "" || c["live"] != false || c["mine"] != false {
		t.Errorf("unclaimed = %v", c)
	}
	b.want(200, "POST", "/"+id+"/claim", ``)
	if c := panel()["claim"].(map[string]any); c["by"] != "web:ada" || c["live"] != true || c["mine"] != true {
		t.Errorf("claimed by the page = %v", c)
	}
	b.want(200, "POST", "/"+id+"/release", ``)
	if out, err := runCLI(t, b.dir, "claim", id, "--session", "other"); err != nil {
		t.Fatalf("claim: %v\n%s", err, out)
	}
	if c := panel()["claim"].(map[string]any); c["by"] != "other" || c["live"] != true || c["mine"] != false {
		t.Errorf("claimed by another session = %v", c)
	}

	editTicketFile(t, webSrc(t, b.dir), id, "elsewhere", "", "")
	if p = panel(); p["unknown_lane"] != true || p["terminal"] != false {
		t.Errorf("unknown lane: unknown_lane = %v, terminal = %v", p["unknown_lane"], p["terminal"])
	}
	editTicketFile(t, webSrc(t, b.dir), id, "done", "", "")
	if p = panel(); p["terminal"] != true || p["unknown_lane"] != false {
		t.Errorf("done: unknown_lane = %v, terminal = %v", p["unknown_lane"], p["terminal"])
	}

	editTicketFile(t, webSrc(t, b.dir), id, "signoff", "", "")
	p = panel()
	if p["terminal"] != false {
		t.Errorf("signoff is not the terminal lane: %v", p["terminal"])
	}
	if p["accept_to"] != "done" {
		t.Errorf("accept_to = %v; want done", p["accept_to"])
	}
	if p["accept_confirms"] != true {
		t.Errorf("accept_confirms = %v; want true", p["accept_confirms"])
	}
	f, _ := p["follow_up"].(map[string]any)
	if f["title"] != "Follow-up: Sign me off" || f["assignee"] != "ada" ||
		!strings.HasPrefix(fmt.Sprint(f["context"]), "Raised from the review of "+ticket.Handle(id)+".") {
		t.Errorf("follow_up = %v", f)
	}
}

// The panel's Body holds whatever a person typed: under Progress and between
// checklist items. Notes and items are shown by their own parts, once.
func TestWebPanelKeepsTypedProse(t *testing.T) {
	b := newWriteBoard(t)
	id := b.create("Prose everywhere")
	panel := func(id string) map[string]any {
		var d map[string]any
		webGet(t, b.h, b.base+"/"+id, &d)
		return d
	}
	if rest := panel(id)["panel"].(map[string]any)["rest"].(string); !strings.HasPrefix(rest, "## Options") || strings.Contains(rest, "## Plan") || strings.Contains(rest, "## Progress") || strings.Contains(rest, "<") {
		t.Errorf("fresh ticket: rest = %q; want Options only", rest)
	}

	editTicketFile(t, webSrc(t, b.dir), id, "", "", "progress prose\n\n- **2026-12-19 20:13 · Ada** — the note\n\n"+
		"## Plan\n\nplan prose\n- [ ] plan item\n\n## Definition of Done\n\n- [ ] dod item\n  dod prose\n\n## After done\n\n- [ ] after item\nafter prose\n")
	d := panel(id)
	p := d["panel"].(map[string]any)
	rest := p["rest"].(string)
	for _, w := range []string{"progress prose", "plan prose", "dod prose", "after prose"} {
		if strings.Count(rest, w) != 1 {
			t.Errorf("%q not once in rest = %q", w, rest)
		}
	}
	for _, g := range []string{"the note", "plan item", "dod item", "after item"} {
		if strings.Contains(rest, g) {
			t.Errorf("%q shown twice, in rest = %q", g, rest)
		}
		if n := strings.Count(fmt.Sprint(p["notes"], d["plan_items"], d["dod_items"], d["after_done_items"]), g); n == 0 {
			t.Errorf("%q missing from its own part: %v", g, d)
		}
	}

	// An emptied checklist section below Progress loses its heading; what
	// follows it must not then read as part of the last note.
	id = b.create("Prose after an emptied section")
	editTicketFile(t, webSrc(t, b.dir), id, "", "", "- **2026-12-19 20:13 · Ada** — the note\n\n## After done\n\n- [ ] after item\n\n### Details\n\ndetails prose\n")
	d = panel(id)
	p = d["panel"].(map[string]any)
	shown := p["rest"].(string) + fmt.Sprint(p["notes"], d["after_done_items"])
	for _, w := range []string{"### Details", "details prose", "the note", "after item"} {
		if n := strings.Count(shown, w); n != 1 {
			t.Errorf("%q shown %d times in %q", w, n, shown)
		}
	}
}

// Give back and Answer name a lane of the ticket's own board, which may not be
// the board on screen: the panel lists that board's lanes, in board order, and
// still answers for a ticket in a lane its board does not have.
func TestWebPanelListsTheLanesOfTheTicketsBoard(t *testing.T) {
	b := newWriteBoard(t)
	two := filepath.Join(b.dir, ".jaira", "boards", "two", "lanes")
	if err := os.CopyFS(two, os.DirFS(filepath.Join(b.dir, ".jaira", "lanes"))); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(two, "brainstorm.md")); err != nil {
		t.Fatal(err)
	}
	id := b.create("On the second board")
	ids := func() []string {
		var d struct {
			Panel struct {
				Lanes []web.Lane `json:"lanes"`
			} `json:"panel"`
		}
		webGet(t, b.h, b.base+"/"+id, &d)
		var out []string
		for _, l := range d.Panel.Lanes {
			out = append(out, l.ID)
		}
		return out
	}
	all := ids()
	if !slices.Contains(all, "brainstorm") || all[0] != "backlog" {
		t.Fatalf("today's board: lanes = %v", all)
	}
	editTicketFile(t, webSrc(t, b.dir), id, "todo", "board: two\n", "")
	want := slices.DeleteFunc(slices.Clone(all), func(l string) bool { return l == "brainstorm" })
	if got := ids(); !slices.Equal(got, want) {
		t.Errorf("board two: lanes = %v; want %v", got, want)
	}
	editTicketFile(t, webSrc(t, b.dir), id, "elsewhere", "", "")
	if got := ids(); !slices.Equal(got, want) {
		t.Errorf("unknown lane: lanes = %v; want %v", got, want)
	}
}
