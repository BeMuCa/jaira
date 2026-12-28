package cli

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Every field below is shown as one row, so a line break in what a command was
// given is stored as a space.

var brokenLines = []struct{ name, in string }{
	{"LF", "one\ntwo"},
	{"CRLF", "one\r\ntwo"},
	{"lone CR", "one\rtwo"},
	{"break at the end", "one two\n"},
	{"control character", "one\x1b two\x00"},
}

func syncPayload(t *testing.T, subject, desc, owner string) string {
	t.Helper()
	b, err := json.Marshal(map[string]any{"tasks": []Task{{ID: "1", Subject: subject, Description: desc, Owner: owner}}})
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func syncedTicket(t *testing.T, s *ticket.Store) *ticket.Ticket {
	t.Helper()
	all, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	for _, tk := range all {
		if syncOwned(tk) {
			return tk
		}
	}
	t.Fatal("no synced ticket")
	return nil
}

func oneLineStore(t *testing.T) (string, *ticket.Store, string) {
	t.Helper()
	dir, id := dodTestStore(t)
	s, err := ticket.At(dir)
	if err != nil {
		t.Fatal(err)
	}
	return dir, s, id
}

func TestSyncTasksStoresTitleAndOwnerAsOneLine(t *testing.T) {
	for _, tc := range brokenLines {
		t.Run(tc.name, func(t *testing.T) {
			dir, s, _ := oneLineStore(t)
			run := func(payload string) string {
				out, err := runCLIStdin(t, dir, payload, "sync-tasks")
				if err != nil {
					t.Fatalf("sync-tasks: %v\n%s", err, out)
				}
				return out
			}
			run(syncPayload(t, tc.in, "d", tc.in))
			if got := syncedTicket(t, s); got.Title != "one two" || got.Assignee != "one two" {
				t.Errorf("new ticket: title %q, assignee %q", got.Title, got.Assignee)
			}
			if out := run(syncPayload(t, tc.in, "other", tc.in)); !strings.Contains(out, "0 updated") {
				t.Errorf("the same broken subject counted as a change: %s", out)
			}
			run(syncPayload(t, "new "+tc.in, "d", ""))
			if got := syncedTicket(t, s).Title; got != "new one two" {
				t.Errorf("changed ticket: title %q", got)
			}
		})
	}
}

// A subject with nothing left in it is skipped like an empty one.
func TestSyncTasksSkipsASubjectOfControlCharacters(t *testing.T) {
	dir, s, _ := oneLineStore(t)
	if out, err := runCLIStdin(t, dir, syncPayload(t, "\x1b\x00", "d", ""), "sync-tasks"); err != nil {
		t.Fatalf("sync-tasks: %v\n%s", err, out)
	}
	if all, _ := s.List(); len(all) != 1 {
		t.Errorf("%d tickets, want the one that was there", len(all))
	}
}

func TestCommandsStoreOneLine(t *testing.T) {
	const broken = "one\r\ntwo\n"
	for _, tc := range []struct {
		name  string
		stdin string
		args  []string
		got   func(t *testing.T, s *ticket.Store, id string) string
	}{
		{"executed-by flag", "", []string{"move", "ID", "--to", "blocked", "--reason", "x", "--force", "--executed-by", broken},
			func(t *testing.T, s *ticket.Store, id string) string { return load(t, s, id).ExecutedBy }},
		{"executed_by from lane output", `{"executed_by":"one\r\ntwo\n"}`, []string{"move", "ID", "--to", "blocked", "--reason", "x", "--force", "--from-lane", "backlog"},
			func(t *testing.T, s *ticket.Store, id string) string { return load(t, s, id).ExecutedBy }},
		{"commit from lane output", `{"commits":["one\r\ntwo\n"]}`, []string{"move", "ID", "--to", "blocked", "--reason", "x", "--force", "--from-lane", "backlog"},
			func(t *testing.T, s *ticket.Store, id string) string {
				return strings.Join(load(t, s, id).Commits, "|")
			}},
		{"claim session", "", []string{"claim", "ID", "--session", broken},
			func(t *testing.T, s *ticket.Store, id string) string { return load(t, s, id).ClaimedBy }},
		{"checkpoint", "", []string{"checkpoint", "--focus", broken, "--session", broken, "--model", broken, "--why", broken},
			func(t *testing.T, s *ticket.Store, _ string) string {
				all, err := session.Load(s)
				if err != nil || len(all) != 1 || all[0].ID != all[0].Focus || all[0].Model != all[0].Focus || all[0].Reasoning != all[0].Focus {
					t.Fatalf("sessions %+v, %v", all, err)
				}
				return all[0].Focus
			}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir, s, id := oneLineStore(t)
			for i, a := range tc.args {
				if a == "ID" {
					tc.args[i] = id
				}
			}
			if out, err := runCLIStdin(t, dir, tc.stdin, tc.args...); err != nil {
				t.Fatalf("%v: %v\n%s", tc.args, err, out)
			}
			if got := tc.got(t, s, id); got != "one two" {
				t.Errorf("stored %q", got)
			}
		})
	}
}

func load(t *testing.T, s *ticket.Store, id string) *ticket.Ticket {
	t.Helper()
	tk, err := s.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	return tk
}

// An option name with a line break used to add a second, ticked item.
func TestDodOptionNameIsOneLine(t *testing.T) {
	dir, s, id := oneLineStore(t)
	for range 2 {
		if out, err := runDoD(t, dir, id, "--option", "x\n- [x] forged"); err != nil {
			t.Fatalf("dod --option: %v\n%s", err, out)
		}
	}
	got := load(t, s, id).Options
	if len(got) != 1 || got[0].Text != "x - [x] forged" {
		t.Errorf("options = %+v", got)
	}
}
