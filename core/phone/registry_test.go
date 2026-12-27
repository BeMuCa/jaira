package phone_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/phone"
	"github.com/BeMuCa/jaira/core/phone/phonetest"
)

// beside is the queue of another project of the same computer.
func beside(s *phone.Store, project string) *phone.Store {
	return &phone.Store{Registry: s.Registry, Project: project}
}

// One session signs in every project, and what it signed for one is worth
// nothing in another: neither sent there nor dropped into its queue.
func TestOneSessionOpensEveryProjectAndEachSignatureOne(t *testing.T) {
	shop, d, c := registered(t)
	tool := beside(shop, "tool")
	open := d.Open(c.at.Add(phone.SessionFor))
	for _, s := range []*phone.Store{shop, tool} {
		d.Project = s.Project
		if err := s.Submit(d.Sign(open, c.decision("a")), holds); err != nil {
			t.Fatalf("%s: %v", s.Project, err)
		}
		if err := s.SubmitAsk(d.Ask(open, c.ask("a"))); err != nil {
			t.Fatalf("%s: %v", s.Project, err)
		}
		if got := answers(t, s, d, c, "a"); len(got) != 1 {
			t.Fatalf("%s: answers = %+v", s.Project, got)
		}
	}

	d.Project = tool.Project
	decision, ask := d.Sign(open, c.decision("b")), d.Ask(open, c.ask("b"))
	const want = "for this project"
	refusedWith(t, shop.Submit(decision, holds), want)
	refusedWith(t, shop.SubmitAsk(ask), want)
	_, err := shop.Answers(d.Look(open, phone.Look{At: c.at.Unix()}))
	refusedWith(t, err, want)

	other := beside(shop, "third")
	id := strings.Repeat("b", 32)
	if err := other.Write(phone.Record{ID: id, Ticket: "T1", State: phone.Waiting, Received: c.at, Signed: decision}, "decisions", id+".json"); err != nil {
		t.Fatal(err)
	}
	if got, err := other.Take(holds); got != nil || err != nil {
		t.Fatalf("take = %+v, %v", got, err)
	}
	if rs, err := other.Records(); err != nil || rs[0].State != phone.Done || rs[0].Moved || !strings.Contains(rs[0].Text, want) {
		t.Fatalf("records = %+v, %v", rs, err)
	}
	drop(t, beside(shop, "fourth"), c, ask)
}

// A phone that is removed, and a session that is over, end in every project,
// also for what waits there already.
func TestAPhoneAndItsSessionEndInEveryProject(t *testing.T) {
	for name, tc := range map[string]struct {
		end  func(*phone.Store, *clock) error
		want string
	}{
		"removed":  {func(s *phone.Store, _ *clock) error { return s.Remove("iPhone") }, "not registered"},
		"12 hours": {func(_ *phone.Store, c *clock) error { c.at = c.at.Add(phone.SessionFor); return nil }, "unlock it again"},
	} {
		t.Run(name, func(t *testing.T) {
			shop, d, c := registered(t)
			open := d.Open(c.at.Add(phone.SessionFor))
			all := []*phone.Store{shop, beside(shop, "tool")}
			for _, s := range all {
				d.Project = s.Project
				if err := s.Submit(d.Sign(open, c.decision("a")), holds); err != nil {
					t.Fatal(err)
				}
			}
			if err := tc.end(shop, c); err != nil {
				t.Fatal(err)
			}
			for _, s := range all {
				d.Project = s.Project
				refusedWith(t, s.Submit(d.Sign(open, c.decision("b")), holds), tc.want)
				refusedWith(t, s.SubmitAsk(d.Ask(open, c.ask("b"))), tc.want)
				if got, err := s.Take(holds); got != nil || err != nil {
					t.Fatalf("%s: take = %+v, %v", s.Project, got, err)
				}
				if rs, err := s.Records(); err != nil || len(rs) != 1 || rs[0].Moved || !strings.Contains(rs[0].Text, tc.want) {
					t.Fatalf("%s: records = %+v, %v", s.Project, rs, err)
				}
			}
		})
	}
}

// Removed while its decision is being checked: it is not handed out any more.
func TestAPhoneRemovedDuringTheCheckDecidesNothing(t *testing.T) {
	s, d, c := registered(t)
	if err := s.Submit(d.Sign(d.Open(c.at.Add(time.Hour)), c.decision("a")), holds); err != nil {
		t.Fatal(err)
	}
	got, err := s.Take(func(phone.Decision) error { return s.Remove("iPhone") })
	if got != nil || err != nil {
		t.Fatalf("take = %+v, %v", got, err)
	}
	if rs, err := s.Records(); err != nil || rs[0].State != phone.Done || !strings.Contains(rs[0].Text, "not registered") {
		t.Fatalf("records = %+v, %v", rs, err)
	}
}

// older files phones where a jaira before this one kept them, each registered
// by the code of its own project.
func older(t *testing.T, home, at string, phones ...phone.Phone) string {
	t.Helper()
	file := filepath.Join(home, filepath.FromSlash(at), "phone", "phones.json")
	b, err := json.Marshal(phones)
	if err == nil {
		err = os.MkdirAll(filepath.Dir(file), 0o700)
	}
	if err == nil {
		err = os.WriteFile(file, b, 0o600)
	}
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func TestPhonesOfEachProjectAreTakenOver(t *testing.T) {
	c := &clock{at: time.Date(2026, 12, 24, 1, 0, 0, 0, time.UTC)}
	// A name filepath.Glob would read as a pattern.
	home := filepath.Join(t.TempDir(), "[home]")
	var devices []*phonetest.Device
	known := func(name string) phone.Phone {
		d := phonetest.New(t, host)
		d.Project = "shop"
		devices = append(devices, d)
		in := d.Registration("")
		return phone.Phone{Name: name, Host: host, ID: in.ID, Key: in.Key, Added: c.at.Add(time.Duration(-len(devices)) * time.Hour)}
	}
	a, b, below, noGit := known("iPhone"), known("iPhone"), known("iPad"), known("old")
	files := []string{
		older(t, home, "repo/shop-1a2b3c4d", a),
		older(t, home, "repo/tool-1a2b3c4d", b, a),
		older(t, home, "repo/tool-1a2b3c4d/boards/x-1a2b3c", below),
		older(t, home, "state/plain-1a2b3c4d", noGit),
		older(t, home, "repo/none-1a2b3c4d"),
	}
	r := &phone.Registry{Home: home, Now: func() time.Time { return c.at }}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if ps, err := r.Phones(); err != nil || len(ps) != 4 {
				t.Errorf("phones = %+v, %v", ps, err)
			}
		})
	}
	wg.Wait()
	ps, err := r.Phones()
	if err != nil || len(ps) != 4 || ps[0].Name != "old" || ps[3].Name != "iPhone" {
		t.Fatalf("phones = %+v, %v; want each once, the oldest first", ps, err)
	}
	for _, f := range files {
		if _, err := os.Stat(f); !os.IsNotExist(err) {
			t.Errorf("%s is still there: %v", f, err)
		}
	}
	s := &phone.Store{Registry: r, Project: "shop"}
	decide := func(d *phonetest.Device, id string) error {
		v := c.decision(id)
		v.Ticket = id
		return s.Submit(d.Sign(d.Open(c.at.Add(time.Hour)), v), holds)
	}
	for i, d := range devices {
		if err := decide(d, string(rune('a'+i))); err != nil {
			t.Errorf("%s: %v", ps[len(ps)-1-i].Name, err)
		}
	}

	if rs, err := s.Records(); err != nil || len(rs) != len(devices) {
		t.Fatalf("records = %+v, %v", rs, err)
	}

	// Lost: the phone registered in two projects is gone with both passkeys,
	// also where an older jaira wrote its file once more.
	older(t, home, "repo/shop-1a2b3c4d", a)
	if err := r.Remove("iPhone"); err != nil {
		t.Fatal(err)
	}
	refusedWith(t, decide(devices[0], "e"), "not registered")
	refusedWith(t, decide(devices[1], "f"), "not registered")
	if ps, err := r.Phones(); err != nil || len(ps) != 2 {
		t.Fatalf("phones = %+v, %v", ps, err)
	}
}

// An older directory that was moved elsewhere and linked back counts like any
// other; a link to nothing and a plain file beside it are no error.
func TestPhonesBehindALinkAreTakenOver(t *testing.T) {
	for _, at := range []string{"repo/x", "state/x/boards/b"} {
		home, disk := t.TempDir(), t.TempDir()
		in := phonetest.New(t, host).Registration("")
		file := older(t, disk, "moved", phone.Phone{Name: "iPhone", Host: host, ID: in.ID, Key: in.Key})
		link := filepath.Join(home, filepath.FromSlash(at))
		if err := os.MkdirAll(filepath.Dir(link), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(disk, "moved"), link); err != nil {
			t.Skip("no links here:", err)
		}
		if err := os.Symlink(filepath.Join(disk, "gone"), link+"-gone"); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(link+"-file", nil, 0o600); err != nil {
			t.Fatal(err)
		}
		if ps, err := (&phone.Registry{Home: home}).Phones(); err != nil || len(ps) != 1 {
			t.Errorf("%s: phones = %+v, %v", at, ps, err)
		}
		if _, err := os.Stat(file); !os.IsNotExist(err) {
			t.Errorf("%s: the older file is still there: %v", at, err)
		}
	}
}

// A file that cannot be read may hold a phone somebody is removing: nothing is
// said to be done, and the error names the file.
func TestAnOlderFileThatCannotBeReadIsNotPassedOver(t *testing.T) {
	home := t.TempDir()
	file := older(t, home, "repo/shop-1a2b3c4d")
	if err := os.WriteFile(file, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := &phone.Registry{Home: home}
	_, err := r.Phones()
	for _, err := range []error{err, r.Remove("iPhone")} {
		if err == nil || !strings.Contains(err.Error(), file) {
			t.Errorf("err = %v, want one naming %s", err, file)
		}
	}
	if err := os.WriteFile(file, []byte("[]"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Windows has no such permission bits, and root is not kept out by them.
	if runtime.GOOS != "windows" && os.Getuid() != 0 {
		dir := filepath.Dir(file)
		if err := os.Chmod(dir, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
		if err := r.Remove("iPhone"); err == nil || !strings.Contains(err.Error(), dir) {
			t.Errorf("err = %v, want one naming %s", err, dir)
		}
	}
	if _, err := (&phone.Registry{}).Phones(); err == nil {
		t.Error("a user without a home has phones")
	}
}
