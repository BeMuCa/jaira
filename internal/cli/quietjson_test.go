package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// A linked worktree is left as it is by the refresh after an upgrade; the same
// tree without that marker is refreshed.
func TestAutomaticRefreshWritesNothingInALinkedWorktree(t *testing.T) {
	st := newStaleSetup(t)
	st.upgrade(t)
	private := t.TempDir()
	mustWrite(t, filepath.Join(private, "commondir"), []byte(filepath.Join(t.TempDir(), ".git")+"\n"))
	mustWrite(t, filepath.Join(st.dir, ".git"), []byte("gitdir: "+private+"\n"))
	md := mustRead(t, st.claudeMD)
	captureStdio(t, func() { nudgeIfStale(openAt(t, st.dir), false) })
	if !bytes.Equal(mustRead(t, st.lan), st.laneOld) || !bytes.Equal(mustRead(t, st.claudeMD), md) {
		t.Fatal("the refresh wrote into a linked worktree")
	}
	if err := os.Remove(filepath.Join(st.dir, ".git")); err != nil {
		t.Fatal(err)
	}
	captureStdio(t, func() { nudgeIfStale(openAt(t, st.dir), false) })
	if bytes.Equal(mustRead(t, st.lan), st.laneOld) {
		t.Fatal("the main checkout was not refreshed")
	}
}

// runJSON runs one --json command as Execute does and returns what it put on
// stdout and on stderr, the error object included.
func runJSON(t *testing.T, dir string, args ...string) (stdout, stderr string) {
	t.Helper()
	root := newRoot("test")
	var out, errOut bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&errOut)
	root.SetArgs(append([]string{"-C", dir}, append(args, "--json")...))
	_, printed := captureStdio(t, func() {
		if err := root.Execute(); err != nil {
			report(err)
		}
	})
	return out.String(), errOut.String() + printed
}

func jsonObject(t *testing.T, text string) map[string]any {
	t.Helper()
	var v map[string]any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("not one JSON object: %v\n%s", err, text)
	}
	return v
}

// Under --json a warning is a field of the answer or of the error object, never
// a line of its own on stderr, and no address shows user name or query.
func TestMarketJSONKeepsStderrAndAddressesClean(t *testing.T) {
	lanesTestCatalogue(t)
	root := lanesTestProject(t)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/lanes":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{"name": "gizmo.md", "path": "lanes/gizmo.md", "type": "file", "download_url": srv.URL + "/gizmo?token=s3cr"},
				{"name": "broken.md", "path": "lanes/broken.md", "type": "file", "download_url": srv.URL + "/broken"},
			})
		case "/gizmo":
			_, _ = w.Write([]byte(marketGizmo))
		default:
			_, _ = w.Write([]byte("no lane"))
		}
	}))
	t.Cleanup(srv.Close)
	t.Setenv("JAIRA_MARKET_API", srv.URL+"/lanes")

	for _, args := range [][]string{{"lanes", "market"}, {"lanes", "market", "adopt", "gizmo"}} {
		out, errOut := runJSON(t, root, args...)
		if errOut != "" {
			t.Errorf("%v: stderr = %q", args, errOut)
		}
		if w, _ := jsonObject(t, out)["warnings"].([]any); len(w) != 1 {
			t.Errorf("%v: warnings = %v, want the broken lane", args, w)
		}
		if strings.Contains(out, "s3cr") {
			t.Errorf("%v shows the secret: %s", args, out)
		}
	}
	_, errOut := runJSON(t, root, "lanes", "market", "adopt", "nothing")
	e, _ := jsonObject(t, errOut)["error"].(map[string]any)
	if w, _ := e["warnings"].([]any); len(w) != 1 {
		t.Errorf("error object = %v, want the warning in it", e)
	}
}

func TestSelfUpgradeJSONNamesOverrideAndSkippedAddress(t *testing.T) {
	setCurrent(t, "1.0.0")
	selfTestRelease(t, "v1.3.0", "latest-bytes", "v1.1.0", "pin-bytes")
	selfUpgradeTarget(t)
	recordUpgraded(t, `{}`, 0, nil)
	// --version asks the download host only, so the refused API address costs
	// no request to GitHub.
	t.Setenv("JAIRA_RELEASE_API", "ftp://mirror.invalid")

	for _, args := range [][]string{
		{"self", "upgrade", "--version", "v1.3.0"},
		{"self", "upgrade", "--version", "v1.1.0"},
	} {
		out, errOut := runJSON(t, t.TempDir(), args...)
		if errOut != "" {
			t.Errorf("%v: stderr = %q", args, errOut)
			continue
		}
		p := jsonObject(t, out)
		if o, _ := p["override"].([]any); len(o) != 1 || !strings.HasPrefix(o[0].(string), "JAIRA_RELEASE_DOWNLOADS=") {
			t.Errorf("%v: override = %v", args, p["override"])
		}
		if w, _ := p["warnings"].([]any); len(w) != 1 {
			t.Errorf("%v: warnings = %v", args, p["warnings"])
		}
	}
	_, errOut := runJSON(t, t.TempDir(), "self", "upgrade", "--version", "v9.9.9")
	e, _ := jsonObject(t, errOut)["error"].(map[string]any)
	if w, _ := e["warnings"].([]any); len(w) != 1 {
		t.Errorf("error object = %v, want the warning in it", e)
	}
}

func TestLanesSaysWhichCatalogueCopyAddPassesOver(t *testing.T) {
	catalogue := lanesTestCatalogue(t)
	root := lanesTestProject(t)
	mine := strings.Replace(string(shippedLane(t, "critique")), "description:", "description: mine,", 1)
	file := filepath.Join(catalogue, "critique.md")
	mustWrite(t, file, []byte(mine))
	var out string
	var err error
	_, printed := captureStdio(t, func() { out, err = runLanes(t, root) })
	if err != nil || !strings.Contains(out+printed, file) {
		t.Errorf("lanes does not name %s: %v\n%s%s", file, err, out, printed)
	}
	out, err = runLanes(t, root, "add", "critique")
	if err != nil || !strings.Contains(out, file) {
		t.Errorf("lanes add does not name %s: %v\n%s", file, err, out)
	}
}

func openAt(t *testing.T, dir string) *ticket.Store {
	t.Helper()
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	return s
}
