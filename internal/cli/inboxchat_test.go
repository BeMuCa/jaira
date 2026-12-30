package cli

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/question"
	"github.com/BeMuCa/jaira/core/ticket"
)

// chatQuestion files a question for the project at root as the cockpit does.
func chatQuestion(t *testing.T, name, root string, fields map[string]any) {
	t.Helper()
	rec := map[string]any{"asked": "2026-12-26T10:00:00.000Z", "project": root, "ticket": nil, "options": []string{}, "answered": nil, "settled": nil}
	for k, v := range fields {
		rec[k] = v
	}
	b, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(os.Getenv("JAIRA_HOME"), "questions", "2026-12")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestInboxListsTheOpenQuestionsOfTheChats(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir, id := dodTestStore(t)
	base := filepath.Base(dir)
	chatQuestion(t, "20261226T100000000Z-"+base+"-1.json", dir, map[string]any{"ticket": ticket.Handle(id), "question": "Which way?\nLeft is short.\n\nRight is dry.",
		"options": []string{"Left (Recommended)", "Right"}, "recommended": "Left (Recommended)"})
	chatQuestion(t, "20261226T100000000Z-"+base+"-2.json", filepath.Join(dir, "other", base), map[string]any{"question": "Another project?"})
	out, err := runCLI(t, dir, "inbox")
	if err != nil {
		t.Fatalf("inbox: %v\n%s", err, out)
	}
	want := ticket.Handle(id) + "  question from a chat: Which way?\n  Left is short.\n  Right is dry.\n  1. Left (Recommended)\n  2. Right\n"
	if !strings.Contains(out, want) || strings.Contains(out, "Another project?") {
		t.Errorf("inbox:\n%s\nwant\n%s", out, want)
	}
	var row map[string]any
	for _, r := range jsonCLI(t, dir, "inbox")["entries"].([]any) {
		if r := r.(map[string]any); r["kind"] == "chat_question" {
			row = r
		}
	}
	if row == nil {
		t.Fatal("--json has no chat_question")
	}
	if row["question"] != "Which way?" || row["about"] != ticket.Handle(id) || row["recommended"] != "Left (Recommended)" || len(row["options"].([]any)) != 2 ||
		row["note"] != chatQuestionNote || row["written_by"] != nil {
		t.Errorf("--json: %v", row)
	}
	// Acknowledged by its key, it stays away.
	if out, err := runCLI(t, dir, "inbox", "--ack", row["keys"].([]any)[0].(string)); err != nil {
		t.Fatalf("ack: %v\n%s", err, out)
	}
	if n := countInboxKind(t, dir, "chat_question"); n != 0 {
		t.Errorf("%d after the ack", n)
	}
}

// The rest is listed, and what could not be read is said beside it.
func TestInboxNamesAChatQuestionItCannotRead(t *testing.T) {
	t.Setenv("JAIRA_USER", "berk")
	dir, _ := dodTestStore(t)
	base := filepath.Base(dir)
	chatQuestion(t, "20261226T100000000Z-"+base+"-1.json", dir, map[string]any{"question": "Which way?"})
	bad := "20261226T100000000Z-" + base + "-2.json"
	chatQuestion(t, bad, dir, map[string]any{"question": 7})
	out, err := runCLI(t, dir, "inbox")
	if err != nil || !strings.Contains(out, "question from a chat: Which way?") || !strings.Contains(out, "jaira: warning: questions of the chats: "+bad) {
		t.Errorf("inbox: %v\n%s", err, out)
	}
}

// Read, acknowledged and answered on a board with a remote, the words of a
// question are in no git object, on either side, and in no file but its record
// and the answer kept beside it. Those are out of git too, where that directory
// lies in a repository.
func TestAChatQuestionLeavesThisComputerNowhere(t *testing.T) {
	t.Setenv("JAIRA_USER", "")
	ada, _ := twoBoards(t)
	id := createTicket(t, ada, "Login form")
	const secret = "zanzibar"
	base := filepath.Base(ada)
	for _, n := range []string{"1", "2"} {
		chatQuestion(t, "20261226T100000000Z-"+base+"-"+n+".json", ada, map[string]any{"ticket": ticket.Handle(id), "question": secret + " " + n + "?", "options": []string{secret + " yes", "no"}})
	}
	home := os.Getenv("JAIRA_HOME")
	all, err := question.NewReader(home, ada).Open()
	if err != nil || len(all) != 2 {
		t.Fatal(all, err)
	}
	if err := question.Give(home, all[0], secret+" yes"); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"pull", id}, {"inbox"}, {"inbox", "--json"}, {"note", id, "a write that sends"}, {"inbox", "--all"}, {"fetch"}} {
		if out, err := runAndSend(t, ada, args...); err != nil {
			t.Fatalf("%v: %v\n%s", args, err, out)
		}
	}
	for _, repo := range []string{ada, filepath.Join(filepath.Dir(ada), "board.git")} {
		out, err := exec.Command("git", "-C", repo, "cat-file", "--batch-all-objects", "--batch").Output()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Contains(out, []byte("Login form")) {
			t.Fatalf("%s: the ticket did not arrive, so this proves nothing", repo)
		}
		if bytes.Contains(out, []byte(secret)) {
			t.Errorf("%s holds the words of the question", repo)
		}
	}
	err = filepath.WalkDir(filepath.Dir(ada), func(path string, f fs.DirEntry, err error) error {
		if err != nil || !f.Type().IsRegular() {
			return err
		}
		b, err := os.ReadFile(path)
		rel, _ := filepath.Rel(home, path)
		if bytes.Contains(b, []byte(secret)) && !strings.HasPrefix(rel, "questions"+string(filepath.Separator)) {
			t.Errorf("%s holds the words of the question", path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	gitRun(t, home, "init", "--quiet")
	if out, err := exec.Command("git", "-C", home, "status", "--porcelain", "--untracked-files=all", "questions").CombinedOutput(); err != nil || len(out) != 0 {
		t.Errorf("git would take %s, %v", out, err)
	}
	if out, err := runCLI(t, ada, "inbox", "answer-taken", all[0].File); err != nil {
		t.Fatalf("answer-taken: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(home, "questions", "answers.json")); !os.IsNotExist(err) {
		t.Errorf("the answer is still kept: %v", err)
	}
}
