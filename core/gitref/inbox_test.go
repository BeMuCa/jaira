package gitref_test

import (
	"bytes"
	"errors"
	"slices"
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
	senders, err := ada.ListInboxSenders("grace")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(senders, []string{"ada", "carol"}) {
		t.Fatalf("senders of grace's inbox: %v, want [ada carol]", senders)
	}
	if got, _, err := ada.ReadInbox("grace", "ada"); err != nil || !bytes.Equal(got, []byte("from ada\n")) {
		t.Errorf("read from ada: %q, %v", got, err)
	}
	if got, _, err := ada.ReadInbox("grace", "carol"); err != nil || !bytes.Equal(got, []byte("from carol\n")) {
		t.Errorf("read from carol: %q, %v", got, err)
	}
}
