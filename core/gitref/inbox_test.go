package gitref_test

import (
	"bytes"
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
)

// A message written into one clone's inbox ref reaches another clone on its
// next fetch, with nothing shared but the remote.
func TestAnInboxMessageArrivesInTheOtherClone(t *testing.T) {
	ada, grace := twoClones(t)
	if _, err := ada.WriteInbox("grace", "ada", []byte("one\n"), ""); err != nil {
		t.Fatal(err)
	}
	if err := grace.Fetch(); err != nil {
		t.Fatal(err)
	}
	got, _, err := grace.ReadInbox("grace", "ada")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, []byte("one\n")) {
		t.Errorf("grace reads %q, want the message ada wrote", got)
	}
}

// Two writers that read the same inbox both append; the one that pushed second
// is refused, so the caller re-reads and appends again instead of overwriting.
func TestAStaleInboxWriteLoses(t *testing.T) {
	ada, grace := twoClones(t)
	first, err := ada.WriteInbox("grace", "ada", []byte("one\n"), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ada.WriteInbox("grace", "ada", []byte("one\ntwo\n"), first); err != nil {
		t.Fatal(err)
	}
	if err := grace.Fetch(); err != nil {
		t.Fatal(err)
	}
	if _, err := grace.WriteInbox("grace", "ada", []byte("one\nthree\n"), first); !errors.Is(err, gitref.ErrRaceLost) {
		t.Errorf("stale write: %v, want ErrRaceLost", err)
	}
}

// An inbox nobody has written to says so, as a missing ticket does.
func TestAnInboxNobodyWroteToHasNoRef(t *testing.T) {
	ada, _ := twoClones(t)
	if _, _, err := ada.ReadInbox("nobody", "ada"); !errors.Is(err, gitref.ErrNoRef) {
		t.Errorf("read of an empty inbox: %v, want ErrNoRef", err)
	}
}

// Two senders write to one recipient on two refs, so neither waits on the
// other, and a clone lists both senders and reads each one's messages.
func TestTwoSendersWriteToOneRecipientOnTwoRefs(t *testing.T) {
	ada, grace := twoClones(t)
	if _, err := ada.WriteInbox("grace", "ada", []byte("from ada\n"), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := grace.WriteInbox("grace", "carol", []byte("from carol\n"), ""); err != nil {
		t.Fatal(err)
	}
	if err := ada.Fetch(); err != nil {
		t.Fatal(err)
	}
	pairs, err := ada.ListInboxPairs()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(pairs, []string{"grace/ada", "grace/carol"}) {
		t.Fatalf("inbox pairs: %v, want [grace/ada grace/carol]", pairs)
	}
	if got, _, err := ada.ReadInbox("grace", "ada"); err != nil || !bytes.Equal(got, []byte("from ada\n")) {
		t.Errorf("read from ada: %q, %v", got, err)
	}
	if got, _, err := ada.ReadInbox("grace", "carol"); err != nil || !bytes.Equal(got, []byte("from carol\n")) {
		t.Errorf("read from carol: %q, %v", got, err)
	}
}

// The ref carries no history: what a write leaves out is in no commit of it, and
// an empty inbox has no ref at all, here, on the remote and in another clone.
func TestAnInboxRefKeepsNoHistory(t *testing.T) {
	ada, grace := twoClones(t)
	first, err := ada.WriteInbox("grace", "ada", []byte("one\n"), "")
	if err != nil {
		t.Fatal(err)
	}
	second, err := ada.WriteInbox("grace", "ada", []byte("two\n"), first)
	if err != nil {
		t.Fatal(err)
	}
	if ada.Rev(second+"^") != "" {
		t.Error("the second write has a parent")
	}
	if err := grace.Fetch(); err != nil {
		t.Fatalf("fetch of a ref that was replaced: %v", err)
	}
	if got, _, err := grace.ReadInbox("grace", "ada"); err != nil || string(got) != "two\n" {
		t.Errorf("grace reads %q, %v", got, err)
	}
	if _, err := grace.WriteInbox("grace", "ada", nil, first); !errors.Is(err, gitref.ErrRaceLost) {
		t.Errorf("a stale delete: %v, want ErrRaceLost", err)
	}
	if _, err := grace.WriteInbox("grace", "ada", nil, second); err != nil {
		t.Fatal(err)
	}
	if err := ada.Fetch(); err != nil {
		t.Fatal(err)
	}
	for who, r := range map[string]*gitref.Repo{"ada": ada, "grace": grace} {
		if _, _, err := r.ReadInbox("grace", "ada"); !errors.Is(err, gitref.ErrNoRef) {
			t.Errorf("%s still reads the empty inbox: %v", who, err)
		}
	}
}

// Every clone of one repository names it the same, whatever URL it uses, and no
// password gets into the name.
func TestTheBoardIsNamedTheSameByEveryURL(t *testing.T) {
	ada, _ := twoClones(t)
	for url, want := range map[string]string{
		"https://github.com/BeMuCa/jaira.git":        "github.com/BeMuCa/jaira",
		"https://me:secret@GitHub.com/BeMuCa/jaira/": "github.com/BeMuCa/jaira",
		"git@github.com:BeMuCa/jaira.git":            "github.com/BeMuCa/jaira",
		"ssh://git@github.com/BeMuCa/jaira":          "github.com/BeMuCa/jaira",
	} {
		if _, err := exec.Command("git", "-C", ada.Dir, "remote", "set-url", ada.RemoteName(), url).CombinedOutput(); err != nil {
			t.Fatal(err)
		}
		if got := ada.Board(); got != want {
			t.Errorf("%s: %q, want %q", url, got, want)
		}
	}
}

// The board and a command fetch in one clone at the same time. Neither fails for
// it.
func TestFetchesAtOnceInOneCloneAllSucceed(t *testing.T) {
	ada, grace := twoClones(t)
	lease := ""
	for i := range 4 {
		sha, err := ada.WriteInbox("grace", "ada", []byte(strings.Repeat("x\n", i+1)), lease)
		if err != nil {
			t.Fatal(err)
		}
		lease = sha
		errs := make(chan error)
		for range 4 {
			go func() { errs <- grace.Fetch() }()
		}
		for range 4 {
			if err := <-errs; err != nil {
				t.Errorf("round %d: %v", i, err)
			}
		}
	}
}
