package refsync_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/ticket"
)

// refPlace is a ticket ada has no current file of: "ref" none at all, "behind"
// an older one holding a hand edit the ref never had, which is returned.
// "hand-named" is that old file under a name a person gave it.
func refPlace(t *testing.T, place string) (ada side, remote, id, path string, old []byte) {
	t.Helper()
	ada, _, remote = twoSides(t)
	id, f := sentTicket(t, ada, "gone soon")
	if place == "ref" {
		if err := os.Remove(f.Path); err != nil {
			t.Fatal(err)
		}
		return ada, remote, id, "", nil
	}
	old = []byte(olderStamp(string(f.Doc().Bytes())) + "my hand edit\n")
	path = f.Path
	if place == "hand-named" {
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		path = filepath.Join(filepath.Dir(path), "gone-soon.md")
	}
	if err := os.WriteFile(path, old, 0o644); err != nil {
		t.Fatal(err)
	}
	return ada, remote, id, path, old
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
	for _, place := range []string{"ref", "behind", "hand-named"} {
		t.Run(place, func(t *testing.T) {
			ada, remote, id, path, old := refPlace(t, place)
			content, _, err := ada.syncer.Repo.Read(id)
			if err != nil {
				t.Fatal(err)
			}
			got, err := ada.syncer.Remove(id, yes)
			if err != nil {
				t.Fatal(err)
			}
			if refText(t, remote, id) != nil {
				t.Error("the ref still stands")
			}
			holds(t, got.Kept, content)
			if path != "" {
				holds(t, got.Old.Kept, old)
				if _, err := os.Stat(path); !os.IsNotExist(err) || !got.Old.Unsent {
					t.Errorf("old file: %v, unsent %v", err, got.Old.Unsent)
				}
			}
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
			t.Run(place+"/"+c.name, func(t *testing.T) {
				ada, remote, id, path, old := refPlace(t, place)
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
				if path != "" {
					holds(t, path, old)
				}
			})
		}
	}
	t.Run("current file", func(t *testing.T) {
		ada, _, remote := twoSides(t)
		id, _ := sentTicket(t, ada, "current")
		if _, err := ada.syncer.Remove(id, yes); !errors.Is(err, refsync.ErrFileCurrent) || refText(t, remote, id) == nil {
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

func TestFileCopyKeepsTheOldFileAside(t *testing.T) {
	for _, place := range []string{"ref", "behind", "hand-named"} {
		for _, c := range []string{"filed", "name taken", "symlinked folder", "became current"} {
			t.Run(place+"/"+c, func(t *testing.T) {
				ada, remote, id, path, old := refPlace(t, place)
				tk, err := ada.syncer.Rewrite(id, func(tk *ticket.Ticket) error {
					return tk.Doc().SetScalar(ticket.FieldContext, "filed")
				})
				if err != nil {
					t.Fatal(err)
				}
				ref := refText(t, remote, id)
				dir := ada.store.ArchiveDir()
				taken := filepath.Join(dir, ticket.Filename(id, tk.Title))
				switch c {
				case "became current":
					// What a pull by another session leaves here.
					if path == "" {
						path = filepath.Join(ada.store.TicketsDir(), ticket.Filename(id, tk.Title))
					}
					old = ref
					if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(path, old, 0o644); err != nil {
						t.Fatal(err)
					}
				case "name taken":
					if err := os.MkdirAll(dir, 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(taken, []byte("another"), 0o644); err != nil {
						t.Fatal(err)
					}
				case "symlinked folder":
					os.Remove(dir)
					if err := os.Symlink(t.TempDir(), dir); err != nil {
						t.Skip(err)
					}
				}
				dst, got, err := ada.syncer.FileCopy(tk, dir)
				if !bytes.Equal(refText(t, remote, id), ref) {
					t.Error("the ref changed")
				}
				if c != "filed" {
					if err == nil {
						t.Fatal("filed all the same")
					}
					if c == "became current" && (!errors.Is(err, refsync.ErrFileCurrent) || dst != "") {
						t.Errorf("FileCopy = %q, %v", dst, err)
					}
					if path != "" {
						holds(t, path, old)
					}
					if c == "name taken" {
						holds(t, taken, []byte("another"))
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				holds(t, dst, ref)
				if path != "" {
					holds(t, got.Kept, old)
					if _, err := os.Stat(path); !os.IsNotExist(err) || !got.Unsent {
						t.Errorf("old file: %v, unsent %v", err, got.Unsent)
					}
				}
			})
		}
	}
}

// A line written into the old file while the push runs is not in the copy, so
// the file stays.
func TestRemoveKeepsAnOldFileWrittenDuringThePush(t *testing.T) {
	ada, remote, id, path, old := refPlace(t, "behind")
	hook := "#!/bin/sh\necho 'late line' >> '" + path + "'\n"
	if err := os.WriteFile(filepath.Join(remote, "hooks", "pre-receive"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	got, err := ada.syncer.Remove(id, yes)
	if err == nil || got == nil || !strings.Contains(err.Error(), "written to meanwhile") || !strings.Contains(err.Error(), path) {
		t.Errorf("Remove = %v", err)
	}
	if refText(t, remote, id) != nil {
		t.Error("the ref still stands")
	}
	holds(t, path, append(old, "late line\n"...))
}

// DropCopy asks git about the copy before it removes it; a line written
// meanwhile keeps the copy, for the caller to move back.
func TestDropCopyKeepsACopyWrittenMeanwhile(t *testing.T) {
	ada, _, id, _, _ := refPlace(t, "ref")
	tk, err := ada.syncer.Rewrite(id, func(*ticket.Ticket) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	dst, _, err := ada.syncer.FileCopy(tk, ada.store.ArchiveDir())
	if err != nil {
		t.Fatal(err)
	}
	real, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	bin := t.TempDir()
	// Once, at the question whether the ref had these bytes.
	shim := "#!/bin/sh\ncase \"$*\" in *'rev-list --objects'*) [ -e '" + bin + "/done' ] || { : > '" + bin + "/done'; echo 'late line' >> '" + dst + "'; };; esac\nexec '" + real + "' \"$@\"\n"
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte(shim), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	dropped, err := ada.syncer.DropCopy(id, dst)
	if dropped || err != nil {
		t.Errorf("DropCopy = %v, %v", dropped, err)
	}
	if got, err := os.ReadFile(dst); err != nil || !strings.HasSuffix(string(got), "late line\n") {
		t.Errorf("copy: %v\n%s", err, got)
	}
}
