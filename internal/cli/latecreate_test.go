package cli

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/outbox"
	"github.com/BeMuCa/jaira/core/ticket"
)

// A create can fail after the ticket file is written. The command, the web and
// sync-tasks answer that as a failure, never as a success.

// blockOutbox puts a plain file where the outbox keeps its tickets, so that
// recording a write fails; blockTags a folder where the tag list belongs.
func blockOutbox(t *testing.T, s *ticket.Store) string {
	t.Helper()
	p := filepath.Join(outbox.At(s).Dir, string(outbox.KindTicket))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func blockTags(t *testing.T, s *ticket.Store) string {
	t.Helper()
	p := filepath.Join(s.Root, ticket.DirName, "tags")
	if err := os.MkdirAll(p, 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// lateBoard is a board with a remote, so every ticket write is recorded.
func lateBoard(t *testing.T) (string, *ticket.Store) {
	t.Helper()
	base := t.TempDir()
	t.Setenv("JAIRA_HOME", filepath.Join(base, "home"))
	t.Setenv("JAIRA_LANES_DIR", filepath.Join(base, "no-lanes"))
	dir := soloBoard(t, base, "ada")
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	return dir, s
}

// ticketsAt counts the ticket files on disk.
func ticketsAt(t *testing.T, s *ticket.Store) int {
	t.Helper()
	all, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	return len(all)
}

func TestCreateThatFailsLateIsNoSuccess(t *testing.T) {
	for _, tc := range []struct {
		name  string
		block func(*testing.T, *ticket.Store) string
		want  string // in the error; "" for any
		body  string // what the web is sent
		args  []string
	}{
		{"recording", blockOutbox, "was not recorded for the remote", `{"title":"x"}`, []string{"create", "x"}},
		{"tag list", blockTags, "tags", `{"title":"x","tags":["a"]}`, []string{"create", "x", "--tag", "a"}},
	} {
		t.Run("command/"+tc.name, func(t *testing.T) {
			dir, s := lateBoard(t)
			tc.block(t, s)
			root := newRoot("test")
			var out, errOut strings.Builder
			root.SetOut(&out)
			root.SetErr(&errOut)
			root.SetArgs(append([]string{"-C", dir}, tc.args...))
			err := root.Execute()
			var coded *codedError
			if err == nil || errors.As(err, &coded) || !strings.Contains(err.Error(), tc.want) || out.String() != "" {
				t.Errorf("err %v, stdout %q", err, out.String())
			}
			if n := ticketsAt(t, s); n != 1 {
				t.Errorf("%d tickets, want the written one", n)
			}
		})
		t.Run("web/"+tc.name, func(t *testing.T) {
			dir, s := lateBoard(t)
			wb := hubOver(t, dir)
			tc.block(t, s)
			w := webDo(t, wb.h, "POST", wb.base, tc.body)
			if w.Code != 500 || !strings.Contains(w.Body.String(), tc.want) {
				t.Errorf("POST = %d %s", w.Code, w.Body.String())
			}
			if n := ticketsAt(t, s); n != 1 {
				t.Errorf("%d tickets, want the written one", n)
			}
		})
	}
}

func TestSyncTasksThatFailsLateIsNoSuccess(t *testing.T) {
	dir, s := lateBoard(t)
	blocked := blockOutbox(t, s)
	payload := syncPayload(t, "a task", "d", "")
	out, err := runCLIStdin(t, dir, payload, "sync-tasks")
	var coded *codedError
	if err == nil || errors.As(err, &coded) || !strings.Contains(err.Error(), "was not recorded for the remote") {
		t.Fatalf("sync-tasks = %v\n%s", err, out)
	}
	if strings.Contains(out, "created") {
		t.Errorf("a failed run reported tickets: %s", out)
	}
	if err := os.Remove(blocked); err != nil {
		t.Fatal(err)
	}
}

// The ticket a failed run wrote is in the task map, so the next run finds it.
func TestSyncTasksDoesNotWriteATicketTwice(t *testing.T) {
	dir, s := lateBoard(t)
	blocked := blockOutbox(t, s)
	payload := syncPayload(t, "a task", "d", "")
	if _, err := runCLIStdin(t, dir, payload, "sync-tasks"); err == nil {
		t.Fatal("the first run was meant to fail")
	}
	if err := os.Remove(blocked); err != nil {
		t.Fatal(err)
	}
	if out, err := runCLIStdin(t, dir, payload, "sync-tasks"); err != nil || !strings.Contains(out, "0 created") {
		t.Errorf("second run = %v\n%s", err, out)
	}
	if n := ticketsAt(t, s); n != 1 {
		t.Errorf("%d tickets, want 1", n)
	}
}
