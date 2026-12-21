package cli

import (
	"os"
	"path/filepath"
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
	key := web.RepoKey(project.Canonical(dir))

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
