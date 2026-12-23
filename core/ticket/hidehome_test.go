package ticket

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHideHomeReplacesOnlyAWholePathStart(t *testing.T) {
	const posix, windows = "/home/ann", `C:\Users\ann`
	for _, c := range []struct{ home, in, want string }{
		{posix, "/home/ann", "~"},
		{posix, "/home/ann/a b/x.go:12", "~/a b/x.go:12"},
		{posix, "it is in /home/ann.", "it is in ~."},
		{posix, "`/home/ann/x`, (/home/ann/y) \"/home/ann/z\"", "`~/x`, (~/y) \"~/z\""},
		{posix, "A=/home/ann/x:/home/ann/y", "A=~/x:~/y"},
		{posix, "see file:///home/ann/x.html", "see file://~/x.html"},
		{posix, "ünter:/home/ann/ü", "ünter:~/ü"},
		{posix + "/", "/home/ann/x", "~/x"},

		{posix, "/home/anna/x", "/home/anna/x"},
		{posix, "/home/annä/x", "/home/annä/x"},
		{posix, "/home/ann-old /home/ann_2 /home/ann.bak /home/ann@corp", "/home/ann-old /home/ann_2 /home/ann.bak /home/ann@corp"},
		{posix, "/home/bob/x", "/home/bob/x"},
		{posix, "/mnt/old/home/ann/x ./home/ann/x ~/home/ann $R/home/ann ${R}/home/ann", "/mnt/old/home/ann/x ./home/ann/x ~/home/ann $R/home/ann ${R}/home/ann"},
		{posix, `a\n/home/ann/x //home/ann/x`, `a\n~/x /~/x`},
		{posix, "vscode://file/home/ann/x file://localhost/home/ann/x", "vscode://file~/x file://localhost~/x"},
		{posix, "-I/home/ann/inc _/home/ann/x_ ^/home/ann$ /home/ann- _/home/ann_", "-I~/inc _~/x_ ^~$ ~- _~_"},
		{posix, "/home/ann-/x /home/ann_/x a-I/home/ann a//home/ann", "/home/ann-/x /home/ann_/x a-I/home/ann a//home/ann"},
		{posix, "https://example.org/home/ann/x ssh://box/home/ann", "https://example.org/home/ann/x ssh://box/home/ann"},
		{windows, `\\?\C:\Users\ann\x`, `\\?\~\x`},
		{posix, "/HOME/ANN/x", "/HOME/ANN/x"},
		{posix, `C:\Users\ann\x`, `C:\Users\ann\x`},
		{posix, `\\wsl.localhost\Ubuntu\home\ann\x \\wsl$\Ubuntu\home\ann`, `~\x ~`},
		{posix, `\\wsl.localhost\Ubuntu\home\anna\x`, `\\wsl.localhost\Ubuntu\home\anna\x`},

		{windows, `C:\Users\ann\x`, `~\x`},
		{windows, `c:/users/Ann/x`, `~/x`},
		{windows, `"C:\\Users\\ann\\x"`, `"~\\x"`},
		{windows, "/c/Users/ann/x /mnt/c/Users/ann/x /cygdrive/c/Users/ann", "~/x ~/x ~"},
		{windows, "file:///C:/Users/ann/x", "file:///~/x"},
		{windows, `C:\Users\anna\x D:\Users\ann\x /d/Users/ann`, `C:\Users\anna\x D:\Users\ann\x /d/Users/ann`},
		{`C:\Users\ann lee`, `C:\Users\ann lee\x`, `~\x`},
		{`C:\Users\a.n+n`, `C:\Users\a.n+n\x C:\Users\abn+n`, `~\x C:\Users\abn+n`},
	} {
		if got := newHome(c.home).inText(c.in); got != c.want {
			t.Errorf("home %s: %q became %q, want %q", c.home, c.in, got, c.want)
		}
	}
	for _, dir := range []string{"", "/", `C:\`, "home/ann"} {
		if newHome(dir) != nil {
			t.Errorf("%q counts as a home directory", dir)
		}
	}
}

// Each command is run by a shell before and after: what a person copies out of
// review-check has to name the same path.
func TestACommandInReviewCheckStaysRunnable(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil || os.PathSeparator == '\\' {
		t.Skip("needs a posix bash")
	}
	h := newHome("/home/ann")
	for _, arg := range []string{
		"/home/ann", "/home/ann/x", `"/home/ann/a b"`, `'/home/ann/a b'`, `'/home/ann'`, `"/home/ann"`,
		"--out=/home/ann/x", "/home/ann:/mnt", "/home/ann/x:/mnt", "@/home/ann/x", "/home/ann/{a,b}",
		"{/home/ann/a,/home/ann/b}", `$(echo /home/ann/x)`, "`echo /home/ann/x`", `"$(echo '/home/ann/x')"`,
		`"open('/home/ann/x')"`, `"see /home/ann/x"`, `'see /home/ann/x'`, `a\ /home/ann/x`, `'{"p":"/home/ann/x"}'`,
		"/a,/home/ann/x", "/home/ann,/b", `"don't /home/ann/x"`, `"a \" /home/ann/x"`, `"$(echo "/home/ann/x") /home/ann/y"`,
		`--out='/home/ann/a b'`, `'a'"/home/ann/x"'/home/ann/y'`, `$( (echo '/home/ann/x') )`,
		"/home/ann; echo /home/ann&&echo /home/ann", "file:///home/ann/x",
	} {
		cmd := "echo " + arg
		hidden := h.inCommand(cmd)
		if strings.Contains(hidden, "ann") {
			t.Errorf("%s still names the person: %s", cmd, hidden)
		}
		run := func(line string) string {
			c := exec.Command(bash, "-c", line)
			c.Env = append(os.Environ(), "HOME=/home/ann")
			out, err := c.CombinedOutput()
			if err != nil {
				t.Errorf("%s: %v\n%s", line, err, out)
			}
			return string(out)
		}
		if want, got := run(cmd), run(hidden); got != want {
			t.Errorf("%s became %s, which prints %q, want %q", cmd, hidden, got, want)
		}
	}
	for in, want := range map[string]string{
		"1. cd /home/ann/p && go test ./...": "1. cd ~/p && go test ./...",
		"1) don't skip: cat /home/ann/p":     "1) don't skip: cat ~/p",
	} {
		if got := h.inCommand(in); got != want {
			t.Errorf("%s became %s, want %s", in, got, want)
		}
	}
}

func TestAWriteLeavesWhatWasInTheTicketAlone(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	s, err := At(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Init(); err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(home, "old")
	id := NewID(time.Now())
	path := filepath.Join(s.TicketsDir(), Filename(id, "t"))
	raw := NewDoc(map[string]string{
		FieldID: id, FieldTitle: "t", FieldStatus: "backlog", FieldGoal: "goal " + old, FieldContext: "one " + old + "\ntwo",
	}, map[string][]string{"links": {old}},
		"## Definition of Done\n\n- [ ] read "+old+"\n- [ ] two\n\n## Progress\n- note "+old+"\n").Bytes()
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		t.Fatal(err)
	}

	mine := filepath.Join(home, "new")
	if _, err := s.Mutate(id, func(t *Ticket) error {
		d := t.Doc()
		if err := d.SetScalar(FieldContext, "one "+old+"\ntwo\nthree "+mine); err != nil {
			return err
		}
		if err := d.SetList("links", []string{old, mine}); err != nil {
			return err
		}
		body, err := SetItemState(d.Body(), SectionDoD, 0, StateDone)
		if err != nil {
			return err
		}
		d.SetBody(body)
		// The same line a second time is a new one.
		return AppendNote(d, "see "+mine+"\n- note "+old, time.Now(), "ann")
	}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	d, err := ParseDoc(got)
	if err != nil {
		t.Fatal(err)
	}
	short := func(p string) string { return "~" + strings.TrimPrefix(p, home) }
	if v, _, _ := d.Scalar(FieldGoal); v != "goal "+old {
		t.Errorf("goal was rewritten: %q", v)
	}
	if v, _, _ := d.Scalar(FieldContext); v != "one "+old+"\ntwo\nthree "+short(mine) {
		t.Errorf("context = %q", v)
	}
	if v, _ := d.List("links"); len(v) != 2 || v[0] != old || v[1] != short(mine) {
		t.Errorf("links = %q", v)
	}
	body := d.Body()
	for _, want := range []string{"- [x] read " + old + "\n", "## Progress\n- note " + old + "\n", "see " + short(mine) + "\n- note " + short(old) + "\n"} {
		if !strings.Contains(body, want) {
			t.Errorf("body misses %q:\n%s", want, body)
		}
	}
}
