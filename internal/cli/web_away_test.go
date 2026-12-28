package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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
	for _, bad := range []string{`{"all":true,"state":"asleep"}`, `{"state":"away"}`, `{"all":true,"key":"x","state":"away"}`, `{"key":"nobody-000000","state":"here"}`, `{"all":true,"state":"here","until":"2020-01-01T00:00:00Z"}`} {
		if w := ask("POST", "/api/away/set", bad); w.Code == 200 {
			t.Errorf("%s was taken", bad)
		}
	}
	if got := readAway(t, ada); got.State != away.Away {
		t.Errorf("a refused change changed it: %+v", got)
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
		SetAway: func(c web.AwayChange) error { return setAwayIn(roots, c) },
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
}
