package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/away"
	"github.com/BeMuCa/jaira/core/phone"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/web"
)

func awayStates(t *testing.T, w *httptest.ResponseRecorder) map[string]string {
	t.Helper()
	if w.Code != 200 {
		t.Fatalf("away: %d %s", w.Code, w.Body)
	}
	var got web.AwayProjects
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, p := range got.Projects {
		out[p.Name] = string(p.State)
	}
	return out
}

func TestThePageShowsAndSetsWhereThePersonIsForAllProjects(t *testing.T) {
	base := webHome(t)
	ada, bo := soloBoard(t, base, "ada"), soloBoard(t, base, "bo")
	// A connection of its own: the page asks who holds it.
	srv := httptest.NewServer(testWebHub(t, ada))
	defer srv.Close()
	ask := func(method, path, body string) *httptest.ResponseRecorder {
		t.Helper()
		r, err := http.NewRequest(method, srv.URL+pathOf(ada)+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		got, err := http.DefaultClient.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer got.Body.Close()
		w := httptest.NewRecorder()
		w.WriteHeader(got.StatusCode)
		_, _ = io.Copy(w, got.Body)
		return w
	}
	mustCLI(t, bo, "projects", "add", bo)

	// Nobody signed what this computer's own page sends: an agent may have sent it.
	key := web.ProjectKey(project.Canonical(ada))
	if w := ask("POST", "/api/away/set", `{"key":"`+key+`","mandate":true}`); w.Code == 200 || readAway(t, ada).Mandate {
		t.Errorf("an unsigned mandate was taken: %d %s", w.Code, w.Body)
	}
	if err := away.SetMandate(os.Getenv("JAIRA_HOME"), project.Board(ada), true); err != nil {
		t.Fatal(err)
	}
	if w := ask("POST", "/api/away/set", `{"key":"`+key+`","state":"away"}`); w.Code != 200 {
		t.Fatalf("away: %d %s", w.Code, w.Body)
	}
	if got := readAway(t, ada); !got.Mandate || got.IsActing() {
		t.Errorf("an unsigned away acts: %+v", got)
	}
	if w := ask("POST", "/api/away/set", `{"key":"`+key+`","mandate":false}`); w.Code != 200 || readAway(t, ada).Mandate {
		t.Errorf("turning it off: %d %s", w.Code, w.Body)
	}
	mustCLI(t, ada, "back")

	first := awayStates(t, ask("GET", "/api/away", ""))
	if first["ada"] != "here" {
		t.Fatalf("at first: %v", first)
	}
	if got := awayStates(t, ask("POST", "/api/away/set", `{"key":"`+web.ProjectKey(project.Canonical(ada))+`","state":"phone"}`)); got["ada"] != "phone" {
		t.Errorf("one project: %v", got)
	}
	if got := readAway(t, bo); got.State != away.Here {
		t.Errorf("the other one is %+v", got)
	}
	if got := awayStates(t, ask("POST", "/api/away/set", `{"all":true,"state":"away"}`)); got["ada"] != "away" {
		t.Errorf("all projects: %v", got)
	}
	if got := readAway(t, bo); got.State != away.Away || !got.IsAll {
		t.Errorf("the command does not see it: %+v", got)
	}
	if w := ask("POST", "/api/away/set", `{"back":false}`); w.Code == 200 || readAway(t, ada).IsKept {
		t.Errorf("an unsigned No was taken: %d %s", w.Code, w.Body)
	}
	for _, bad := range []string{`{"back":true,"all":true}`, `{"back":true,"state":"here"}`, `{"all":true,"state":"asleep"}`, `{"state":"away"}`, `{"all":true,"mandate":false}`, `{"key":"` + key + `","mandate":false,"state":"away"}`, `{"all":true,"key":"x","state":"away"}`, `{"key":"nobody-000000","state":"here"}`, `{"all":true,"state":"here","until":"2020-01-01T00:00:00Z"}`} {
		if w := ask("POST", "/api/away/set", bad); w.Code == 200 {
			t.Errorf("%s was taken", bad)
		}
	}
	if got := readAway(t, ada); got.State != away.Away {
		t.Errorf("a refused change changed it: %+v", got)
	}
	if got := awayStates(t, ask("POST", "/api/away/set", `{"back":true}`)); got["ada"] != "here" || got["bo"] != "here" {
		t.Errorf("back: %v", got)
	}
}

func TestThroughTheProxyOnlyAnUnlockedDeviceSeesAndSetsIt(t *testing.T) {
	b := newPhoneBoard(t)
	s, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	roots := []string{project.Board(b.dir)}
	b.page = (&web.Server{
		Source: newWebSource(s, refs), AllowHost: phoneHost, Phones: phonesOf(s),
		Away:    func() (web.AwayProjects, error) { return awayIn(roots) },
		SetAway: func(c web.AwayChange, isByPerson bool) error { return setAwayIn(roots, c, isByPerson) },
	}).Handler()

	r := httptest.NewRequest("GET", "/api/away", nil)
	r.Host = phoneHost
	w := httptest.NewRecorder()
	b.page.ServeHTTP(w, r)
	if got := strings.TrimSpace(w.Body.String()); w.Code != 200 || got != `{"read_only":true}` {
		t.Errorf("an unsigned look: %d %s", w.Code, got)
	}
	if w := b.post("/api/away/set", map[string]any{"all": true, "state": "away"}); w.Code != http.StatusForbidden {
		t.Errorf("an unsigned change: %d %s", w.Code, w.Body)
	}
	if got := readAway(t, b.dir); got.State != away.Here {
		t.Fatalf("it went through: %+v", got)
	}
	body, _ := json.Marshal(map[string]any{"all": true, "state": "away"})
	signed := b.device.Change(b.open, phone.Change{ID: strings.Repeat("a", 32), Kind: "away", Body: body, At: time.Now().Unix()})
	if w := b.post("/api/changes", signed); w.Code != 200 {
		t.Fatalf("a signed change: %d %s", w.Code, w.Body)
	}
	look := b.post("/api/away", b.device.Look(b.open, phone.Look{At: time.Now().Unix()}))
	for name, state := range awayStates(t, look) {
		if state != "away" {
			t.Errorf("%s is %s", name, state)
		}
	}
	body, _ = json.Marshal(map[string]any{"key": web.ProjectKey(roots[0]), "mandate": true})
	signed = b.device.Change(b.open, phone.Change{ID: strings.Repeat("b", 32), Kind: "away", Body: body, At: time.Now().Unix()})
	if w := b.post("/api/changes", signed); w.Code != 200 {
		t.Fatalf("a signed mandate: %d %s", w.Code, w.Body)
	}
	if got := readAway(t, b.dir); !got.IsActing() {
		t.Errorf("both signed, and it does not act: %+v", got)
	}
	signed = b.device.Change(b.open, phone.Change{ID: strings.Repeat("c", 32), Kind: "away", Body: []byte(`{"back":false}`), At: time.Now().Unix()})
	if w := b.post("/api/changes", signed); w.Code != 200 {
		t.Fatalf("a signed No: %d %s", w.Code, w.Body)
	}
	if got := readAway(t, b.dir); !got.IsKept || !got.IsActing() {
		t.Errorf("after No: %+v", got)
	}
}

// The folder jaira runs in may be spelled another way than on the project list: here
// through a link, on Windows with a short name.
func TestAProjectReachedThroughALinkIsOneProject(t *testing.T) {
	base := webHome(t)
	ada, link := soloBoard(t, base, "ada"), filepath.Join(base, "link")
	if err := os.Symlink(ada, link); err != nil {
		t.Skipf("no links here: %v", err)
	}
	mustCLI(t, ada, "projects", "add", ada)
	srv := httptest.NewServer(testWebHub(t, link))
	defer srv.Close()
	page := func() map[string]string {
		t.Helper()
		got, err := http.Get(srv.URL + pathOf(ada) + "/api/away")
		if err != nil {
			t.Fatal(err)
		}
		defer got.Body.Close()
		w := httptest.NewRecorder()
		w.WriteHeader(got.StatusCode)
		_, _ = io.Copy(w, got.Body)
		return awayStates(t, w)
	}

	mustCLI(t, link, "away")
	if got := page(); len(got) != 1 || got["ada"] != "away" {
		t.Errorf("away through the link: %v", got)
	}
	mustCLI(t, ada, "back")
	if got := readAway(t, link); got.State != away.Here {
		t.Errorf("back in the folder itself: %+v", got)
	}
}
