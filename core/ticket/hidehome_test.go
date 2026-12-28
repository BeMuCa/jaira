package ticket

import (
	"errors"
	"os"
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
		{posix, "A=/home/ann/x:/home/ann/y", "A=/home/ann/x:/home/ann/y"},
		{posix, "see file:///home/ann/x.html", "see file:///home/ann/x.html"},
		{posix, "ünter: /home/ann/ü ünter:/home/ann/ü", "ünter: ~/ü ünter:/home/ann/ü"},
		{posix + "/", "/home/ann/x", "~/x"},

		{posix, "/home/anna/x", "/home/anna/x"},
		{posix, "/home/annä/x", "/home/annä/x"},
		{posix, "/home/ann-old /home/ann_2 /home/ann.bak /home/ann@corp", "/home/ann-old /home/ann_2 /home/ann.bak /home/ann@corp"},
		{posix, "/home/bob/x", "/home/bob/x"},
		{posix, "/mnt/old/home/ann/x ./home/ann/x ~/home/ann $R/home/ann ${R}/home/ann", "/mnt/old/home/ann/x ./home/ann/x ~/home/ann $R/home/ann ${R}/home/ann"},
		{posix, `{\"p\": \"/home/ann/x\", \"q\": \"/home/ann\"}`, `{\"p\": \"~/x\", \"q\": \"~\"}`},
		{posix, "vscode://file/home/ann/x file://localhost/home/ann/x", "vscode://file/home/ann/x file://localhost/home/ann/x"},
		{posix, "-I/home/ann/inc cat </home/ann/x >>/home/ann/y", "-I/home/ann/inc cat </home/ann/x >>/home/ann/y"},
		{posix, "/home/ann-/x /home/ann_/x a-I/home/ann a//home/ann", "/home/ann-/x /home/ann_/x a-I/home/ann a//home/ann"},
		{posix, "https://example.org/home/ann/x ssh://box/home/ann", "https://example.org/home/ann/x ssh://box/home/ann"},
		{windows, `\\?\C:\Users\ann\x`, `\\?\C:\Users\ann\x`},
		{posix, "/HOME/ANN/x", "/HOME/ANN/x"},
		{posix, `C:\Users\ann\x`, `C:\Users\ann\x`},
		{posix, `\\wsl.localhost\Debian\home\ann\x \\wsl$\Debian\home\ann //wsl.localhost/Debian/home/ann`, `\\wsl.localhost\Debian\home\ann\x \\wsl$\Debian\home\ann //wsl.localhost/Debian/home/ann`},
		{posix, `\\wsl.localhost\Ubuntu\home\anna\x`, `\\wsl.localhost\Ubuntu\home\anna\x`},

		{posix, "file:///home/ann FILE:///home/ann/x", "file:///home/ann FILE:///home/ann/x"},
		{posix, "„/home/ann“ [x](/home/ann/x) (/home/ann) 2>/home/ann/log", "„~“ [x](~/x) (~) 2>/home/ann/log"},
		{posix, "ls /home/ann:/mnt /home/ann, /home/ann; '/home/ann' \"/home/ann\"/x {\"p\": \"/home/ann\",\"q\":1}", "ls ~:/mnt ~, ~; '~' \"~\"/x {\"p\": \"~\",\"q\":1}"},
		{windows, `"C:\Users\ann" x`, `"~" x`},
		{posix, `open('/home/ann/x') ["/home/ann"]`, `open('~/x') ["~"]`},
		{"/root/ann", "/root/ann/x /root/x", "~/x /root/x"},

		{windows, `C:\Users\ann\x`, `~\x`},
		{windows, `c:/users/Ann/x`, `~/x`},
		{windows, `"C:\\Users\\ann\\x"`, `"~\\x"`},
		{windows, "/c/Users/ann/x /mnt/c/Users/ann/x /cygdrive/c/Users/ann", "~/x ~/x ~"},
		{windows, "file:///C:/Users/ann/x", "file:///C:/Users/ann/x"},
		{windows, `C:\Users\anna\x D:\Users\ann\x /d/Users/ann`, `C:\Users\anna\x D:\Users\ann\x /d/Users/ann`},
		{`C:\Users\ann lee`, `C:\Users\ann lee\x`, `~\x`},
		{`C:\Users\a.n+n`, `C:\Users\a.n+n\x C:\Users\abn+n`, `~\x C:\Users\abn+n`},
	} {
		if got := newHome(c.home).inText(c.in); got != c.want {
			t.Errorf("home %s: %q became %q, want %q", c.home, c.in, got, c.want)
		}
	}
	for _, dir := range []string{"", "/", `C:\`, "home/ann", "/root", "/root/", "/ann"} {
		if newHome(dir) != nil {
			t.Errorf("%q counts as a home directory", dir)
		}
	}
}

// What stands for the home directory in a command depends on the quoting around
// it, so review-check takes none, however it is written, and keeps what it had.
func TestReviewCheckRefusesTheHomeDirectory(t *testing.T) {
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
	old := "cat " + filepath.Join(home, "old")
	id := NewID(time.Now())
	path := filepath.Join(s.TicketsDir(), Filename(id, "t"))
	if err := os.WriteFile(path, NewDoc(map[string]string{
		FieldID: id, FieldTitle: "t", FieldStatus: "backlog", FieldReviewCheck: old,
		"conflict-theirs-review-check": "ls " + home,
	}, nil, "").Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	set := func(check string) error {
		_, err := s.Mutate(id, func(t *Ticket) error { return t.Doc().SetScalar(FieldReviewCheck, check) })
		return err
	}
	x := filepath.Join(home, "x")
	for _, check := range []string{
		"cat " + x, `cat "` + x + `"`, "cat '" + x + "'", "python3 -c \"\nopen('" + x + "')\n\"", "cat <<'EOF'\n" + x + "\nEOF", old + "\ncat " + x,
	} {
		before, _ := os.ReadFile(path)
		if err := set(check); !errors.Is(err, ErrHomeInCheck) {
			t.Errorf("%q: %v, want ErrHomeInCheck", check, err)
		}
		if after, _ := os.ReadFile(path); string(after) != string(before) {
			t.Errorf("%q was refused and still changed the file:\n%s", check, after)
		}
	}
	// The last is what a merge parked beside the field: on the ticket already.
	for _, check := range []string{old + "\ncat ~/x", `cat "$HOME/a b"`, home + "a/x", "ls " + home} {
		if err := set(check); err != nil {
			t.Errorf("%q: %v", check, err)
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

// Text changed in silence is worse than a path left standing: what only might be
// the home directory stays, a URL's host and a path behind a variable included.
func TestWhatMayBeSomethingElseIsLeftAlone(t *testing.T) {
	for _, c := range []struct{ home, in string }{
		{"/home/ann", "http://home/ann/x"}, {"/home/ann", "curl -xhttp://home/ann/x"}, {"/home/ann", `\nhttp://home/ann/x`},
		{"/home/ann", "https://web.archive.org/web/2020/http://home/ann/x"}, {"/home/ann", "profile://home/ann/x"},
		{"/home/ann", "profile:///home/ann/x"}, {"/home/ann", "http://file/home/ann/x"}, {"/home/ann", "https://[::1]/home/ann/x"},
		{"/home/ann", "http://wsl.localhost/Ubuntu/home/ann/x"}, {"/home/ann", "PATH=/usr/bin://home/ann/bin"}, {"/home/ann", "//home/ann/x"},
		{"/home/ann", `"$ROOT"/home/ann/x`}, {"/home/ann", "'a b'/home/ann/x"}, {"/home/ann", "`pwd`/home/ann/x"}, {"/home/ann", "$(pwd)/home/ann"},
		{"/home/ann", "<root>/home/ann/x"}, {"/home/ann", "*/home/ann/x"}, {"/home/ann", "a%/home/ann/x"}, {"/home/ann", "x?/home/ann/x"},
		{"/home/ann", "/home/ann$SUFFIX/x"}, {"/home/ann", "/home/ann${N}"}, {"/home/ann", "/home/ann{a,b}"}, {"/home/ann", "/home/ann*"},
		{"/home/ann", "/home/ann%20lee/x"}, {"/home/ann", `/home/ann\ lee/x`}, {"/home/ann", "/home/ann?x"}, {"/home/ann", "/home/ann+x"},
		{"/home/ann", `/home/ann"$N"/x`}, {"/home/ann", `"/home/ann"2/x`}, {"/home/ann", "/home/ann`date`/x"}, {"/home/ann", "/home/ann<n>/x"},
		{"/home/ann", `/home/ann\_2/x`}, {"/home/ann", "/home/ann-<n>/x"}, {"/home/ann", "/home/ann,old"}, {"/home/ann", "/home/ann)2"},
		{"/home/ann", "**/home/ann/*.go"}, {"/home/ann", "<disk2>/home/ann/x"}, {"/home/ann", "/backup{/etc,/home/ann}/x"},
		{"/home/ann", "/mnt{/home/ann,/etc}"}, {"/home/ann", "(/etc|/home/ann)/x"}, {"/home/ann", "/mnt(/home/ann|/etc)"}, {"/home/ann", "/mnt(/home/ann/x)"}, {"/home/ann", "/mnt[/home/ann/x]"},
		{"/home/ann", `/mnt/my\ /home/ann/x`}, {"/home/ann", `x="a"/home/ann`},
		{"/home/ann", `http:\/\/wsl.localhost\/Ubuntu\/home\/ann\/x`}, {"/home/ann", "x" + strings.Repeat("_", 64) + "/home/ann/x"},
		{"/home/ann", "x " + strings.Repeat(`"`, 64) + "/home/ann/x"}, {"/home/ann", "@/home/ann/x"}, {"/home/ann", "grep ^/home/ann$"},
		{"/home/ann", "docker run -v /srv:/home/ann/x img"}, {"/home/ann", "scp bob@box:/home/ann/x ."}, {"/home/ann", "https://x.org/?next=/home/ann/x"},
		{"/home/ann", "--x=/home/ann/x"}, {"/home/ann", `A="/home/ann/x"`}, {"/home/ann", "C:/home/ann/x"},
		{`C:\Users\ann`, "http://c/Users/ann/x"}, {`C:\Users\ann`, "abc:/Users/ann"}, {`C:\Users\ann`, `"$R"/c/Users/ann`},
	} {
		if got := newHome(c.home).inText(c.in); got != c.in {
			t.Errorf("home %s: %q became %q", c.home, c.in, got)
		}
	}
}

// A home right below the root is called like hosts, routes and system folders
// (HOME=/app in a container): text that means one of those must not change.
func TestAHomeRightBelowTheRootChangesNoText(t *testing.T) {
	for _, dir := range []string{"/app", "/tmp", "/root", "/ann"} {
		t.Setenv("HOME", dir)
		t.Setenv("USERPROFILE", dir)
		for _, text := range []string{
			"curl http:/" + dir + ":3000/health", "https:/" + dir + "/x", `import x from "` + dir + `/lib/x"`,
			"GET " + dir + "/users", "docker exec web ls " + dir, "see " + dir + "/log", "@" + dir + "/page", "/" + dir + "/share", "/tmp/log", "`" + dir + "`",
		} {
			if got := HideHomeIn(text); got != text {
				t.Errorf("HOME=%s: %q became %q", dir, text, got)
			}
		}
	}
}

// A home directory behind a symlink has two paths, and pwd -P or git print the
// one that is not in $HOME.
func TestASymlinkedHomeIsHiddenUnderBothPaths(t *testing.T) {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ link, target string }{
		{"link", "ann"}, {"ann", "ann-real"}, {"ann-link", "ann"}, {"up/ann", "up"},
	} {
		base := filepath.Join(dir, "from-"+filepath.Base(c.link))
		link, target := filepath.Join(base, c.link), filepath.Join(base, c.target)
		if err := os.MkdirAll(target, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(target, link); err != nil {
			t.Skipf("no symlinks here: %v", err)
		}
		t.Setenv("HOME", link)
		t.Setenv("USERPROFILE", link)
		sep := string(filepath.Separator)
		in := link + sep + "x " + target + sep + "x " + target + "a " + link + "a"
		want := "~" + sep + "x ~" + sep + "x " + target + "a " + link + "a"
		if c.target == "up" { // the link lies in the directory it leads to
			want = "~" + sep + "x ~" + sep + "x " + target + "a ~" + sep + "anna"
		}
		if got := HideHomeIn(in); got != want {
			t.Errorf("%s -> %s: %q became %q, want %q", c.link, c.target, in, got, want)
		}
	}
	gone := filepath.Join(dir, "gone", "ann")
	t.Setenv("HOME", gone)
	t.Setenv("USERPROFILE", gone)
	if got := HideHomeIn(gone); got != "~" {
		t.Errorf("a home that cannot be resolved is not hidden: %q", got)
	}
}
