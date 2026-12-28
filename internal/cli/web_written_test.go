package cli

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/edit"
	"github.com/BeMuCa/jaira/core/ticket"
)

// The push runs between a write and its answer and can take seconds. What
// another writer changes meanwhile is not this write's state: neither its
// version nor its fields may come back with it, or the next save from the page
// would overwrite that change without asking.
func TestWebAnswersWhatTheWriteLeftNotWhatCameAfter(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git is not on PATH")
	}
	t.Setenv("JAIRA_USER", "ada")
	base := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(base, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(base, "no-lanes"))
	b := hubOver(t, soloBoard(t, base, "ada"))
	id := b.create("Slow push")

	// The remote holds every push while hold exists, and says it was reached.
	hold, reached := filepath.Join(base, "hold"), filepath.Join(base, "reached")
	hook := "#!/bin/sh\nif [ -e '" + hold + "' ]; then touch '" + reached + "'; while [ -e '" + hold + "' ]; do sleep 0.05; done; fi\n"
	if err := os.WriteFile(filepath.Join(base, "ada.git", "hooks", "pre-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}

	// Wired as every jaira writer is: its writes are queued for the ref.
	agent := &ticket.Store{Root: b.dir, Actor: "agent"}
	newSyncer(agent, nil, nil)
	set := func(t *testing.T, id string, assignments ...string) {
		if _, err := edit.Set(agent, nil, id, edit.ParseAssignments(assignments), false); err != nil {
			t.Error(err)
		}
	}
	proof := func(a map[string]any) any { return a["dod_items"].([]any)[0].(map[string]any)["proof"] }

	// held sends a write and lets the other writer act while its push waits.
	held := func(t *testing.T, method, path, body string, other func()) map[string]any {
		t.Helper()
		if err := os.WriteFile(hold, nil, 0o644); err != nil {
			t.Fatal(err)
		}
		os.Remove(reached)
		done := make(chan struct{})
		var code int
		var ans map[string]any
		go func() {
			defer close(done)
			code, ans = b.call(method, path, body)
		}()
		for i := 0; ; i++ {
			if _, err := os.Stat(reached); err == nil {
				break
			}
			if i > 400 {
				os.Remove(hold)
				<-done
				t.Fatalf("%s %s never pushed: %d %v", method, path, code, ans)
			}
			time.Sleep(50 * time.Millisecond)
		}
		other()
		if err := os.Remove(hold); err != nil {
			t.Fatal(err)
		}
		<-done
		if code != 200 {
			t.Fatalf("%s %s: %d %v", method, path, code, ans)
		}
		return ans
	}
	older := func(t *testing.T, id string, ans map[string]any) {
		t.Helper()
		if now := b.want(200, "GET", "/"+id, "")["version"]; ans["version"] == now {
			t.Errorf("the answer carries the version %v of the other writer's state", now)
		}
	}

	t.Run("patch", func(t *testing.T) {
		ans := held(t, "PATCH", "/"+id, `{"goal":"mine","assignee":"bob"}`, func() { set(t, id, "goal=AGENT TEXT", "assignee=agent") })
		if ans["goal"] != "mine" || ans["assignee"] != "bob" {
			t.Errorf("goal %q, assignee %q; want what this write left", ans["goal"], ans["assignee"])
		}
		older(t, id, ans)
	})
	t.Run("checklist", func(t *testing.T) {
		ans := held(t, "PATCH", "/"+id+"/dod/1", `{"proof":"mine"}`, func() {
			if _, err := edit.Checklist(agent, id, ticket.SectionDoD, 1, edit.ItemEdit{Proof: "AGENT TEXT"}); err != nil {
				t.Error(err)
			}
		})
		if proof(ans) != "mine" {
			t.Errorf("proof %q; want what this write left", proof(ans))
		}
		older(t, id, ans)
	})
	t.Run("create", func(t *testing.T) {
		var made string
		src := b.follows()
		ans := held(t, "POST", "", `{`+src+`,"title":"New one","goal":"mine","context":"c","dod":["d"],"assignee":"ada"}`, func() {
			all, err := agent.List()
			if err != nil {
				t.Error(err)
			}
			for _, tk := range all {
				if tk.Title == "New one" {
					made = tk.ID
					set(t, made, "goal=AGENT TEXT", "assignee=agent")
				}
			}
		})
		if made == "" {
			t.Fatal("the other writer did not find the new ticket")
		}
		if ans["goal"] != "mine" || ans["assignee"] != "ada" {
			t.Errorf("goal %q, assignee %q; want what this create left", ans["goal"], ans["assignee"])
		}
		older(t, made, ans)
	})
	t.Run("a push that fails is still reported", func(t *testing.T) {
		if err := os.WriteFile(filepath.Join(base, "ada.git", "hooks", "pre-receive"), []byte("#!/bin/sh\necho no; exit 1\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		ans := b.want(200, "PATCH", "/"+id, `{"goal":"later"}`)
		if ans["goal"] != "later" || !strings.Contains(fmt.Sprint(ans["push_error"]), "refused") {
			t.Errorf("goal %q, push_error %v", ans["goal"], ans["push_error"])
		}
	})
}
