package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"

	"toolshed/internal/journal"
)

func TestLogs(t *testing.T) {
	sh := newShell(t)
	sh.run("item", "add", "Saw", "--fee", "1.25")
	sh.run("member", "add", "Ada")
	sh.run("lend", "I-1", "M-1")
	sh.setClock("2026-03-05T10:00:00+01:00")
	sh.run("item", "edit", "I-1", "--fee", "2", "--notes", "new blade", "--tags", "wood")
	sh.run("return", "L-1")
	sh.wantOutput(`Time              By   Event          Records         Changes
2026-03-02 10:00  cli  item.added
2026-03-02 10:00  cli  loan.lent      L-00001 M-0001  due_on=2026-03-09
2026-03-05 10:00  cli  item.edited                    daily_fee=2.00 notes="new blade" tags=["wood"]
2026-03-05 10:00  cli  loan.returned  L-00001 M-0001  fee=6.00
`, "item", "log", "i-1")
	sh.wantOutput(`Time              By   Event          Records         Changes
2026-03-05 10:00  cli  loan.returned  L-00001 I-0001  fee=6.00
2026-03-02 10:00  cli  loan.lent      L-00001 I-0001  due_on=2026-03-09
2026-03-02 10:00  cli  member.added
`, "member", "log", "m-1", "--sort", "-seq")
	sh.wantCode(exitFailure, "item", "log", "I-9")
	sh.wantCode(exitFailure, "member", "log", "M-9")
	sh.wantCode(exitUsage, "member", "log", "M-1", "--sort", "at")
}

// grep returns the names of the files in the data directory that contain text.
func (sh *shell) grep(text string) []string {
	sh.t.Helper()
	entries, err := os.ReadDir(sh.dir)
	if err != nil {
		sh.t.Fatal(err)
	}
	var found []string
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(sh.dir, entry.Name()))
		if err != nil {
			sh.t.Fatal(err)
		}
		if strings.Contains(string(raw), text) {
			found = append(found, entry.Name())
		}
	}
	return found
}

func TestForgetMember(t *testing.T) {
	sh := newShell(t)
	sh.run("item", "add", "Saw")
	sh.run("member", "add", "Ada Brandt", "--email", "ada@example.org", "--phone", "030 5550101")
	sh.run("compact")
	sh.run("lend", "I-1", "M-1")
	sh.wantCode(exitRefused, "member", "forget", "M-1")
	sh.run("return", "L-1")
	outbox := `[{"id":"evt-000002-mailer","hook":"mailer","event":"member.added","body":{"id":"evt-000002","type":"member.added",` +
		`"at":"2026-03-02T09:00:00Z","data":{"id":"M-0001","name":"Ada Brandt","email":"ada@example.org","phone":"030 5550101"}}}]`
	sh.write("outbox.json", outbox)
	sh.wantOutput("M-0001 former member is forgotten\n", "member", "forget", "m-1")
	gone := func(when string) {
		t.Helper()
		for _, text := range []string{"Brandt", "ada@example.org", "5550101"} {
			if files := sh.grep(text); files != nil {
				t.Errorf("%s: %q is still in %s", when, text, files)
			}
		}
	}
	gone("after forget")

	// The program was killed before it came to the outbox.
	sh.write("outbox.json", outbox)
	sh.write(".outbox.json-77", outbox)
	sh.wantOutput("ok: 1 item, 1 member, 1 loan, last event 5\n", "verify")
	gone("after the next start")

	sh.wantCode(exitRefused, "member", "forget", "M-1")
	sh.wantCode(exitRefused, "member", "block", "M-1")
	sh.wantCode(exitFailure, "member", "forget", "M-9")
	sh.wantOutput("ID  Name  Tier  Email  Phone  Loans  Status\n", "member", "list")
	if out := sh.run("member", "list", "--all"); !strings.Contains(out, "former member") || !strings.Contains(out, "forgotten") {
		t.Errorf("member list --all:\n%s", out)
	}
	if out := sh.run("loan", "show", "L-1"); !strings.Contains(out, "M-0001 former member") {
		t.Errorf("loan show:\n%s", out)
	}
}

func TestVerifyLooksIntoTheOutbox(t *testing.T) {
	sh := newShell(t)
	sh.run("item", "add", "Saw")
	sh.write("outbox.json", `[{"id":"evt-000007-mailer","hook":"mailer","event":"item.added","body":{"id":"evt-000007","type":"item.added","at":"2026-03-02T09:00:00Z","data":{"id":"I-0001"}}}]`)
	code, out, errOut := sh.try("verify")
	if code != exitFailure || out != "outbox.json: delivery evt-000007-mailer: is about event 7, but the last event is 1\n" ||
		errOut != "toolshed: 1 problem found\n" {
		t.Errorf("%d %q %q", code, out, errOut)
	}
}

func TestHooksEvents(t *testing.T) {
	sh := newShell(t)
	out := sh.run("hooks", "events")
	for _, eventType := range journal.Types {
		if !strings.Contains(out, "\n"+eventType+" ") {
			t.Errorf("%s is missing in\n%s", eventType, out)
		}
	}
	var list []journal.TypeInfo
	if err := json.Unmarshal([]byte(sh.run("hooks", "events", "--json")), &list); err != nil || !reflect.DeepEqual(list, journal.Catalogue) {
		t.Errorf("JSON: %+v, %v", list, err)
	}
}

func TestDocsListEveryEvent(t *testing.T) {
	raw, err := os.ReadFile("../../docs/api.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, info := range journal.Catalogue {
		row := "| `" + info.Type + "` | " + info.When + " | `" + strings.Join(info.Data, "`, `") + "` |\n"
		if !strings.Contains(string(raw), row) {
			t.Errorf("docs/api.md has no row\n%s", row)
		}
	}
}

// TestJSONIsTheSameAsInTheAPI compares what the commands print with the answers
// of the API for the same library.
func TestJSONIsTheSameAsInTheAPI(t *testing.T) {
	sh := newShell(t)
	sh.run("item", "add", "Saw & file", "--fee", "1.25", "--deposit", "60", "--tags", "wood", "--copies", "3")
	sh.run("item", "add", "Drill")
	sh.run("item", "retire", "I-2")
	sh.run("member", "add", "Ada Brandt", "--email", "ada@example.org", "--phone", "030 1")
	sh.run("member", "add", "Bela")
	sh.run("member", "forget", "M-2")
	sh.run("lend", "I-1", "M-1")
	sh.run("lend", "I-1", "M-1")
	sh.run("return", "L-2")
	sh.setClock("2026-03-12T10:00:00+01:00")
	commands := map[string]string{
		"items":           "item list",
		"items/I-0001":    "item show I-1",
		"members":         "member list",
		"members/M-0002":  "member show M-2",
		"loans":           "loan list",
		"loans/L-00001":   "loan show L-1",
		"loans/L-00002":   "loan show L-2",
		"reports/overdue": "report overdue",
		"reports/revenue": "report revenue",
		"reports/usage":   "report usage",

		"items?retired=all":     "item list --all",
		"members?forgotten=all": "member list --all",
		"items/I-0001/log":      "item log I-1",
		"members/M-0001/log":    "member log M-1",
	}
	srv := sh.serve()
	answers := map[string]any{}
	for path := range commands {
		code, body := srv.request(t, "GET", "/api/v1/"+path, "")
		var answer any
		if err := json.Unmarshal([]byte(body), &answer); err != nil || code != 200 {
			t.Fatalf("%s: %d %s", path, code, body)
		}
		if list, ok := answer.(map[string]any)["data"]; ok {
			answer = list
		}
		answers[path] = answer
	}
	srv.cmd.Process.Signal(syscall.SIGTERM)
	srv.cmd.Wait()
	for path, args := range commands {
		var printed any
		if err := json.Unmarshal([]byte(sh.run(append(strings.Fields(args), "--json")...)), &printed); err != nil {
			t.Fatal(err)
		}
		// The server reminds of the overdue loan after it has started.
		if strings.HasSuffix(path, "/log") {
			printed, answers[path] = withoutReminders(printed), withoutReminders(answers[path])
		}
		if !reflect.DeepEqual(printed, answers[path]) {
			t.Errorf("%s prints\n%v\nthe API answers\n%v", args, printed, answers[path])
		}
	}
}

func withoutReminders(list any) any {
	var rest []any
	for _, row := range list.([]any) {
		if row.(map[string]any)["type"] != journal.LoanOverdue {
			rest = append(rest, row)
		}
	}
	return rest
}

// TestOldDataDirectories goes on working with data that earlier versions wrote.
func TestOldDataDirectories(t *testing.T) {
	for version, tt := range map[string]struct {
		verify string
		log    int // entries for I-0001
		next   string
	}{
		"0.6": {"ok: 3 items, 3 members, 4 loans, last event 15\n", 3, "I-0004"},
		"0.9": {"ok: 4 items, 4 members, 5 loans, last event 21\n", 3, "I-0005"},
	} {
		t.Run(version, func(t *testing.T) {
			sh := newShell(t)
			if err := os.Remove(filepath.Join(sh.dir, "config.json")); err != nil {
				t.Fatal(err)
			}
			if err := os.CopyFS(sh.dir, os.DirFS(filepath.Join("../../examples/old", version))); err != nil {
				t.Fatal(err)
			}
			sh.wantOutput(tt.verify, "verify")
			var log []map[string]any
			if err := json.Unmarshal([]byte(sh.run("item", "log", "I-1", "--json")), &log); err != nil {
				t.Fatal(err)
			}
			if len(log) != tt.log || log[0]["by"] != "" {
				t.Errorf("log: %v", log)
			}
			sh.wantOutput(tt.next+" Saw\n", "item", "add", "Saw")
			sh.run("member", "forget", "M-3")
			before := sh.run("loan", "list", "--json") + sh.run("member", "log", "M-3", "--json") + sh.run("item", "list", "--all")
			sh.run("compact")
			after := sh.run("loan", "list", "--json") + sh.run("member", "log", "M-3", "--json") + sh.run("item", "list", "--all")
			if before != after {
				t.Errorf("before compact\n%s\nafter\n%s", before, after)
			}
			sh.run("verify")
		})
	}
}
