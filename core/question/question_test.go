package question

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// file leaves a record as the cockpit writes it.
func file(t *testing.T, home, name string, fields map[string]any) {
	t.Helper()
	rec := map[string]any{"asked": "2026-12-26T10:00:00.000Z", "project": "", "ticket": nil, "title": "t", "question": "Go?", "options": []string{},
		"recommended": nil, "answer": nil, "followed": nil, "answered": nil, "waited_min": nil, "settled": nil}
	for k, v := range fields {
		rec[k] = v
	}
	b, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, recordsDir, "2026-12", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

func one(t *testing.T, r *Reader) Question {
	t.Helper()
	all, err := r.Open()
	if err != nil || len(all) != 1 {
		t.Fatalf("open = %+v, %v; want one", all, err)
	}
	return all[0]
}

func TestOnlyTheOpenQuestionsOfTheProjectAreListed(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ada")
	other := filepath.Join(filepath.Dir(root), "x", "ada")
	file(t, home, "20261226T100000000Z-ada-1.json", map[string]any{"project": root, "question": "Older?"})
	file(t, home, "20261226T110000000Z-ada-2.json", map[string]any{"project": root, "asked": "2026-12-26T11:00:00.000Z", "ticket": "A3K9QP",
		"question": "Newer?\n\nWhy it matters.\nMore.", "options": []string{"Yes (Recommended)", "No"}, "recommended": "Yes (Recommended)"})
	file(t, home, "20261226T120000000Z-ada-3.json", map[string]any{"project": root, "answered": "2026-12-26T12:01:00.000Z", "answer": "No", "settled": "answered"})
	file(t, home, "20261226T120000000Z-ada-4.json", map[string]any{"project": root, "settled": "dismissed"})
	file(t, home, "20261226T120000000Z-ada-5.json", map[string]any{"project": other})
	file(t, home, "20261226T120000000Z-bob-6.json", map[string]any{"project": filepath.Join(filepath.Dir(root), "bob")})
	r := NewReader(home, root)
	for range 2 {
		all, err := r.Open()
		if err != nil || len(all) != 2 {
			t.Fatalf("open = %+v, %v", all, err)
		}
		q := all[0]
		if q.Head() != "Newer?" || q.Body() != "Why it matters.\nMore." || q.Ticket != "A3K9QP" || len(q.Options) != 2 || q.Recommended != "Yes (Recommended)" || all[1].Head() != "Older?" {
			t.Fatalf("open = %+v", all)
		}
	}
	// Settled in the cockpit: gone at the next look.
	file(t, home, "20261226T100000000Z-ada-1.json", map[string]any{"project": root, "question": "Older?", "settled": "moved"})
	if q := one(t, r); q.Head() != "Newer?" {
		t.Errorf("left = %+v", q)
	}
	// One that cannot be read is named, and the other still listed.
	if err := os.WriteFile(filepath.Join(home, recordsDir, "2026-12", "20261226T130000000Z-ada-7.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if all, err := r.Open(); len(all) != 1 || err == nil || !strings.Contains(err.Error(), "ada-7.json") {
		t.Errorf("open = %+v, %v", all, err)
	}
}

// Its ticket's question field still holds it until the asker clears it.
func TestAQuestionAboutATicketIsReadAsAnsweredForADay(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ada")
	settled := func(n, ticket string, ago time.Duration, fields map[string]any) {
		rec := map[string]any{"project": root, "ticket": ticket, "answered": time.Now().Add(-ago).UTC().Format(time.RFC3339Nano), "answer": "No", "settled": "answered"}
		for k, v := range fields {
			rec[k] = v
		}
		file(t, home, "20261226T100000000Z-ada-"+n+".json", rec)
	}
	settled("1", "A3K9QP", time.Minute, nil)
	settled("2", "A3K9QQ", 25*time.Hour, nil)
	settled("3", "", time.Minute, nil)
	settled("4", "A3K9QR", time.Minute, map[string]any{"answer": nil, "settled": "moved"})
	r := NewReader(home, root)
	for range 2 {
		if q := one(t, r); q.Ticket != "A3K9QP" || !q.IsAnswered {
			t.Errorf("read = %+v", q)
		}
	}
}

func TestNoHomeAndNoRecordsAreNoQuestions(t *testing.T) {
	for _, home := range []string{"", t.TempDir()} {
		if all, err := NewReader(home, t.TempDir()).Open(); len(all) != 0 || err != nil {
			t.Errorf("home %q: %+v, %v", home, all, err)
		}
	}
}

// A question is filed under the main checkout, and asked for in a worktree.
func TestAWorktreeReadsTheQuestionsOfItsRepository(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	main, tree := filepath.Join(dir, "ada"), filepath.Join(dir, "ada-a3k9qp")
	for _, args := range [][]string{{"init", "-q", main}, {"-C", main, "-c", "user.name=a", "-c", "user.email=a@b", "commit", "-q", "--allow-empty", "-m", "x"}, {"-C", main, "worktree", "add", "-q", tree}} {
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	file(t, home, "20261226T100000000Z-ada-1.json", map[string]any{"project": main})
	for _, root := range []string{main, tree} {
		one(t, NewReader(home, root))
	}
}

func TestAnAnswerWaitsUntilItIsTaken(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ada")
	file(t, home, "20261226T100000000Z-ada-1.json", map[string]any{"project": root, "options": []string{"Yes", "No"}})
	r := NewReader(home, root)
	q := one(t, r)
	if err := Give(home, q, " No \n"); err != nil {
		t.Fatal(err)
	}
	if !one(t, r).IsAnswered {
		t.Error("an answered question reads as open")
	}
	b, err := os.ReadFile(filepath.Join(home, answersFile))
	if err != nil {
		t.Fatal(err)
	}
	// The names the cockpit reads (boardAnswersIn).
	var got []map[string]any
	if err := json.Unmarshal(b, &got); err != nil || len(got) != 1 || got[0]["file"] != "2026-12/20261226T100000000Z-ada-1.json" ||
		got[0]["project"] != root || got[0]["question"] != "Go?" || got[0]["answer"] != "No" || len(got[0]["options"].([]any)) != 2 || got[0]["at"] == "" {
		t.Errorf("answers = %s, %v", b, err)
	}
	if err := Give(home, q, "Yes"); err == nil {
		t.Error("a second answer was taken")
	}
	if err := Taken(home, q.File); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(home, answersFile)); !os.IsNotExist(err) {
		t.Errorf("the file stays without an answer: %v", err)
	}
	if one(t, r).IsAnswered {
		t.Error("still answered after it was taken")
	}
}

func TestAnAnswerToAnotherQuestionThanTheOneShownIsRefused(t *testing.T) {
	const name = "20261226T100000000Z-ada-1.json"
	root := filepath.Join(t.TempDir(), "ada")
	for _, c := range []struct {
		name, answer, want string
		now                map[string]any
	}{
		{"empty", " \n", "empty", nil},
		{"answered in the cockpit", "No", "already has an answer: Yes", map[string]any{"answer": "Yes", "answered": "2026-12-26T12:01:00.000Z", "settled": "answered"}},
		{"settled without a word", "No", "no longer open", map[string]any{"settled": "dismissed"}},
		{"other words", "No", "differently", map[string]any{"question": "Go now?"}},
		{"other options", "No", "differently", map[string]any{"options": []string{"No", "Yes"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			home := t.TempDir()
			file(t, home, name, map[string]any{"project": root, "options": []string{"Yes", "No"}})
			q := one(t, NewReader(home, root))
			now := map[string]any{"project": root, "options": []string{"Yes", "No"}}
			for k, v := range c.now {
				now[k] = v
			}
			file(t, home, name, now)
			if err := Give(home, q, c.answer); err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want %q", err, c.want)
			}
			if _, err := os.Stat(filepath.Join(home, answersFile)); !os.IsNotExist(err) {
				t.Error("something was kept")
			}
		})
	}
}

// Two boards answering at once: of two answers to one question one counts, and
// answers to different ones are both kept.
func TestAnswersAtOnceLoseNothing(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ada")
	file(t, home, "20261226T100000000Z-ada-1.json", map[string]any{"project": root})
	file(t, home, "20261226T100000000Z-ada-2.json", map[string]any{"project": root})
	all, err := NewReader(home, root).Open()
	if err != nil || len(all) != 2 {
		t.Fatal(all, err)
	}
	var wg sync.WaitGroup
	refused := make(chan error, 4)
	for _, q := range append(all, all...) {
		wg.Go(func() {
			if err := Give(home, q, "yes"); err != nil {
				refused <- err
			}
		})
	}
	wg.Wait()
	if kept, err := readAnswers(home); len(kept) != 2 || len(refused) != 2 || err != nil {
		t.Errorf("kept %+v, refused %d, %v", kept, len(refused), err)
	}
}

// A file somebody broke by hand may hold an answer: it is not written over.
func TestAnUnreadableAnswersFileIsLeftAlone(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ada")
	file(t, home, "20261226T100000000Z-ada-1.json", map[string]any{"project": root})
	q := one(t, NewReader(home, root))
	path := filepath.Join(home, answersFile)
	if err := os.WriteFile(path, []byte("[{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Give(home, q, "yes"); err == nil {
		t.Error("taken")
	}
	if b, _ := os.ReadFile(path); string(b) != "[{" {
		t.Errorf("the file reads %q", b)
	}
	if all, err := NewReader(home, root).Open(); len(all) != 1 || err == nil {
		t.Errorf("open = %+v, %v", all, err)
	}
}

func TestAClosedQuestionIsSettledInItsRecordAndForTheCockpit(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ada")
	const name = "20261226T100000000Z-ada-1.json"
	file(t, home, name, map[string]any{"project": root, "question": "a < b?", "options": []string{"Yes"}, "asked_by": "s1", "a_later_field": 7})
	path := filepath.Join(home, recordsDir, "2026-12", name)
	was, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// As JavaScript writes it.
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(was), `\u003c`, "<")), 0o600); err != nil {
		t.Fatal(err)
	}
	r := NewReader(home, root)
	q := one(t, r)
	// The second time as from a page that was not read again, and once more when a
	// cockpit has taken it.
	for i := range 3 {
		if n, bad := Close(home, []Question{q}); n != 1 || bad != nil {
			t.Fatalf("closed %d, %v", n, bad)
		}
		if all, err := r.Open(); err != nil || len(all) != 0 {
			t.Fatalf("still listed: %+v, %v", all, err)
		}
		answers, err := readAnswers(home)
		if err != nil || i < 2 && len(answers) != 1 || i < 2 && (!answers[0].Closed || answers[0].Answer != "" || answers[0].Text != "a < b?" || answers[0].Project != root) {
			t.Fatalf("for the cockpit: %+v, %v", answers, err)
		}
		if i == 1 {
			if err := Taken(home, q.File); err != nil {
				t.Fatal(err)
			}
		}
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var rec map[string]any
	if err := json.Unmarshal(b, &rec); err != nil || rec["settled"] != "dismissed" || rec["answered"] == nil || rec["answer"] != nil || rec["a_later_field"] != 7.0 || rec["asked_by"] != "s1" ||
		!strings.Contains(string(b), "\n  \"question\": \"a < b?\",\n") {
		t.Errorf("record = %s, %v", b, err)
	}
	if err := Give(home, q, "Yes"); err == nil {
		t.Error("a closed question took an answer")
	}
}

func TestClosingSeveralClosesWhatItCanAndNamesTheRest(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ada")
	put := func(n string, fields map[string]any) {
		rec := map[string]any{"project": root, "question": "Q" + n + "?"}
		for k, v := range fields {
			rec[k] = v
		}
		file(t, home, "20261226T100000000Z-ada-"+n+".json", rec)
	}
	for _, n := range []string{"1", "2", "3", "4", "5"} {
		put(n, nil)
	}
	all, err := NewReader(home, root).Open()
	if err != nil || len(all) != 5 {
		t.Fatal(all, err)
	}
	put("1", map[string]any{"question": "Q1, and CI is red?"})
	put("2", map[string]any{"answer": "Yes", "answered": "2026-12-26T12:01:00.000Z", "settled": "answered"})
	for _, q := range all {
		if q.Text == "Q3?" {
			if err := Give(home, q, "Yes"); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := os.WriteFile(filepath.Join(home, recordsDir, "2026-12", "20261226T100000000Z-ada-4.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	n, bad := Close(home, all)
	said := errors.Join(bad...).Error()
	if n != 2 || len(bad) != 3 || !strings.Contains(said, "Q1?: it reads differently") || !strings.Contains(said, "Q3?: it already has an answer") || !strings.Contains(said, "Q4?: it could not be read") {
		t.Errorf("closed %d: %s", n, said)
	}
	answers, err := readAnswers(home)
	if err != nil || len(answers) != 2 || answers[0].Answer != "Yes" || !answers[1].Closed || answers[1].Text != "Q5?" {
		t.Errorf("answers = %+v, %v", answers, err)
	}
}

// Two pages, or a page and Comms, at once: neither loses what the other wrote.
func TestClosingAtOnceLosesNothing(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ada")
	const n = 8
	for i := range n {
		file(t, home, fmt.Sprintf("20261226T100000000Z-ada-%d.json", i), map[string]any{"project": root})
	}
	all, err := NewReader(home, root).Open()
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for _, q := range all {
		wg.Go(func() {
			if n, bad := Close(home, []Question{q}); n != 1 || bad != nil {
				t.Error(n, bad)
			}
		})
	}
	wg.Wait()
	if answers, err := readAnswers(home); err != nil || len(answers) != n {
		t.Errorf("%d entries, %v", len(answers), err)
	}
}

// No session heard of it, so its ticket's question field may hold it for good.
func TestAClosedQuestionAboutATicketIsReadAsSettledWithoutEnd(t *testing.T) {
	home, root := t.TempDir(), filepath.Join(t.TempDir(), "ada")
	file(t, home, "20261226T100000000Z-ada-1.json", map[string]any{"project": root, "ticket": "A3K9QP", "answered": "2020-01-01T00:00:00Z", "settled": "dismissed"})
	file(t, home, "20261226T100000000Z-ada-2.json", map[string]any{"project": root, "ticket": "A3K9QP", "answered": "2020-01-01T00:00:00Z", "settled": "moved"})
	r := NewReader(home, root)
	for range 2 {
		if q := one(t, r); !q.IsAnswered || q.Answered.IsZero() {
			t.Errorf("%+v", q)
		}
	}
}
