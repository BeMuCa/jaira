package refsync_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// goneFile is a sent ticket ada has no file of.
func goneFile(t *testing.T) (ada side, remote, id string) {
	t.Helper()
	ada, _, remote = twoSides(t)
	ada.store.Source = ada.syncer // as every command sets it
	id, f := sentTicket(t, ada, "gone soon")
	if err := os.Remove(f.Path); err != nil {
		t.Fatal(err)
	}
	return ada, remote, id
}

func refText(t *testing.T, remote, id string) []byte {
	t.Helper()
	if run(t, remote, "git", "for-each-ref", gitref.RefName(id)) == "" {
		return nil
	}
	return []byte(remoteOf(t, remote, id))
}

func holds(t *testing.T, path string, want []byte) {
	t.Helper()
	if got, err := os.ReadFile(path); err != nil || !bytes.Equal(got, want) {
		t.Errorf("%s: %v, holds\n%s\nwant\n%s", path, err, got, want)
	}
}

func yes(*ticket.Ticket) error { return nil }

func TestRemoveTakesTheRefThatWasRead(t *testing.T) {
	refused := errors.New("not this one")
	t.Run("removed", func(t *testing.T) {
		ada, remote, id := goneFile(t)
		content, _, err := ada.syncer.Repo.Read(id)
		if err != nil {
			t.Fatal(err)
		}
		kept, err := ada.syncer.Remove(id, yes)
		if err != nil {
			t.Fatal(err)
		}
		if refText(t, remote, id) != nil {
			t.Error("the ref still stands")
		}
		holds(t, kept, content)
	})
	for _, c := range []struct {
		name  string
		is    error
		check func(ada side, id string) func(*ticket.Ticket) error
		first func(ada side, remote, id string)
	}{
		{name: "check refuses", is: refused, check: func(side, string) func(*ticket.Ticket) error {
			return func(*ticket.Ticket) error { return refused }
		}},
		{name: "changed after the fetch", is: gitref.ErrRaceLost, check: func(ada side, id string) func(*ticket.Ticket) error {
			return func(*ticket.Ticket) error { moveRef(t, ada, id); return nil }
		}},
		{name: "push denied", is: gitref.ErrDenied, first: func(_ side, remote, _ string) {
			hook := filepath.Join(remote, "hooks", "pre-receive")
			if err := os.WriteFile(hook, []byte("#!/bin/sh\necho 'not allowed to push' >&2\nexit 1\n"), 0o755); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "offline", first: func(ada side, remote, _ string) {
			run(t, ada.dir, "git", "remote", "set-url", "origin", remote+"-gone")
		}},
		{name: "ref gone", is: ticket.ErrNotFound, first: func(_ side, remote, id string) {
			run(t, remote, "git", "update-ref", "-d", gitref.RefName(id))
		}},
		{name: "another ticket on the ref", first: func(ada side, _, id string) {
			content, sha, err := ada.syncer.Repo.Read(id)
			if err != nil {
				t.Fatal(err)
			}
			other := bytes.Replace(content, []byte("id: "+id), []byte("id: 01ARZ3NDEKTSV4RRFFQ69G5FAV"), 1)
			if _, err := ada.syncer.Repo.Write(id, other, sha); err != nil {
				t.Fatal(err)
			}
		}},
		{name: "copy not writable", first: func(ada side, _, _ string) {
			dir := filepath.Join(ada.store.StateDir(), "replaced")
			if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(dir, nil, 0o644); err != nil {
				t.Fatal(err)
			}
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			ada, remote, id := goneFile(t)
			if c.first != nil {
				c.first(ada, remote, id)
			}
			check := yes
			if c.check != nil {
				check = c.check(ada, id)
			}
			before := refText(t, remote, id)
			if c.name == "changed after the fetch" {
				before = bytes.Replace(before, []byte("status: backlog"), []byte("status: todo"), 1)
			}
			_, err := ada.syncer.Remove(id, check)
			if err == nil || c.is != nil && !errors.Is(err, c.is) {
				t.Errorf("Remove = %v, want %v", err, c.is)
			}
			if now := refText(t, remote, id); !bytes.Equal(now, before) {
				t.Errorf("the ref changed:\n%s", now)
			}
		})
	}
	t.Run("current file", func(t *testing.T) {
		ada, _, remote := twoSides(t)
		id, _ := sentTicket(t, ada, "current")
		if _, err := ada.syncer.Remove(id, yes); !errors.Is(err, refsync.ErrHasFile) || refText(t, remote, id) == nil {
			t.Errorf("Remove = %v", err)
		}
	})
	t.Run("queued write", func(t *testing.T) {
		ada, _, remote := twoSides(t)
		id, _ := sentTicket(t, ada, "queued")
		if _, err := ada.store.Mutate(id, func(*ticket.Ticket) error { return nil }); err != nil {
			t.Fatal(err)
		}
		if _, err := ada.syncer.Remove(id, yes); !errors.Is(err, refsync.ErrUnsent) || refText(t, remote, id) == nil {
			t.Errorf("Remove = %v", err)
		}
	})
}

// DropCopy asks git about the copy before it removes it; a line written
// meanwhile keeps the copy, for the caller to move back.
func TestDropCopyKeepsACopyWrittenMeanwhile(t *testing.T) {
	ada, _, id := goneFile(t)
	if _, err := ada.syncer.Rewrite(id, func(*ticket.Ticket) error { return nil }); err != nil {
		t.Fatal(err)
	}
	dst, err := ada.store.Archive(id)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("COPY", dst)
	// Once, at the question whether the ref had these bytes.
	wrapGit(t, `#!/bin/sh
case "$*" in *'rev-list --objects'*) [ -e "$H/done" ] || { : >"$H/done"; echo 'late line' >>"$COPY"; };; esac
exec "$REAL" "$@"
`)
	dropped, err := ada.syncer.DropCopy(id, dst)
	if dropped || err != nil {
		t.Errorf("DropCopy = %v, %v", dropped, err)
	}
	if got, err := os.ReadFile(dst); err != nil || !strings.HasSuffix(string(got), "late line\n") {
		t.Errorf("copy: %v\n%s", err, got)
	}
}
