package journal

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var at = time.Date(2026, 3, 2, 9, 0, 0, 0, time.UTC)

func open(t *testing.T, dir string) (*Journal, Recovery, []Event, error) {
	t.Helper()
	var events []Event
	j, rec, err := Open(dir, func(ev Event) error {
		events = append(events, ev)
		return nil
	})
	if err == nil {
		t.Cleanup(func() { j.Close() })
	}
	return j, rec, events, err
}

func write(t *testing.T, dir, text string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, FileName), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

const (
	line1 = `{"seq":1,"at":"2026-03-02T09:00:00Z","type":"item.added","data":{"id":"I-0001"}}` + "\n"
	line2 = `{"seq":2,"at":"2026-03-02T09:00:00Z","type":"item.retired","data":{"id":"I-0001"}}` + "\n"
	line3 = `{"seq":3,"at":"2026-03-02T09:00:00Z","by":"cli","type":"member.added","data":{"id":"M-0001"}}` + "\n"
)

func TestAppendAndReplay(t *testing.T) {
	dir := t.TempDir()
	j, _, _, err := open(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"I-0001", "I-0002"} {
		if _, err := j.Append(at, CommandLine, ItemAdded, map[string]string{"id": id}); err != nil {
			t.Fatal(err)
		}
	}
	j, rec, events, err := open(t, dir)
	if err != nil || rec.CutBytes != 0 {
		t.Fatalf("reopen: %v, %+v", err, rec)
	}
	if len(events) != 2 || events[1].Seq != 2 || string(events[1].Data) != `{"id":"I-0002"}` || !events[1].At.Equal(at) {
		t.Errorf("events: %+v", events)
	}
	if events[1].By != CommandLine {
		t.Errorf("the event was made by %q", events[1].By)
	}
	if _, err := j.Append(at, "", ItemRetired, map[string]string{"id": "I-0001"}); err == nil {
		t.Error("an event without a name was accepted")
	}
	if ev, err := j.Append(at, CommandLine, ItemRetired, map[string]string{"id": "I-0001"}); err != nil || ev.Seq != 3 {
		t.Errorf("Append after reopen: %+v, %v", ev, err)
	}
}

func TestTornLastLineIsCutOff(t *testing.T) {
	for _, torn := range []string{`{"seq":3,"at":"20`, "{\"seq\":3,\n", "\x00\x00\x00"} {
		dir := t.TempDir()
		write(t, dir, line1+line2+torn)
		j, rec, events, err := open(t, dir)
		if err != nil {
			t.Fatalf("%q: %v", torn, err)
		}
		if rec.Line != 3 || rec.CutBytes != int64(len(torn)) || len(events) != 2 {
			t.Errorf("%q: %+v, %d events", torn, rec, len(events))
		}
		if _, err := j.Append(at, CommandLine, MemberAdded, map[string]string{"id": "M-0001"}); err != nil {
			t.Fatal(err)
		}
		raw, _ := os.ReadFile(filepath.Join(dir, FileName))
		if string(raw) != line1+line2+line3 {
			t.Errorf("%q: the file is now\n%s", torn, raw)
		}
	}
}

func TestLastEventWithoutLineEndIsKept(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, line1+strings.TrimSpace(line2))
	j, rec, events, err := open(t, dir)
	if err != nil || rec.CutBytes != 0 || len(events) != 2 {
		t.Fatalf("%v, %+v, %d events", err, rec, len(events))
	}
	if _, err := j.Append(at, CommandLine, MemberAdded, map[string]string{"id": "M-0001"}); err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(filepath.Join(dir, FileName)); string(raw) != line1+line2+line3 {
		t.Errorf("the file is now\n%s", raw)
	}
}

func TestDamageInTheMiddleNamesTheLine(t *testing.T) {
	for name, text := range map[string]string{
		"broken": line1 + "{oops}\n" + line3,
		"gap":    line1 + line3,
	} {
		dir := t.TempDir()
		write(t, dir, text)
		if _, _, _, err := open(t, dir); err == nil || !strings.Contains(err.Error(), "line 2") {
			t.Errorf("%s: got %v", name, err)
		}
		if raw, _ := os.ReadFile(filepath.Join(dir, FileName)); string(raw) != text {
			t.Errorf("%s: the damaged file was changed", name)
		}
	}
}

func TestResetKeepsTheNumbering(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, line1+line2)
	j, _, _, err := open(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := j.Reset(); err != nil {
		t.Fatal(err)
	}
	if ev, err := j.Append(at, CommandLine, MemberAdded, map[string]string{"id": "M-0001"}); err != nil || ev.Seq != 3 {
		t.Errorf("got %+v, %v", ev, err)
	}
}

func TestForgetErasesOnlyWhatIsPersonal(t *testing.T) {
	dir := t.TempDir()
	const (
		ada     = `{"seq":1,"at":"2026-03-02T09:00:00Z","type":"member.added","data":{"id":"M-0001","name":"Ada","email":"ada@example.org","phone":"1","tier":"plus"}}` + "\n"
		bela    = `{"seq":2,"at":"2026-03-02T09:00:00Z","by":"cli","type":"member.added","data":{"id":"M-0002","name":"Bela"}}` + "\n"
		item    = `{"seq":3,"at":"2026-03-02T09:00:00Z","by":"cli","type":"item.added","data":{"id":"I-0001","name":"Saw"}}` + "\n"
		cleaned = `{"seq":1,"at":"2026-03-02T09:00:00Z","type":"member.added","data":{"email":"","id":"M-0001","name":"former member","phone":"","tier":"plus"}}` + "\n"
	)
	write(t, dir, ada+bela+item)
	j, _, _, err := open(t, dir)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := j.Forget(map[string]bool{"M-0001": true, "I-0001": true}); err != nil {
			t.Fatal(err)
		}
		if raw, _ := os.ReadFile(filepath.Join(dir, FileName)); string(raw) != cleaned+bela+item {
			t.Errorf("the file is now\n%s", raw)
		}
	}
	if ev, err := j.Append(at, CommandLine, MemberBlocked, map[string]string{"id": "M-0002"}); err != nil || ev.Seq != 4 {
		t.Errorf("Append: %+v, %v", ev, err)
	}
	if _, _, events, err := open(t, dir); err != nil || len(events) != 4 {
		t.Errorf("after the next start: %d events, %v", len(events), err)
	}
}

func TestLock(t *testing.T) {
	dir := t.TempDir()
	first, err := Acquire(dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Acquire(dir); !errors.Is(err, ErrLocked) || !strings.Contains(err.Error(), "process") {
		t.Errorf("second lock: %v", err)
	}
	if err := first.Release(); err != nil {
		t.Fatal(err)
	}
	again, err := Acquire(dir)
	if err != nil {
		t.Fatalf("after the release: %v", err)
	}
	again.Release()
}
