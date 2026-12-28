package lane

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
)

const scriptLane = "---\nid: script\nname: Script\nagentic: true\nmodel-tier: strong\n---\n\n# Prompt\n\nWrite the script.\n"

// newCatalogueHome gives the test a JAIRA_HOME of its own holding one
// catalogue lane, script, that no repository has.
func newCatalogueHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("JAIRA_HOME", home)
	t.Setenv("JAIRA_LANES_DIR", "")
	if err := os.MkdirAll(filepath.Join(home, "lanes"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "lanes", "script.md"), []byte(scriptLane), 0o644); err != nil {
		t.Fatal(err)
	}
	return home
}

func typeNamed(t *testing.T, name string) (BoardType, bool) {
	t.Helper()
	types, err := BoardTypes()
	if err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(types, func(bt BoardType) bool { return bt.Name == name })
	if i < 0 {
		return BoardType{}, false
	}
	return types[i], true
}

// A board built from picked lanes — one from today's board, one from the
// catalogue — is saved into the catalogue once, and another repository then
// builds the same board from it as a type.
func TestBoardInTheCatalogueIsATypeInEveryRepository(t *testing.T) {
	newCatalogueHome(t)
	a := newBoardRoot(t)
	set, err := Load(a)
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{"script", "backlog", "done"}
	if _, err := CreateBoardWithLanes(a, "video", set, ids, "Video work"); err != nil {
		t.Fatal(err)
	}
	vset, err := LoadBoard(a, "video")
	if err != nil {
		t.Fatal(err)
	}
	if got := vset.IDs(); !slices.Equal(got, ids) {
		t.Errorf("video lanes = %v, want %v", got, ids)
	}

	path, saved, err := SaveToCatalogue(a, "video")
	if err != nil || !saved || path != filepath.Join(UserBoardsDir(), "video") {
		t.Fatalf("SaveToCatalogue = %q, %v, %v; want the catalogue's video, saved", path, saved, err)
	}
	if _, saved, _ := SaveToCatalogue(a, "video"); saved {
		t.Error("a second save replaced the catalogue board")
	}

	bt, ok := typeNamed(t, "video")
	if !ok || !bt.Catalogue || bt.Description != "Video work" || !slices.Equal(bt.Lanes, ids) {
		t.Fatalf("catalogue type video = %+v (found %v)", bt, ok)
	}
	b := newBoardRoot(t)
	if _, got, err := CreateBoard(b, "clips", "video", "Clips"); err != nil || !slices.Equal(got, ids) {
		t.Fatalf("create from the catalogue type in another repo: %v, %v", got, err)
	}
	raw, _ := os.ReadFile(filepath.Join(boardLanesDir(b, "clips"), "script.md"))
	if string(raw) != scriptLane {
		t.Errorf("catalogue lane did not arrive verbatim:\n%s", raw)
	}

	// A board named like a shipped type stays out of the catalogue, so the
	// shipped type is never hidden behind a copy.
	if _, _, err := CreateBoard(a, DefaultBoardType, DefaultBoardType, "x"); err != nil {
		t.Fatal(err)
	}
	if path, saved, err := SaveToCatalogue(a, DefaultBoardType); saved || path != "" || err != nil {
		t.Errorf("save of a board named like a shipped type: %q, %v, %v", path, saved, err)
	}
}

func TestCreateBoardWithLanesRefusesUnknownAndRepeatedLanes(t *testing.T) {
	newCatalogueHome(t)
	root := newBoardRoot(t)
	set, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, ids := range [][]string{nil, {"backlog", "nope"}, {"backlog", "backlog"}} {
		if _, err := CreateBoardWithLanes(root, "video", set, ids, "x"); err == nil {
			t.Errorf("lanes %v were accepted", ids)
		}
	}
	if Boards(root) != nil {
		t.Errorf("a refused create left a board behind: %v", Boards(root))
	}
}

// Publish writes the board under shared/<who>/boards/, the listing finds
// it, and adopt puts it into the catalogue — neither overwrites without
// being told to.
func TestPublishAndAdoptBoard(t *testing.T) {
	newCatalogueHome(t)
	root := newBoardRoot(t)
	set, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CreateBoardWithLanes(root, "video", set, []string{"script", "done"}, "Video work"); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(root, ".jaira", "shared")
	dst, err := PublishBoard(root, "video", shared, "berk", false)
	if err != nil || dst != filepath.Join(shared, "berk", "boards", "video") {
		t.Fatalf("publish: %q, %v", dst, err)
	}
	if _, err := PublishBoard(root, "video", shared, "berk", false); !errors.Is(err, ErrBoardExists) {
		t.Errorf("second publish: %v, want ErrBoardExists", err)
	}
	if _, err := PublishBoard(root, "video", shared, "berk", true); err != nil {
		t.Errorf("publish with overwrite: %v", err)
	}
	if dst, err := PublishBoard(root, "", shared, "berk", false); err != nil || filepath.Base(dst) != DefaultBoardName {
		t.Errorf("publish today's board: %q, %v; want it named default", dst, err)
	}
	// A lane file the order does not name would be lost on the way: refused.
	extra := filepath.Join(shared, "berk", "boards", "video", "review.md")
	if err := os.WriteFile(extra, []byte("---\nid: extra\nname: Extra\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := AdoptBoard(filepath.Dir(extra), false); err == nil || !strings.Contains(err.Error(), "review.md") {
		t.Errorf("adopt of a board with an unnamed lane file: %v, want it refused by name", err)
	}
	if err := os.Remove(extra); err != nil {
		t.Fatal(err)
	}
	// One broken board is named, not fatal.
	if err := os.MkdirAll(filepath.Join(shared, "ana", "boards", "broken"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Shared lanes stay lanes only: a published board's lanes are not read as
	// shared lanes.
	if sl, _, _ := Shared(root); len(sl) != 0 {
		t.Errorf("a published board's lanes showed up as shared lanes: %v", sl)
	}

	boards, warnings, err := SharedBoards(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(boards) != 2 || boards[1].Name != "video" || boards[1].Folder != "berk" || boards[1].Description != "Video work" {
		t.Fatalf("shared boards = %+v", boards)
	}
	if len(warnings) != 1 || !strings.Contains(warnings[0], "broken") {
		t.Errorf("warnings = %v, want the broken board named", warnings)
	}

	newCatalogueHome(t) // a teammate's machine: nothing in the catalogue yet
	bt, path, err := AdoptBoard(boards[1].Path, false)
	if err != nil || path != filepath.Join(UserBoardsDir(), "video") || !slices.Equal(bt.Lanes, []string{"script", "done"}) {
		t.Fatalf("adopt: %+v, %q, %v", bt, path, err)
	}
	if got, ok := typeNamed(t, "video"); !ok || !got.Catalogue {
		t.Errorf("adopted board is not a catalogue type: %+v", got)
	}
	if _, _, err := AdoptBoard(boards[1].Path, false); !errors.Is(err, ErrBoardExists) {
		t.Errorf("second adopt: %v, want ErrBoardExists", err)
	}
	if _, _, err := AdoptBoard(boards[1].Path, true); err != nil {
		t.Errorf("adopt with overwrite: %v", err)
	}
}

// Which lanes take new tickets is part of a board: every way of copying one
// carries the rule, and a board that has none does not get one.
func TestABoardKeepsItsRuleForNewTicketsOnEveryCopy(t *testing.T) {
	const rule = "# ours\nscript: goal, context\n"
	for _, tc := range []struct{ name, rule string }{{"with a rule", rule}, {"without one", ""}} {
		t.Run(tc.name, func(t *testing.T) {
			newCatalogueHome(t)
			root := newBoardRoot(t)
			set, err := Load(root)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := CreateBoardWithLanes(root, "video", set, []string{"script", "backlog", "done"}, "Video work"); err != nil {
				t.Fatal(err)
			}
			if tc.rule != "" {
				if err := os.WriteFile(NewTicketsPath(root, "video"), []byte(tc.rule), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			check := func(how, path string) {
				t.Helper()
				b, err := os.ReadFile(path)
				if tc.rule == "" && !os.IsNotExist(err) || tc.rule != "" && string(b) != tc.rule {
					t.Errorf("%s: new-tickets = %q, %v; want %q", how, b, err, tc.rule)
				}
			}
			saved, _, err := SaveToCatalogue(root, "video")
			if err != nil {
				t.Fatal(err)
			}
			check("save", filepath.Join(saved, newTicketsFileName))
			if _, _, err := CreateBoard(root, "clips", "video", "Clips"); err != nil {
				t.Fatal(err)
			}
			check("create --type", NewTicketsPath(root, "clips"))
			published, err := PublishBoard(root, "video", filepath.Join(root, ".jaira", "shared"), "berk", false)
			if err != nil {
				t.Fatal(err)
			}
			check("publish", filepath.Join(published, newTicketsFileName))
			newCatalogueHome(t)
			_, adopted, err := AdoptBoard(published, false)
			if err != nil {
				t.Fatal(err)
			}
			check("adopt", filepath.Join(adopted, newTicketsFileName))
		})
	}
}

// Boards created, saved or published under one name at the same time: one
// wins whole, the others are told, and nobody deletes the winner's copy.
func TestOneOfManyParallelBoardsWins(t *testing.T) {
	newCatalogueHome(t)
	const n = 12
	run := func(f func(i int) error) (won int) {
		errs := make(chan error, n)
		for i := range n {
			go func() { errs <- f(i) }()
		}
		for range n {
			switch err := <-errs; {
			case err == nil:
				won++
			case !errors.Is(err, ErrBoardExists):
				t.Errorf("unexpected error: %v", err)
			}
		}
		return won
	}
	root := newBoardRoot(t)
	if won := run(func(int) error { _, _, err := CreateBoard(root, "video", "code", "Video"); return err }); won != 1 {
		t.Errorf("%d parallel creates succeeded, want 1", won)
	}
	won := run(func(int) error {
		_, saved, err := SaveToCatalogue(root, "video")
		if err == nil && !saved {
			return ErrBoardExists
		}
		return err
	})
	if bt, ok := typeNamed(t, "video"); won != 1 || !ok || bt.Description != "Video" {
		t.Errorf("%d parallel saves succeeded, want 1; the catalogue has %+v", won, bt)
	}
	shared := filepath.Join(root, ".jaira", "shared")
	if won := run(func(int) error { _, err := PublishBoard(root, "video", shared, "berk", false); return err }); won != 1 {
		t.Errorf("%d parallel publishes succeeded, want 1", won)
	}
	if won := run(func(int) error { _, err := PublishBoard(root, "video", shared, "berk", true); return err }); won != n {
		t.Errorf("%d parallel publishes with overwrite succeeded, want all %d", won, n)
	}
	if left, _ := filepath.Glob(filepath.Join(shared, "berk", "boards", ".*")); left != nil {
		t.Errorf("working directories left behind: %v", left)
	}
}

// A lane file that does not load is a lane the copy would lose without a
// word: nothing is copied, and what an earlier publish holds stays.
func TestABoardWithABrokenLaneIsNotCopied(t *testing.T) {
	newCatalogueHome(t)
	root := newBoardRoot(t)
	shared := filepath.Join(root, ".jaira", "shared")
	for _, board := range []string{"", "video"} {
		dir := ProjectLanesDir(root)
		if board != "" {
			if _, _, err := CreateBoard(root, board, "code", "Video"); err != nil {
				t.Fatal(err)
			}
			dir = boardLanesDir(root, board)
		}
		dst, err := PublishBoard(root, board, shared, "berk", false)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "review.md"), []byte("---\nid: review\nagentic: true\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := PublishBoard(root, board, shared, "berk", true); err == nil || !strings.Contains(err.Error(), "review.md") {
			t.Errorf("board %q: publish of a broken lane: %v, want it refused by file name", board, err)
		}
		if _, err := os.Stat(filepath.Join(dst, "review.md")); err != nil {
			t.Errorf("board %q: the earlier publish lost its lane: %v", board, err)
		}
	}
}

// A replace whose write fails leaves the board that was there, and a first
// write that fails leaves nothing that would keep the next one out.
func TestAFailedWriteLeavesTheBoardThatWasThere(t *testing.T) {
	dst := filepath.Join(t.TempDir(), "video")
	bad := []string{"no-such-dir/lane"} // cannot be written as a file
	if err := writeBoardDir(dst, bad, [][]byte{nil}, "x", nil, placeNew); err == nil {
		t.Fatal("the bad write succeeded")
	}
	if err := writeBoardDir(dst, []string{"a"}, [][]byte{[]byte("A")}, "first", nil, placeNew); err != nil {
		t.Fatalf("a failed write kept the next one out: %v", err)
	}
	if err := writeBoardDir(dst, bad, [][]byte{nil}, "x", nil, placeOver); err == nil {
		t.Fatal("the bad replace succeeded")
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "a.md")); string(b) != "A" {
		t.Errorf("the failed replace changed the board: %q", b)
	}
	if left, _ := os.ReadDir(filepath.Dir(dst)); len(left) != 1 {
		t.Errorf("left behind: %v", left)
	}
}

// A lane today's board does not have is offered where 'jaira lanes add' puts
// it, before the terminal lane, so ticking it makes a lane tickets reach.
func TestPickableLanesStandWhereTicketsReachThem(t *testing.T) {
	newCatalogueHome(t)
	set, err := Load(newBoardRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	lanes, err := PickableLanes(set)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, l := range lanes {
		ids = append(ids, l.ID)
	}
	if at := slices.Index(ids, "in-progress"); at < 0 || !slices.Equal(ids[at:at+4], []string{"in-progress", "critique", "optimize", "testing"}) {
		t.Errorf("lanes = %v, want the review loop after in-progress", ids)
	}
	if slices.Index(ids, "script") > slices.Index(ids, "done") {
		t.Errorf("lanes = %v, want the catalogue lane without an anchor before done", ids)
	}
}

// A board without a terminal lane is offered the built-in one, and a
// catalogue lane without an anchor still goes before it.
func TestPickableLanesOnABoardWithoutATerminalLane(t *testing.T) {
	newCatalogueHome(t)
	set, err := Load(newBoardRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	set.Lanes = slices.DeleteFunc(set.Lanes, func(l *Lane) bool { return l.Terminal })
	set.byID = indexByID(set.Lanes)
	lanes, err := PickableLanes(set)
	if err != nil {
		t.Fatal(err)
	}
	at := func(id string) int { return slices.IndexFunc(lanes, func(l *Lane) bool { return l.ID == id }) }
	if at("script") < 0 || at("script") > at("done") {
		t.Errorf("script at %d, done at %d, want script before it", at("script"), at("done"))
	}
}

// The place is counted from today's board alone while it has a terminal lane:
// one that is only on offer, further forward, does not pull a lane with it.
func TestPickableLanesKeepToTheBoardsOwnTerminalLane(t *testing.T) {
	home := newCatalogueHome(t)
	if err := os.WriteFile(filepath.Join(home, "lanes", "early.md"), []byte("---\nid: early\nname: Early\nafter: todo\nterminal: true\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	set, err := Load(newBoardRoot(t))
	if err != nil {
		t.Fatal(err)
	}
	lanes, err := PickableLanes(set)
	if err != nil {
		t.Fatal(err)
	}
	at := func(id string) int { return slices.IndexFunc(lanes, func(l *Lane) bool { return l.ID == id }) }
	if at("early") < 0 || at("script") != at("done")-1 {
		t.Errorf("early at %d, script at %d, done at %d, want script right before done", at("early"), at("script"), at("done"))
	}
}

// A lane of today's board whose file does not load is refused when picked,
// not replaced by the built-in lane of its id; the other lanes still make a
// board.
func TestPickingALaneThatDoesNotLoad(t *testing.T) {
	newCatalogueHome(t)
	root := newBoardRoot(t)
	if _, err := Load(root); err != nil {
		t.Fatal(err)
	}
	for name, id := range map[string]string{"review.md": "id: review", "capital.md": "id: Review", "none.md": "name: x", "quoted.md": `"id": "review"`} {
		file := filepath.Join(ProjectLanesDir(root), name)
		os.Remove(filepath.Join(ProjectLanesDir(root), "review.md"))
		if err := os.WriteFile(file, []byte("---\n"+id+"\nname: Review\nmax-rounds: zero\n---\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		set, err := Load(root)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := CreateBoardWithLanes(root, "x", set, []string{"backlog", "review", "done"}, "d"); !errors.Is(err, ErrLanePick) || !strings.Contains(err.Error(), file) {
			t.Errorf("%s: err = %v, want a refusal naming the file", name, err)
		}
		if _, err := os.Stat(boardLanesDir(root, "x")); err == nil {
			t.Errorf("%s: the refused board was written", name)
		}
		if err := os.Remove(file); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(ProjectLanesDir(root), "mine.md"), []byte("---\nid: mine\nmax-rounds: zero\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	set, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CreateBoardWithLanes(root, "y", set, []string{"backlog", "done"}, "d"); err != nil {
		t.Errorf("a board without the broken lane: %v", err)
	}
}

// A board whose order file names no lane is no board to adopt.
func TestAdoptRefusesAnEmptyOrder(t *testing.T) {
	newCatalogueHome(t)
	dir := filepath.Join(t.TempDir(), "video")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{orderFileName: "\n", descriptionFileName: "d"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := AdoptBoard(dir, false); err == nil || !strings.Contains(err.Error(), "names no lane") {
		t.Errorf("err = %v, want a refusal", err)
	}
}

// A directory without a lane file is no board, whatever else is in it: a new
// board takes the place of what a deleted one left, keeps files that are
// somebody's, and touches nothing when it cannot be written.
func TestANewBoardInADirectoryThatHoldsNoBoard(t *testing.T) {
	newCatalogueHome(t)
	root := newBoardRoot(t)
	dir := boardLanesDir(root, "video")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{".gitkeep": "", "notes.txt": "mine", newTicketsFileName: "todo: goal\n", descriptionFileName: "old"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := writeBoardDir(dir, []string{"no-such-dir/lane"}, [][]byte{nil}, "x", nil, placeInto); err == nil || Description(root, "video") != "old" {
		t.Errorf("a create that failed (%v) changed the description to %q", err, Description(root, "video"))
	}
	if err := os.Chmod(filepath.Join(dir, "notes.txt"), 0o666); err != nil {
		t.Fatal(err)
	}
	// So is one that finds a directory where a board has a file.
	odd := filepath.Join(dir, orderFileName)
	if err := os.Mkdir(odd, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CreateBoard(root, "video", "code", "Video"); err == nil || Boards(root) != nil || Description(root, "video") != "old" {
		t.Errorf("a refused create (%v) left boards %v, description %q", err, Boards(root), Description(root, "video"))
	}
	if _, err := os.Stat(filepath.Join(dir, newTicketsFileName)); err != nil {
		t.Errorf("a refused create removed the old rule: %v", err)
	}
	if err := os.Remove(odd); err != nil {
		t.Fatal(err)
	}
	if _, _, err := CreateBoard(root, "video", "code", "Video"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, newTicketsFileName)); !os.IsNotExist(err) {
		t.Errorf("the old rule for new tickets is still there (%v)", err)
	}
	if fi, err := os.Stat(filepath.Join(dir, "notes.txt")); err != nil || runtime.GOOS != "windows" && fi.Mode().Perm() != 0o666 {
		t.Errorf("notes.txt did not keep its mode: %v, %v", fi, err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "notes.txt")); string(b) != "mine" || Description(root, "video") != "Video" {
		t.Errorf("notes.txt = %q, description = %q", b, Description(root, "video"))
	}
}

// Without a home directory there is no catalogue to save into, and the
// caller is told so instead of nothing having happened.
func TestSaveToCatalogueWithoutAHome(t *testing.T) {
	newCatalogueHome(t)
	root := newBoardRoot(t)
	if _, _, err := CreateBoard(root, "video", "code", "d"); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"JAIRA_HOME", "HOME", "USERPROFILE"} {
		t.Setenv(v, "")
	}
	if _, saved, err := SaveToCatalogue(root, "video"); saved || err == nil || !strings.Contains(err.Error(), "no home directory") {
		t.Errorf("saved %v, err %v; want the missing home named", saved, err)
	}
}

// Two files for one lane id: which one is meant is not jaira's to pick.
func TestAdoptRefusesTwoFilesForOneLane(t *testing.T) {
	newCatalogueHome(t)
	dir := filepath.Join(t.TempDir(), "video")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		orderFileName: "script\n", descriptionFileName: "d",
		"a.md": "---\nid: script\nname: A\n---\n", "b.md": "---\nid: script\nname: B\n---\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := AdoptBoard(dir, false); err == nil || !strings.Contains(err.Error(), "b.md") {
		t.Errorf("err = %v, want a refusal naming the second file", err)
	}
}
