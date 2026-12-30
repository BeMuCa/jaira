package inbox

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// desk is x with answering turned on; ended are the sessions that run no more.
func desk(t *testing.T, x *Box, ended ...string) *Answering {
	t.Helper()
	a := deskOff(x, ended...)
	if err := a.Turn(true); err != nil {
		t.Fatal(err)
	}
	return a
}

func deskOff(x *Box, ended ...string) *Answering {
	return &Answering{Box: x, Project: "/repo", Running: func(s string) (bool, bool) { return !slices.Contains(ended, s), true }}
}

func tell(t *testing.T, x *Box, to string, ask Ask, text string) string {
	t.Helper()
	sent, err := x.Send(Mail{To: to, Ask: ask, Text: text, About: "master", Lang: "ru"})
	if err != nil {
		t.Fatal(err)
	}
	return sent.Key
}

// next is one round of the cockpit in a session, long enough after the last one.
func next(t *testing.T, b *board, a *Answering, session string) []string {
	t.Helper()
	b.now = b.now.Add(lookGap)
	if err := a.Look(); err != nil {
		t.Fatal(err)
	}
	keys, err := a.Take(session, false)
	if err != nil {
		t.Fatal(err)
	}
	return keys
}

func TestAnsweringIsOffUntilItIsTurnedOnForAProject(t *testing.T) {
	b, ada, grace := memPair(t)
	a := deskOff(grace)
	old := tell(t, ada, "grace", AskQuestion, "Что с X?")
	if on, err := a.IsOn(); on || err != nil {
		t.Fatalf("on %v, %v before anybody turned it on", on, err)
	}
	if err := a.Look(); err != nil || b.hub.looks != 0 {
		t.Errorf("asked the remote %d times while off (%v)", b.hub.looks, err)
	}
	receive(t, grace)
	if keys, err := a.Take("s1", false); !errors.Is(err, ErrOff) || keys != nil {
		t.Errorf("handed %v, %v while off", keys, err)
	}
	if _, err := a.Handed(old); !errors.Is(err, ErrOff) {
		t.Errorf("open: %v while off", err)
	}
	if _, _, err := a.Reply(old, "yes"); !errors.Is(err, ErrOff) {
		t.Errorf("reply: %v while off", err)
	}
	if err := a.Turn(true); err != nil {
		t.Fatal(err)
	}
	other := deskOff(grace)
	other.Project = "/other"
	if on, _ := other.IsOn(); on {
		t.Error("it is on for another project too")
	}
	if got := next(t, b, a, "s1"); len(got) != 0 {
		t.Errorf("handed %v, which came before it was turned on", got)
	}
	key := tell(t, ada, "grace", AskQuestion, "Что с Y?")
	if got := next(t, b, a, "s1"); !slices.Equal(got, []string{key}) {
		t.Errorf("handed %v, want %s", got, key)
	}
	if err := a.Turn(false); err != nil {
		t.Fatal(err)
	}
	if _, _, err := a.Reply(key, "yes"); !errors.Is(err, ErrOff) {
		t.Errorf("reply: %v after it was turned off", err)
	}
	if err := a.Turn(true); err != nil {
		t.Fatal(err)
	}
	if got, err := a.Take("s1", true); err != nil || len(got) != 0 {
		t.Errorf("handed %v, %v after off and on: what is there then stays the person's", got, err)
	}
}

func TestAQuestionGoesToOneSessionAndItsAnswerBackToTheAsker(t *testing.T) {
	b, ada, grace := memPair(t)
	at, back := desk(t, grace), desk(t, ada)
	key := tell(t, ada, "grace", AskQuestion, "Готов ли AHVD53?")
	b.now = b.now.Add(lookGap)
	if err := at.Look(); err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	var got []string
	var wg sync.WaitGroup
	for i := range 6 {
		wg.Go(func() {
			keys, err := at.Take(fmt.Sprint("s", i), false)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				t.Error(err)
			}
			got = append(got, keys...)
		})
	}
	wg.Wait()
	if !slices.Equal(got, []string{key}) {
		t.Fatalf("six sessions were handed %v, want %s once", got, key)
	}
	q, err := at.Handed(key)
	if err != nil || q.Text != "Готов ли AHVD53?" || q.From != "ada" || q.Lang != "ru" {
		t.Fatalf("opened %+v, %v", q, err)
	}
	if _, _, err := at.Reply(key, "Да, готов"); !errors.Is(err, ErrNotEnglish) {
		t.Errorf("a reply in Russian: %v", err)
	}
	if _, _, err := at.Reply(key, "Yes, AHVD53 is in signoff."); err != nil {
		t.Fatal(err)
	}
	if _, _, err := at.Reply(key, "Yes, it is."); !errors.Is(err, ErrReplied) {
		t.Errorf("a second reply: %v", err)
	}
	answer := next(t, b, back, "a1")
	if len(answer) != 1 {
		t.Fatalf("the asker's teamlead was handed %v, want the answer", answer)
	}
	m, err := back.Handed(answer[0])
	if err != nil || m.Ask != AskAnswer || m.Re != key || m.From != "grace" || m.Lang != "en" ||
		m.Text != "(written by grace's agent) Yes, AHVD53 is in signoff." {
		t.Errorf("answer %+v, %v", m, err)
	}
	// The end of it: an answer has none.
	if _, _, err := back.Reply(answer[0], "Thanks, and the next one?"); !errors.Is(err, ErrNoReply) {
		t.Errorf("a reply to an answer: %v", err)
	}
	if got := next(t, b, at, "s1"); len(got) != 0 {
		t.Errorf("handed %v once more", got)
	}
}

func TestOnlyQuestionsAndAnswersOfOthersAreHandedOver(t *testing.T) {
	b, ada, grace := memPair(t)
	a := desk(t, grace)
	tell(t, ada, "grace", AskInfo, "I merged it")
	tell(t, ada, "grace", AskRequest, "please delete the branch")
	tell(t, grace, "grace", AskQuestion, "did I forget something?")
	seen := tell(t, ada, "grace", AskQuestion, "and this?")
	b.now = b.now.Add(lookGap)
	if err := a.Look(); err != nil {
		t.Fatal(err)
	}
	if err := Ack(grace.Dir, seen); err != nil {
		t.Fatal(err)
	}
	if got := next(t, b, a, "s1"); len(got) != 0 {
		t.Errorf("handed %v, want nothing", got)
	}
	for _, key := range []string{seen, "msg:0", ""} {
		if _, err := a.Handed(key); !errors.Is(err, ErrNotHanded) {
			t.Errorf("open %q: %v", key, err)
		}
		if _, _, err := a.Reply(key, "yes"); !errors.Is(err, ErrNotHanded) {
			t.Errorf("reply to %q: %v", key, err)
		}
	}
}

func TestAMessageWaitsForATeamleadAndComesOnce(t *testing.T) {
	b, ada, grace := memPair(t)
	a := desk(t, grace)
	key := tell(t, ada, "grace", AskQuestion, "is it done?")
	b.now = b.now.Add(9 * 24 * time.Hour) // nobody there
	if got := next(t, b, a, "s1"); !slices.Equal(got, []string{key}) {
		t.Fatalf("the first teamlead after that was handed %v", got)
	}
	is := func(what string, a *Answering, session string, isFresh, want bool) {
		t.Helper()
		got, err := a.Take(session, isFresh)
		if err != nil || slices.Contains(got, key) != want {
			t.Errorf("%s: handed %v, %v", what, got, err)
		}
	}
	is("another session while the first runs", a, "s2", true, false)
	is("the first again", a, "s1", false, false)
	is("the first, started again before it read it", a, "s1", true, true)
	is("another, the first ended before it read it", deskOff(grace, "s1"), "s2", false, true)
	is("that one, it never heard of it", a, "s2", true, true)
	if err := a.Shown(key); err != nil {
		t.Fatal(err)
	}
	is("the same, started again after it read it", a, "s2", true, false)
	is("another, that one ended after it read it", deskOff(grace, "s2"), "s4", true, false)
	b.now = b.now.Add(takenFor + time.Hour)
	is("long after", a, "s4", true, false) // this write drops what is over
	is("and after that", a, "s4", true, false)
}

// However eagerly two teamleads ask each other, it ends until a person looks.
func TestTurningItOnInAnotherCloneTakesNothingAway(t *testing.T) {
	b, ada, grace := memPair(t)
	a := desk(t, grace)
	given := tell(t, ada, "grace", AskQuestion, "Готов ли тикет?")
	if got := next(t, b, a, "s1"); !slices.Equal(got, []string{given}) {
		t.Fatalf("handed %v", got)
	}
	waiting := tell(t, ada, "grace", AskQuestion, "А второй?")
	receive(t, grace)

	other := deskOff(grace)
	other.Project = "/clone"
	if err := other.Turn(true); err != nil {
		t.Fatal(err)
	}
	if got, err := other.Take("s2", true); err != nil || len(got) != 0 {
		t.Errorf("the other clone handed %v, %v that was there before", got, err)
	}
	if _, err := a.Handed(given); err != nil {
		t.Errorf("what the first clone's session holds: %v", err)
	}
	if got, err := a.Take("s1", true); err != nil || !slices.Equal(got, []string{given, waiting}) {
		t.Errorf("the first clone handed %v, %v, want both", got, err)
	}
}

func TestTwoTeamleadsCannotGoOnWithoutAPerson(t *testing.T) {
	b, ada, grace := memPair(t)
	sides := []*Answering{desk(t, ada), desk(t, grace)}
	names := []string{"ada", "grace"}
	handed := 0
	talk := func() {
		tell(t, ada, "grace", AskQuestion, "what now?")
		for round := range 60 {
			i := (round + 1) % 2
			for _, key := range next(t, b, sides[i], "s") {
				handed++
				if m, err := sides[i].Handed(key); err != nil {
					t.Fatal(err)
				} else if m.Ask == AskQuestion {
					if _, _, err := sides[i].Reply(key, "this is it"); err != nil {
						t.Fatal(err)
					}
				}
				tell(t, sides[i].Box, names[1-i], AskQuestion, "what now?")
			}
		}
	}
	talk()
	if handed != 2*MaxUnseen {
		t.Errorf("%d messages were handed over, want %d on each side", handed, MaxUnseen)
	}
	st, err := Load(grace.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := MarkRead(grace.Dir, st.Entries...); err != nil {
		t.Fatal(err)
	}
	if got := next(t, b, sides[1], "s"); len(got) == 0 {
		t.Error("nothing is handed over after the person looked")
	}
}

// The sessions of a project ask the remote together, and fetch only for news.
func TestLookingCostsOneQuestionToTheRemote(t *testing.T) {
	b, ada, grace := memPair(t)
	a := desk(t, grace)
	tell(t, ada, "grace", AskQuestion, "is it done?")
	before := b.hub.looks
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			if err := a.Look(); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := b.hub.looks - before; n != 1 {
		t.Errorf("five sessions asked %d times at once, want 1", n)
	}
	b.now = b.now.Add(-time.Hour) // a clock set back
	if err := a.Look(); err != nil || b.hub.looks-before != 2 {
		t.Errorf("asked %d times after the clock was set back (%v), want 2", b.hub.looks-before, err)
	}
}

func TestAReplyCarriesNothingPrivate(t *testing.T) {
	b, ada, grace := memPair(t)
	a := desk(t, grace)
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	name, value := "", ""
	for _, kv := range os.Environ() {
		if n, v, _ := strings.Cut(kv, "="); len(v) >= 12 && !strings.ContainsAny(v, `/\\`) {
			name, value = n, v
		}
	}
	real, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(real, link); err != nil {
		link = real // Windows without the right to make one
	}
	a.Private = []string{"/work/other-project", "/src", link}
	key := tell(t, ada, "grace", AskQuestion, "what do you have there?")
	if got := next(t, b, a, "s1"); len(got) != 1 {
		t.Fatalf("handed %v", got)
	}
	for _, text := range []string{
		"it is in " + filepath.Join(home, "notes.txt"),
		"it is in " + strings.ReplaceAll(home, "/", `\`) + `\notes.txt`,
		"the keys are in " + filepath.Join(grace.Home, "private"),
		"see /work/other-project/README.md",
		"see " + strings.ToUpper("/work/other-project/README.md"),
		`see D:\work\other-project\README.md`,
		`see "D:\\work\\other-project\\README.md"`, "see /work//other-project/x", "see /work/./other-project",
		"see /mnt/d/work/other-project/x", "it is in /src/x", `it is in C:\src`,
		"_see /work/other-project_", "__/work/other-project__", "/work/other-project-", "_/work/other-project_ has it",
		"see /d/src/x", "see /mnt/d/src/x", "cc -I/src/x", "see //wsl$/debian/src/x",
		"see " + filepath.Join(real, "README.md"),
		"the key is in ~/.ssh/id_work",
		`it is "~/x"`, `~\notes.txt`, "~ada/notes.txt",
		"see _~/.ssh/id_work_", "__~/clients/acme__", "~~~/clients/acme~~", "-I~/clients/acme", "file://~/clients/acme",
		"$HOME/notes.txt", "${HOME}/notes.txt", "$env:USERPROFILE/notes.txt", `%userprofile%\notes.txt`, "$JAIRA_HOME/private", `$env:HOMEPATH\x`,
	} {
		if _, _, err := a.Reply(key, text); !errors.Is(err, ErrPrivate) {
			t.Errorf("%q: %v", text, err)
		}
	}
	if value != "" {
		if _, _, err := a.Reply(key, "it is "+value); !errors.Is(err, ErrPrivate) {
			t.Errorf("the value of %s: %v", name, err)
		}
	}
	if _, _, err := a.Reply(key, "the password is hunter2hunter2"); !errors.Is(err, ErrSecret) {
		t.Errorf("a password: %v", err)
	}
	if _, _, err := a.Reply(key, "core/inbox/answering.go has it, the route is /api/v1/users, about ~5/10 done, /srcs/x, /work/other-projects, /work/other-project-two, HEAD~2, HEAD~2/x"); err != nil {
		t.Errorf("a path of the repository: %v", err)
	}
}

func TestAReplyCarriesNoPartOfAURLInTheEnvironment(t *testing.T) {
	t.Setenv("JT_DB", "postgres://app:s3cr3t-pw@db/app")
	t.Setenv("JT_ENCODED", "redis://:p%40ssw0rd@cache:6379/0")
	t.Setenv("JT_TOKEN", "https://ghp_Ab12Cd34@github.com/x/y")
	t.Setenv("JT_LIST", "amqp://guest:guest@h1,amqp://worker-7f3:correcthorsebattery@h2")
	t.Setenv("JT_AT", "mysql://postgres:p@ss9word@db/postgres")
	odd := []string{"abcd,EF12gh", "abcd'EF12gh", `abcd"EF12gh`, "abcd EF12gh", "abcd/EF12gh", "abcd#EF12gh", "abcd?EF12gh", "#Secr3tPassw0rd", "?Secr3tPassw0rd", "/Secr3tPassw0rd", "2024#Secr3tPassw0rd", "1/Secr3tPassw0rd"}
	for i, pw := range odd {
		t.Setenv(fmt.Sprintf("JT_ODD%d", i), "postgres://app:"+pw+"@db/app")
	}
	t.Setenv("JT_SLASHTOKEN", "https://abc/def123456@host")
	t.Setenv("JT_PATH", "https://registry.example.com:8080/@scope/pkg")
	a := &Answering{Box: &Box{Home: t.TempDir()}}
	for _, secret := range append(odd, "abc/def123456", "s3cr3t-pw", "p%40ssw0rd", "p@ssw0rd", "ghp_Ab12Cd34", "worker-7f3", "correcthorsebattery", "p@ss9word") {
		if got := a.private("It is " + secret); !strings.Contains(got, "URL in the environment variable JT_") {
			t.Errorf("%q: %q", secret, got)
		}
	}
	if got := a.private("The app uses the postgres db at cache; guest and github are fine, so is registry.example.com."); got != "" {
		t.Errorf("ordinary words: %q", got)
	}
}

func TestAnsweringIsOffWhereItsFileIsBroken(t *testing.T) {
	_, _, grace := memPair(t)
	a := desk(t, grace)
	path := filepath.Join(grace.Home, answeringFile)
	if err := os.WriteFile(path, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	if on, err := a.IsOn(); on || err == nil || !strings.Contains(err.Error(), path) {
		t.Errorf("on %v, %v; want an error that names the file", on, err)
	}
}
