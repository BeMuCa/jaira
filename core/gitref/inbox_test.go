package gitref_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
)

// A message written into one clone's inbox ref reaches another clone on its
// next fetch, with nothing shared but the remote.
func TestAnInboxMessageArrivesInTheOtherClone(t *testing.T) {
	ada, grace := twoClones(t)
	if _, err := ada.WriteInbox("grace", []byte("one\n"), ""); err != nil {
		t.Fatal(err)
	}
	if err := grace.Fetch(); err != nil {
		t.Fatal(err)
	}
	got, _, err := grace.ReadInbox("grace")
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
	first, err := ada.WriteInbox("grace", []byte("one\n"), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ada.WriteInbox("grace", []byte("one\ntwo\n"), first); err != nil {
		t.Fatal(err)
	}
	if err := grace.Fetch(); err != nil {
		t.Fatal(err)
	}
	if _, err := grace.WriteInbox("grace", []byte("one\nthree\n"), first); !errors.Is(err, gitref.ErrRaceLost) {
		t.Errorf("stale write: %v, want ErrRaceLost", err)
	}
}

// An inbox nobody has written to says so, as a missing ticket does.
func TestAnInboxNobodyWroteToHasNoRef(t *testing.T) {
	ada, _ := twoClones(t)
	if _, _, err := ada.ReadInbox("nobody"); !errors.Is(err, gitref.ErrNoRef) {
		t.Errorf("read of an empty inbox: %v, want ErrNoRef", err)
	}
}
