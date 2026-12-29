package lane

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// ownLanes lists the ids of the lanes that did not come out of the binary.
func ownLanes(lanes []*Lane) (ids []string) {
	for _, l := range lanes {
		if !l.Builtin {
			ids = append(ids, l.ID)
		}
	}
	slices.Sort(ids)
	return ids
}

func laneText(id string) string { return "---\nid: " + id + "\nname: " + id + "\n---\nprompt\n" }

// The folder name is not a pattern: neither reading may reach into a neighbour
// the name matches, nor miss the folder's own files.
func TestLanesAreReadFromTheirOwnFolderWhateverItsNameIs(t *testing.T) {
	for _, tc := range []struct{ name, neighbour string }{{"x[1]", "x1"}, {"x[1]", "unmatched"}, {"x*", "xa"}, {"x?", "xa"}} {
		t.Run(tc.name, func(t *testing.T) {
			if runtime.GOOS == "windows" && tc.name != "x[1]" {
				t.Skip("no * or ? in a Windows file name")
			}
			parent := t.TempDir()
			for folder, id := range map[string]string{tc.name: "mine", tc.neighbour: "theirs"} {
				state := filepath.Join(parent, folder, ticket.DirName)
				writeLane(t, ProjectLanesDir(filepath.Join(parent, folder)), id+".md", laneText(id))
				writeLane(t, boardLanesDir(filepath.Join(parent, folder), "side"), id+".md", laneText(id))
				writeLane(t, filepath.Join(state, ticket.SharedSubdir, "ada"), id+".md", laneText(id))
				writeLane(t, filepath.Join(parent, folder, "lanes"), id+".md", laneText(id))
			}
			root := filepath.Join(parent, tc.name)
			order := writeLane(t, ProjectLanesDir(root), orderFileName, "mine\n")
			t.Setenv("JAIRA_HOME", root)
			t.Setenv("JAIRA_LANES_DIR", "")
			want := []string{"mine"}

			if !ProjectLanesActive(root) {
				t.Error("ProjectLanesActive = false for a board with a lane file")
			}
			for board, load := range map[string]func() (*Set, error){
				"today": func() (*Set, error) { return Load(root) },
				"named": func() (*Set, error) { return LoadBoard(root, "side") },
				"offer": func() (*Set, error) { return Load("") },
			} {
				set, err := load()
				if err != nil {
					t.Fatalf("%s: %v", board, err)
				}
				if got := ownLanes(set.Lanes); !slices.Equal(got, want) {
					t.Errorf("%s: lanes %q, want %q", board, got, want)
				}
			}
			shared, warnings, err := Shared(root)
			if err != nil || len(warnings) > 0 || len(shared) != 1 || shared[0].Lane.ID != "mine" {
				t.Errorf("Shared = %+v, %q, %v", shared, warnings, err)
			}
			offered, err := Installable(&Set{})
			if err != nil {
				t.Fatal(err)
			}
			if got := ownLanes(offered); !slices.Equal(got, want) {
				t.Errorf("Installable = %q, want %q", got, want)
			}

			// Load did not take the board for an empty one and set it up again.
			entries, err := os.ReadDir(ProjectLanesDir(root))
			if err != nil {
				t.Fatal(err)
			}
			var files []string
			for _, e := range entries {
				if filepath.Ext(e.Name()) == ".md" {
					files = append(files, e.Name())
				}
			}
			if !slices.Equal(files, []string{"mine.md"}) {
				t.Errorf("lane files after Load = %q, want mine.md alone", files)
			}
			if b, err := os.ReadFile(filepath.Join(ProjectLanesDir(root), "mine.md")); err != nil || string(b) != laneText("mine") {
				t.Errorf("lane file after Load = %q, %v", b, err)
			}
			if b, err := os.ReadFile(order); err != nil || string(b) != "mine\n" {
				t.Errorf("order file after Load = %q, %v", b, err)
			}
		})
	}
}

func TestLaneFolderLinksFoldersAndAbsence(t *testing.T) {
	root := t.TempDir()
	dir := ProjectLanesDir(root)
	if err := os.MkdirAll(filepath.Join(dir, "x.md"), 0o755); err != nil {
		t.Fatal(err)
	}
	if ProjectLanesActive(root) {
		t.Error("a folder named x.md counts as a lane file")
	}
	if shared, warnings, err := Shared(root); err != nil || len(shared)+len(warnings) > 0 {
		t.Errorf("Shared without a shared folder = %+v, %q, %v", shared, warnings, err)
	}
	if paths, err := laneFilePaths(filepath.Join(root, "nowhere")); err != nil || len(paths) > 0 {
		t.Errorf("missing folder = %q, %v", paths, err)
	}

	elsewhere := t.TempDir()
	file := writeLane(t, elsewhere, "linked.md", laneText("linked"))
	sharedDir := filepath.Join(root, ticket.DirName, ticket.SharedSubdir)
	writeLane(t, sharedDir, "stray.md", laneText("stray")) // no one's folder
	if err := os.Symlink(file, filepath.Join(dir, "linked.md")); err != nil {
		t.Skipf("no symlinks here: %v", err)
	}
	if err := os.Symlink(elsewhere, filepath.Join(sharedDir, "ada")); err != nil {
		t.Fatal(err)
	}
	lanes, warnings := readLaneDir(dir, nil, nil)
	if got := ownLanes(lanes); !slices.Equal(got, []string{"linked"}) || len(warnings) > 0 {
		t.Errorf("linked lane file: lanes %q, warnings %q", got, warnings)
	}
	shared, warnings, err := Shared(root)
	if err != nil || len(warnings) > 0 || len(shared) != 1 || shared[0].Folder != "ada" {
		t.Errorf("linked shared folder: %+v, %q, %v", shared, warnings, err)
	}
}

// One person's folder that cannot be read is a warning; the others still show.
func TestSharedNamesAPersonsFolderItCannotRead(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("a mode does not keep a reader out of a folder on Windows")
	}
	root := t.TempDir()
	sharedDir := filepath.Join(root, ticket.DirName, ticket.SharedSubdir)
	writeLane(t, filepath.Join(sharedDir, "ada"), "a.md", laneText("a"))
	bob := filepath.Dir(writeLane(t, filepath.Join(sharedDir, "bob"), "b.md", laneText("b")))
	if err := os.Chmod(bob, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(bob, 0o755) })
	if _, err := os.ReadDir(bob); err == nil {
		t.Skip("the mode does not keep this user out")
	}
	shared, warnings, err := Shared(root)
	if err != nil || len(shared) != 1 || len(warnings) != 1 || !strings.Contains(warnings[0], bob) {
		t.Errorf("Shared = %+v, %q, %v; want ada's lane and one warning naming %s", shared, warnings, err, bob)
	}
}

// A file in place of the shared folder cannot be listed, on any system and for
// any user. That is a warning, and the board's own lanes still load.
func TestSharedFolderThatCannotBeListedIsAWarning(t *testing.T) {
	root := t.TempDir()
	writeLane(t, ProjectLanesDir(root), "mine.md", laneText("mine"))
	writeLane(t, ProjectLanesDir(root), orderFileName, "mine\n")
	sharedDir := writeLane(t, filepath.Join(root, ticket.DirName), ticket.SharedSubdir, "not a folder\n")
	shared, warnings, err := Shared(root)
	if err != nil || len(shared) > 0 || len(warnings) != 1 || !strings.Contains(warnings[0], sharedDir) {
		t.Errorf("Shared = %+v, %q, %v; want one warning naming %s", shared, warnings, err, sharedDir)
	}
	set, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := ownLanes(set.Lanes); !slices.Equal(got, []string{"mine"}) {
		t.Errorf("lanes %q, want mine alone", got)
	}
}
