package service

import (
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"
)

// Paths and environments a person can have: spaces, quotes, the characters a
// service file gives a meaning (% and $ in systemd, & and < in XML).
var hostile = []string{
	`/usr/local/bin/jaira`,
	`/opt/my apps/jaira`,
	`/opt/a"b'c/jaira`,
	`/opt/100%/jaira %h %n`,
	`/opt/a&b/<c>/jaira`,
	`/opt/$HOME/${x}/ja\ira`,
	`C:\Program Files\jaira & co\jaira.exe`,
}

func TestUnitQuotesExecutableAndEnvironment(t *testing.T) {
	for _, tc := range []struct{ exe, path, execLine, envLine string }{
		{`/usr/local/bin/jaira`, `/usr/bin:/bin`,
			`ExecStart="/usr/local/bin/jaira" web --no-open --port 4747`, `Environment="PATH=/usr/bin:/bin"`},
		{`/opt/my apps/jaira`, `/opt/my bin:/bin`,
			`ExecStart="/opt/my apps/jaira" web --no-open --port 4747`, `Environment="PATH=/opt/my bin:/bin"`},
		{`/opt/a"b'c/jaira`, `/a"b`,
			`ExecStart="/opt/a\"b'c/jaira" web --no-open --port 4747`, `Environment="PATH=/a\"b"`},
		{`/opt/100%/jaira %h %n`, `/100%/bin`,
			`ExecStart="/opt/100%%/jaira %%h %%n" web --no-open --port 4747`, `Environment="PATH=/100%%/bin"`},
		{`/opt/a&b/<c>/jaira`, `/a&b:/<c>`,
			`ExecStart="/opt/a&b/<c>/jaira" web --no-open --port 4747`, `Environment="PATH=/a&b:/<c>"`},
		{`/opt/$HOME/${x}/ja\ira`, `/$HOME`,
			`ExecStart="/opt/$$HOME/$${x}/ja\\ira" web --no-open --port 4747`, `Environment="PATH=/$HOME"`},
	} {
		got := Unit(Spec{Exe: tc.exe, Port: 4747, Env: []string{"PATH=" + tc.path}})
		for _, want := range []string{tc.execLine, tc.envLine, "Restart=on-failure", "WantedBy=default.target"} {
			if !strings.Contains(got+"\n", want+"\n") {
				t.Errorf("exe %q: unit lacks line %q:\n%s", tc.exe, want, got)
			}
		}
	}
}

// Whatever the path holds, the plist reads back as the same strings.
func TestPlistRoundTripsHostileStrings(t *testing.T) {
	for _, exe := range hostile {
		path := exe + `:/a b:%&<>"'`
		got := Plist(Spec{Exe: exe, Port: 4747, Env: []string{"PATH=" + path}}, exe+".log")
		d := xml.NewDecoder(strings.NewReader(got))
		var strs []string
		for {
			tok, err := d.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("exe %q: plist is not XML: %v\n%s", exe, err, got)
			}
			if se, ok := tok.(xml.StartElement); ok && se.Name.Local == "string" {
				var v string
				if err := d.DecodeElement(&v, &se); err != nil {
					t.Fatal(err)
				}
				strs = append(strs, v)
			}
		}
		want := []string{Label, exe, "web", "--no-open", "--port", "4747", path, exe + ".log", exe + ".log"}
		if !reflect.DeepEqual(strs, want) {
			t.Errorf("exe %q: strings %q; want %q", exe, strs, want)
		}
		// starts at login, and again only after a failure
		flat := strings.Join(strings.Fields(got), "")
		for _, key := range []string{
			"<key>RunAtLoad</key><true></true>",
			"<key>KeepAlive</key><dict><key>SuccessfulExit</key><false></false></dict>",
		} {
			if !strings.Contains(flat, key) {
				t.Errorf("exe %q: plist lacks %s:\n%s", exe, key, got)
			}
		}
	}
}

func decodeUTF16(t *testing.T, b []byte) string {
	t.Helper()
	if len(b) < 2 || b[0] != 0xFF || b[1] != 0xFE || len(b)%2 != 0 {
		t.Fatalf("not UTF-16LE with a BOM: % x", b[:min(len(b), 4)])
	}
	u := make([]uint16, 0, len(b)/2)
	for i := 2; i < len(b); i += 2 {
		u = append(u, uint16(b[i])|uint16(b[i+1])<<8)
	}
	return string(utf16.Decode(u))
}

func TestTaskXMLQuotesTheCommandLine(t *testing.T) {
	for _, exe := range hostile {
		got := decodeUTF16(t, TaskXML(Spec{Exe: exe, Port: 4747}, `PC\ann & <bo>`))
		// The declaration says UTF-16; the decoded text is what xml sees.
		var task struct {
			Command   string `xml:"Actions>Exec>Command"`
			Arguments string `xml:"Actions>Exec>Arguments"`
			User      string `xml:"Principals>Principal>UserId"`
			Trigger   string `xml:"Triggers>LogonTrigger>UserId"`
			Enabled   string `xml:"Triggers>LogonTrigger>Enabled"`
			LogonType string `xml:"Principals>Principal>LogonType"`
			RunLevel  string `xml:"Principals>Principal>RunLevel"`
			Instances string `xml:"Settings>MultipleInstancesPolicy"`
			NoBattery string `xml:"Settings>DisallowStartIfOnBatteries"`
			StopOnBat string `xml:"Settings>StopIfGoingOnBatteries"`
			Limit     string `xml:"Settings>ExecutionTimeLimit"`
			Interval  string `xml:"Settings>RestartOnFailure>Interval"`
			Count     string `xml:"Settings>RestartOnFailure>Count"`
		}
		d := xml.NewDecoder(strings.NewReader(got))
		d.CharsetReader = func(_ string, r io.Reader) (io.Reader, error) { return r, nil }
		if err := d.Decode(&task); err != nil {
			t.Fatalf("exe %q: not XML: %v\n%s", exe, err, got)
		}
		if task.Command != "conhost.exe" || task.Arguments != `--headless "`+exe+`" web --no-open --port 4747` {
			t.Errorf("exe %q: command %q %q", exe, task.Command, task.Arguments)
		}
		if task.User != `PC\ann & <bo>` || task.Trigger != task.User {
			t.Errorf("user %q, trigger %q", task.User, task.Trigger)
		}
		// at logon without administrator rights, on battery too, never cut off, again after a failure
		rules := []string{task.Enabled, task.LogonType, task.RunLevel, task.Instances, task.NoBattery, task.StopOnBat, task.Limit, task.Interval, task.Count}
		if want := []string{"true", "InteractiveToken", "LeastPrivilege", "IgnoreNew", "false", "false", "PT0S", "PT1M", "3"}; !reflect.DeepEqual(rules, want) {
			t.Errorf("task rules %q; want %q", rules, want)
		}
	}
}

type call struct{ name, args string }

type fake struct {
	calls []call
	fail  string // a command line (name + args) that fails
	// answers is what Query says: the task exists.
	taskExists bool
}

func (f *fake) run(name string, args ...string) ([]byte, error) {
	line := strings.Join(args, " ")
	f.calls = append(f.calls, call{name, line})
	if name+" "+line == "schtasks /Query /TN "+TaskName {
		if f.taskExists {
			return nil, nil
		}
		return []byte("ERROR: not found"), errors.New("exit 1")
	}
	if f.fail != "" && strings.HasPrefix(name+" "+line, f.fail) {
		return []byte("boom"), errors.New("exit 1")
	}
	return nil, nil
}

func (f *fake) lines() []string {
	var out []string
	for _, c := range f.calls {
		if c.name == "schtasks" && strings.HasPrefix(c.args, "/Query") {
			continue
		}
		out = append(out, c.name+" "+c.args)
	}
	return out
}

func mgr(t *testing.T, goos string, f *fake) Manager {
	t.Helper()
	return Manager{GOOS: goos, Home: t.TempDir(), UID: 501, User: `PC\ann`, Run: f.run}
}

var spec = Spec{Exe: "/opt/my apps/jaira", Port: 4747, Env: []string{"PATH=/usr/bin"}}

func TestInstallEachOS(t *testing.T) {
	for _, tc := range []struct {
		goos string
		file string // relative to home; empty on windows
		want []string
	}{
		{"linux", ".config/systemd/user/jaira-web.service", []string{
			"systemctl --user daemon-reload", "systemctl --user enable jaira-web.service", "systemctl --user restart jaira-web.service"}},
		{"darwin", "Library/LaunchAgents/dev.jaira.web.plist", []string{
			"launchctl bootout gui/501/dev.jaira.web", "launchctl bootstrap gui/501 {file}"}},
		{"windows", "", []string{
			"schtasks /Create /TN jaira-web /XML {home}/.jaira/web-task.xml /F", "schtasks /End /TN jaira-web", "schtasks /Run /TN jaira-web"}},
	} {
		f := &fake{}
		m := mgr(t, tc.goos, f)
		if err := m.Install(spec); err != nil {
			t.Fatalf("%s: %v", tc.goos, err)
		}
		var want []string
		for _, w := range tc.want {
			w = strings.ReplaceAll(w, "{file}", filepath.ToSlash(m.File()))
			w = strings.ReplaceAll(w, "{home}", filepath.ToSlash(m.Home))
			want = append(want, w)
		}
		got := f.lines()
		for i := range got {
			got[i] = strings.ReplaceAll(got[i], `\`, "/")
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s: commands\n%q\nwant\n%q", tc.goos, got, want)
		}
		if tc.file != "" {
			if m.File() != filepath.Join(m.Home, filepath.FromSlash(tc.file)) {
				t.Errorf("%s: file %s", tc.goos, m.File())
			}
			b, err := os.ReadFile(m.File())
			if err != nil || !strings.Contains(string(b), "/opt/my apps/jaira") {
				t.Errorf("%s: file not written: %v", tc.goos, err)
			}
			if m.Port() != 4747 {
				t.Errorf("%s: Port() = %d", tc.goos, m.Port())
			}
		} else {
			// the definition stays: a failed reinstall goes back to it, Port reads it
			if b, err := os.ReadFile(m.taskFile()); err != nil || !strings.Contains(decodeUTF16(t, b), "/opt/my apps/jaira") {
				t.Errorf("windows: task XML not kept: %v", err)
			}
			if m.Port() != 4747 {
				t.Errorf("windows: Port() = %d", m.Port())
			}
		}
	}
}

func TestInstallRefuses(t *testing.T) {
	for _, tc := range []struct {
		goos string
		spec Spec
		want string
	}{
		{"linux", Spec{Exe: "/x", Port: 0}, "port"},
		{"linux", Spec{Exe: "/x", Port: 70000}, "port"},
		{"freebsd", Spec{Exe: "/x", Port: 4747}, "freebsd"},
		{"plan9", Spec{Exe: "/x", Port: 4747}, "plan9"},
		{"linux", Spec{Exe: "/x\ny", Port: 4747}, "control character"},
		{"darwin", Spec{Exe: "/x", Port: 4747, Env: []string{"PATH=a\nb"}}, "control character"},
		{"windows", Spec{Exe: `C:\a"b\jaira.exe`, Port: 4747}, "double quote"},
	} {
		f := &fake{}
		m := mgr(t, tc.goos, f)
		err := m.Install(tc.spec)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s %+v: %v; want %q", tc.goos, tc.spec, err, tc.want)
		}
		if len(f.calls) != 0 {
			t.Errorf("%s: ran %v before refusing", tc.goos, f.calls)
		}
		if m.File() != "" {
			if _, err := os.Stat(m.File()); err == nil {
				t.Errorf("%s: wrote a file for a refused install", tc.goos)
			}
		}
	}
}

// A step that fails leaves nothing behind - and puts the old file back when
// there was one.
func TestFailedInstallLeavesNoFile(t *testing.T) {
	for _, tc := range []struct{ goos, fail string }{
		{"linux", "systemctl --user enable"},
		{"linux", "systemctl --user restart"},
		{"linux", "systemctl --user daemon-reload"},
		{"darwin", "launchctl bootstrap"},
		{"windows", "schtasks /Create"},
		{"windows", "schtasks /Run"},
	} {
		f := &fake{fail: tc.fail}
		m := mgr(t, tc.goos, f)
		err := m.Install(spec)
		if err == nil || !strings.Contains(err.Error(), "boom") {
			t.Errorf("%s %s: err = %v", tc.goos, tc.fail, err)
		}
		if file := m.File(); file != "" {
			if _, err := os.Stat(file); err == nil {
				t.Errorf("%s %s: %s left behind", tc.goos, tc.fail, file)
			}
		} else {
			if _, err := os.Stat(m.taskFile()); err == nil {
				t.Errorf("%s %s: task XML left behind", tc.goos, tc.fail)
			}
			if tc.fail == "schtasks /Run" && !strings.Contains(strings.Join(f.lines(), "\n"), "schtasks /Delete /TN jaira-web /F") {
				t.Errorf("%s: a task that never started stays registered", tc.goos)
			}
		}
	}

	f := &fake{}
	m := mgr(t, "linux", f)
	if err := m.Install(Spec{Exe: "/old/jaira", Port: 4747}); err != nil {
		t.Fatal(err)
	}
	f.fail = "systemctl --user restart"
	if err := m.Install(Spec{Exe: "/new/jaira", Port: 4747}); err == nil {
		t.Fatal("no error")
	}
	if b, _ := os.ReadFile(m.File()); !strings.Contains(string(b), "/old/jaira") {
		t.Errorf("old unit not restored: %s", b)
	}
}

// The service manager's state goes back too, not only the file: no enable
// symlink for a unit that is gone, the old service running again, and no new
// task where the old one was.
func TestFailedInstallUndoesManagerState(t *testing.T) {
	last := func(f *fake, n int) string {
		l := f.lines()
		return strings.Join(l[len(l)-n:], "\n")
	}
	// first install, restart fails after enable went through
	f := &fake{fail: "systemctl --user restart"}
	m := mgr(t, "linux", f)
	if err := m.Install(spec); err == nil {
		t.Fatal("no error")
	}
	if got, want := last(f, 2), "systemctl --user disable --now jaira-web.service\nsystemctl --user daemon-reload"; got != want {
		t.Errorf("linux first install rolled back with:\n%s", got)
	}

	// reinstall, restart fails: old unit back, old service started again
	f = &fake{}
	m = mgr(t, "linux", f)
	if err := m.Install(Spec{Exe: "/old/jaira", Port: 4747}); err != nil {
		t.Fatal(err)
	}
	f.fail = "systemctl --user restart"
	if err := m.Install(Spec{Exe: "/new/jaira", Port: 4747}); err == nil {
		t.Fatal("no error")
	}
	if got, want := last(f, 2), "systemctl --user daemon-reload\nsystemctl --user restart jaira-web.service"; got != want {
		t.Errorf("linux reinstall rolled back with:\n%s", got)
	}

	// macOS: first install is booted out, a replaced agent is loaded again
	f = &fake{fail: "launchctl bootstrap"}
	m = mgr(t, "darwin", f)
	if err := m.Install(spec); err == nil {
		t.Fatal("no error")
	}
	if got, want := last(f, 1), "launchctl bootout gui/501/"+Label; got != want {
		t.Errorf("darwin first install rolled back with: %s", got)
	}
	f = &fake{}
	m = mgr(t, "darwin", f)
	if err := m.Install(Spec{Exe: "/old/jaira", Port: 4747}); err != nil {
		t.Fatal(err)
	}
	f.fail = "launchctl bootstrap"
	if err := m.Install(Spec{Exe: "/new/jaira", Port: 4747}); err == nil {
		t.Fatal("no error")
	}
	if got, want := last(f, 1), "launchctl bootstrap gui/501 "+m.File(); got != want {
		t.Errorf("darwin reinstall rolled back with: %s", got)
	}
	if b, _ := os.ReadFile(m.File()); !strings.Contains(string(b), "/old/jaira") {
		t.Errorf("old plist not restored: %s", b)
	}

	// Windows: a task that existed is re-created from the definition kept on
	// disk and started; without one the new task is deleted
	f = &fake{}
	m = mgr(t, "windows", f)
	if err := m.Install(Spec{Exe: "/old/jaira", Port: 4747}); err != nil {
		t.Fatal(err)
	}
	f.taskExists, f.fail, f.calls = true, "schtasks /Run", nil
	if err := m.Install(spec); err == nil {
		t.Fatal("no error")
	}
	l := f.lines()
	if b, _ := os.ReadFile(m.taskFile()); !strings.Contains(decodeUTF16(t, b), "/old/jaira") {
		t.Errorf("old task XML not restored: %q", b)
	}
	if n := strings.Count(strings.Join(l, "\n"), "schtasks /Create /TN jaira-web"); n != 2 || !strings.HasPrefix(l[len(l)-1], "schtasks /Run") {
		t.Errorf("windows reinstall rolled back with:\n%s", strings.Join(l, "\n"))
	}
	f = &fake{taskExists: true, fail: "schtasks /Run"}
	m = mgr(t, "windows", f)
	if err := m.Install(spec); err == nil {
		t.Fatal("no error")
	}
	if got, want := last(f, 1), "schtasks /Delete /TN jaira-web /F"; got != want {
		t.Errorf("windows reinstall, old task unreadable, rolled back with: %s", got)
	}
}

func TestUninstall(t *testing.T) {
	for _, goos := range []string{"linux", "darwin", "windows"} {
		f := &fake{}
		m := mgr(t, goos, f)
		// nothing installed: says so, runs nothing that changes anything
		removed, err := m.Uninstall()
		if removed || err != nil {
			t.Errorf("%s: nothing installed: %v %v", goos, removed, err)
		}
		if len(f.lines()) != 0 {
			t.Errorf("%s: ran %v with nothing installed", goos, f.lines())
		}
		if err := m.Install(spec); err != nil {
			t.Fatal(err)
		}
		f.taskExists = true
		f.calls = nil
		// a service that is not loaded is not an error
		f.fail = map[string]string{"linux": "systemctl --user disable", "darwin": "launchctl bootout", "windows": "schtasks /End"}[goos]
		removed, err = m.Uninstall()
		if !removed || err != nil {
			t.Errorf("%s: uninstall: %v %v", goos, removed, err)
		}
		if m.File() != "" {
			if _, err := os.Stat(m.File()); err == nil {
				t.Errorf("%s: file still there", goos)
			}
		} else {
			if !strings.Contains(strings.Join(f.lines(), "\n"), "schtasks /Delete /TN jaira-web /F") {
				t.Errorf("windows: task not deleted: %v", f.lines())
			}
			if _, err := os.Stat(m.taskFile()); err == nil {
				t.Errorf("windows: task XML still there")
			}
		}
	}
}

func TestRestart(t *testing.T) {
	for goos, want := range map[string][]string{
		"linux":   {"systemctl --user try-restart jaira-web.service"},
		"darwin":  {"launchctl kickstart -k gui/501/dev.jaira.web"},
		"windows": {"schtasks /End /TN jaira-web", "schtasks /Run /TN jaira-web"},
	} {
		f := &fake{}
		m := mgr(t, goos, f)
		if err := m.Install(spec); err != nil {
			t.Fatal(err)
		}
		f.taskExists = true
		f.calls = nil
		if err := m.Restart(); err != nil || !reflect.DeepEqual(f.lines(), want) {
			t.Errorf("%s: %v %q; want %q", goos, err, f.lines(), want)
		}
		f.fail = "systemctl --user try-restart"
		f.calls = nil
		if goos == "linux" {
			if err := m.Restart(); err == nil {
				t.Errorf("linux: a failed restart returned nil")
			}
		}
	}
}
