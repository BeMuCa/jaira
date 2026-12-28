package lane

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// linked puts a link to a private copy of path in path's place, as a
// colleague's commit could, and returns what must never be copied.
func linked(t *testing.T, path string) {
	t.Helper()
	private := filepath.Join(t.TempDir(), "private")
	if err := os.Rename(path, private); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(private, path); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
}

// writeBoard fills dir with a board of one lane of its own.
func writeBoard(t *testing.T, dir string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"script.md": scriptLane, orderFileName: "script\n", descriptionFileName: "d\n", newTicketsFileName: "script: goal\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// A link in a board or lane that is copied between a repository and the
// catalogue is refused by path, before anything is written: it could put a
// file from outside, somebody's private one, where the copy gets committed.
func TestACopyRefusesALink(t *testing.T) {
	boardParts := []string{"script.md", orderFileName, descriptionFileName, newTicketsFileName, "."}
	// Each route sets its source up, returns the directory of the board or lane
	// it reads, the copy it makes and where that copy would be.
	type route struct {
		parts []string
		setup func(t *testing.T, root string) (src, dst string, copy func() error)
	}
	routes := map[string]route{
		"adopt": {append([]string{"..", filepath.Join("..", "..")}, boardParts...), func(t *testing.T, root string) (string, string, func() error) {
			src := filepath.Join(root, ".jaira", "shared", "bob", "boards", "video")
			writeBoard(t, src)
			return src, filepath.Join(UserBoardsDir(), "video"), func() error { _, _, err := AdoptBoard(src, true); return err }
		}},
		"create --type": {boardParts, func(t *testing.T, root string) (string, string, func() error) {
			src := filepath.Join(UserBoardsDir(), "video")
			writeBoard(t, src)
			return src, boardLanesDir(root, "new"), func() error { _, _, err := CreateBoard(root, "new", "video", "d"); return err }
		}},
		"publish": {boardParts, func(t *testing.T, root string) (string, string, func() error) {
			src, shared := boardLanesDir(root, "video"), filepath.Join(root, ".jaira", "shared")
			writeBoard(t, src)
			return src, filepath.Join(shared, "me", "boards", "video"), func() error { _, err := PublishBoard(root, "video", shared, "me", true); return err }
		}},
		"save to catalogue": {boardParts, func(t *testing.T, root string) (string, string, func() error) {
			src := boardLanesDir(root, "video")
			writeBoard(t, src)
			return src, filepath.Join(UserBoardsDir(), "video"), func() error { _, _, err := SaveToCatalogue(root, "video"); return err }
		}},
		"create --lanes": {[]string{"review.md", "."}, func(t *testing.T, root string) (string, string, func() error) {
			if _, err := Load(root); err != nil {
				t.Fatal(err)
			}
			return ProjectLanesDir(root), boardLanesDir(root, "new"), func() error {
				set, err := Load(root)
				if err != nil {
					return err
				}
				_, err = CreateBoardWithLanes(root, "new", set, []string{"backlog", "review", "done"}, "d")
				return err
			}
		}},
		"lanes adopt": {[]string{"script.md", "."}, func(t *testing.T, root string) (string, string, func() error) {
			src := filepath.Join(root, ".jaira", "shared", "bob")
			writeBoard(t, src)
			dst := filepath.Join(t.TempDir(), "lanes")
			return src, dst, func() error { _, _, err := Adopt(filepath.Join(src, "script.md"), dst, true); return err }
		}},
		"lanes publish": {[]string{"review.md", "."}, func(t *testing.T, root string) (string, string, func() error) {
			if _, err := Load(root); err != nil {
				t.Fatal(err)
			}
			dst := filepath.Join(root, ".jaira", "shared", "me")
			return ProjectLanesDir(root), dst, func() error {
				set, err := Load(root)
				if err != nil {
					return err
				}
				l, _ := set.Get("review")
				_, err = Publish(l, dst, "me", true)
				return err
			}
		}},
		"lanes add": {[]string{"script.md"}, func(t *testing.T, root string) (string, string, func() error) {
			set, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			return UserLanesDir(), filepath.Join(ProjectLanesDir(root), "script.md"), func() error { _, _, _, err := Add(root, set, "script"); return err }
		}},
		"first set-up": {[]string{"script.md"}, func(t *testing.T, root string) (string, string, func() error) {
			offer, err := Load("")
			if err != nil {
				t.Fatal(err)
			}
			return UserLanesDir(), ProjectLanesDir(root), func() error {
				_, _, err := Materialise(root, offer, []string{"backlog", "script"})
				return err
			}
		}},
	}
	for name, r := range routes {
		for _, part := range r.parts {
			t.Run(name+" "+filepath.ToSlash(part), func(t *testing.T) {
				newCatalogueHome(t)
				root := newBoardRoot(t)
				src, dst, copy := r.setup(t, root)
				link := filepath.Join(src, part)
				linked(t, link)
				if err := copy(); err == nil || !strings.Contains(err.Error(), link+" ") {
					t.Errorf("err = %v, want a refusal naming %s", err, link)
				}
				if _, err := os.Lstat(dst); err == nil {
					t.Errorf("%s was written", dst)
				}
			})
		}
	}
}

// The catalogue's newer copy of a lane is pulled into the project the same way.
func TestRefreshDriftRefusesALink(t *testing.T) {
	dir := t.TempDir()
	d := DriftEntry{ID: "script", ProjectPath: filepath.Join(dir, "project.md"), CataloguePath: filepath.Join(dir, "catalogue.md")}
	for _, p := range []string{d.ProjectPath, d.CataloguePath} {
		if err := os.WriteFile(p, []byte(filepath.Base(p)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	linked(t, d.CataloguePath)
	if err := RefreshDrift(d); err == nil || !strings.Contains(err.Error(), d.CataloguePath) {
		t.Errorf("err = %v, want a refusal naming the link", err)
	}
	if b, _ := os.ReadFile(d.ProjectPath); string(b) != "project.md" {
		t.Errorf("the project's copy is now %q", b)
	}
}

// Reading is not copying: a repository whose own board holds a link goes on
// working, and so does a catalogue directory that is a link of its owner's.
func TestALinkIsStillReadInPlace(t *testing.T) {
	home := newCatalogueHome(t)
	root := newBoardRoot(t)
	if _, err := Load(root); err != nil {
		t.Fatal(err)
	}
	linked(t, filepath.Join(ProjectLanesDir(root), "review.md"))
	linked(t, filepath.Join(home, "lanes"))
	set, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := set.Get("review"); !ok {
		t.Error("the linked lane of the project's own board is gone")
	}
	if _, _, _, err := Add(root, set, "script"); err != nil {
		t.Errorf("a lane from a catalogue directory that is a link: %v", err)
	}
}

// Where a board is written counts as well: a directory of it that is a link
// would have the files behind it copied into the repository, or replaced.
func TestABoardIsNotWrittenThroughALink(t *testing.T) {
	for name, c := range map[string]struct {
		link  string // below .jaira, holding file
		file  string
		write func(root string) error
	}{
		"create, the lanes": {"boards/video/lanes", "private.txt", func(root string) error {
			_, _, err := CreateBoard(root, "video", DefaultBoardType, "d")
			return err
		}},
		"create, the board": {"boards/video", "lanes/private.txt", func(root string) error {
			_, _, err := CreateBoard(root, "video", DefaultBoardType, "d")
			return err
		}},
		"publish over": {"shared/ada/boards", "default/private.txt", func(root string) error {
			_, err := PublishBoard(root, "default", filepath.Join(root, ".jaira", "shared"), "ada", true)
			return err
		}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Setenv("JAIRA_HOME", t.TempDir())
			root := t.TempDir()
			writeBoard(t, ProjectLanesDir(root))
			link := filepath.Join(root, ".jaira", filepath.FromSlash(c.link))
			file := filepath.Join(link, filepath.FromSlash(c.file))
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(file, []byte("private"), 0o644); err != nil {
				t.Fatal(err)
			}
			linked(t, link)
			if err := c.write(root); err == nil || !strings.Contains(err.Error(), link) {
				t.Errorf("not refused by path: %v", err)
			}
			if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
				t.Errorf("the link was replaced: %v", err)
			}
			if b, err := os.ReadFile(file); err != nil || string(b) != "private" {
				t.Errorf("the file behind the link is gone: %v", err)
			}
		})
	}
}

// A directory named .jaira further down does not end the check, and the
// catalogue may be a link however its path is written.
func TestTheLinkCheckGoesUpToTheRepositorysOwnJaira(t *testing.T) {
	t.Setenv("JAIRA_HOME", t.TempDir())
	root := t.TempDir()
	src := filepath.Join(root, ".jaira", "shared", ".jaira", "boards", "video")
	writeBoard(t, src)
	link := filepath.Join(root, ".jaira", "shared", ".jaira")
	linked(t, link)
	if _, _, err := AdoptBoard(src, false); err == nil || !strings.Contains(err.Error(), link) {
		t.Errorf("a board behind a linked .jaira: %v", err)
	}
	if _, _, err := Adopt(filepath.Join(src, "script.md"), t.TempDir(), false); err == nil || !strings.Contains(err.Error(), link) {
		t.Errorf("a lane behind a linked .jaira: %v", err)
	}

	cat := filepath.Join(t.TempDir(), ".jaira", "lanes")
	writeBoard(t, cat)
	linked(t, cat)
	t.Setenv("JAIRA_LANES_DIR", cat+string(filepath.Separator))
	if err := noLinks(filepath.Join(cat, "script.md")); err != nil {
		t.Errorf("the owner's own linked catalogue: %v", err)
	}
}

// A single lane is not written through a link either, whether the link is the
// file or a directory above it, there or dangling, and even when it replaces.
func TestALaneIsNotWrittenThroughALink(t *testing.T) {
	src := func(t *testing.T) *Lane {
		p := filepath.Join(t.TempDir(), "script.md")
		if err := os.WriteFile(p, []byte(scriptLane), 0o644); err != nil {
			t.Fatal(err)
		}
		return &Lane{ID: "script", Source: p}
	}
	routes := map[string]func(t *testing.T, root, dst string) error{
		"add, publish": func(t *testing.T, root, dst string) error {
			_, err := copyLane(src(t), filepath.Dir(dst), "", true)
			return err
		},
		"adopt": func(t *testing.T, root, dst string) error {
			_, _, err := Adopt(src(t).Source, filepath.Dir(dst), true)
			return err
		},
		"refresh": func(t *testing.T, root, dst string) error {
			return RefreshDrift(DriftEntry{ID: "script", ProjectPath: dst, CataloguePath: src(t).Source})
		},
		"first set-up": func(t *testing.T, root, dst string) error {
			l := src(t)
			_, _, err := Materialise(root, &Set{Lanes: []*Lane{l}, byID: map[string]*Lane{"script": l}}, []string{"script"})
			return err
		},
	}
	for name, write := range routes {
		for _, link := range []string{"script.md", "."} {
			for _, dangling := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%s dangling %v", name, link, dangling), func(t *testing.T) {
					t.Setenv("JAIRA_HOME", t.TempDir())
					root := t.TempDir()
					dst := filepath.Join(ProjectLanesDir(root), "script.md")
					if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(dst, []byte("private"), 0o644); err != nil {
						t.Fatal(err)
					}
					at := filepath.Join(filepath.Dir(dst), link)
					linked(t, at)
					private, err := os.Readlink(at)
					if err != nil {
						t.Fatal(err)
					}
					if dangling {
						if err := os.RemoveAll(private); err != nil {
							t.Fatal(err)
						}
					}
					if err := write(t, root, dst); err == nil || !strings.Contains(err.Error(), at+" is a link") {
						t.Errorf("not refused by path: %v", err)
					}
					if dangling {
						if _, err := os.Lstat(private); !os.IsNotExist(err) {
							t.Errorf("something was written behind the link: %v", err)
						}
					} else if b, err := os.ReadFile(dst); err != nil || string(b) != "private" {
						t.Errorf("the file behind the link changed: %q %v", b, err)
					}
				})
			}
		}
	}
}
