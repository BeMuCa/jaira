package lane

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// A board type is what 'jaira boards create --type' builds a board from: a
// directory under boardtypes/ shaped like a board's own lanes directory.
//
//	description  one line saying what the type is for; 'jaira boards types' prints it
//	order        the board's lane ids, one per line, in column order
//	<id>.md      a lane of the type's own, optional
//
// An id in order with no file of the type's own is the built-in lane of that
// id, so a type that only rearranges the shipped lanes ships no lane file,
// and one with lanes of its own — an ideas board, say — ships just those.
//
//go:embed boardtypes
var boardTypesEmbed embed.FS

// boardTypesFS is the shipped types, one directory per type under
// boardtypes/. A variable so a test can lay other types in.
var boardTypesFS fs.FS = boardTypesEmbed

const boardTypesDir = "boardtypes"

// DefaultBoardType is the type a board created without one gets: the
// built-in lanes for code.
const DefaultBoardType = "code"

// UserBoardsDir is the personal board catalogue, ~/.jaira/boards (or under
// $JAIRA_HOME): one directory per board, shaped like a shipped type. Every
// repository reads it, so a board saved or adopted there once is a type
// 'jaira boards create --type' offers everywhere, while the boards a
// repository already has stay its own copies and are never rewritten from it.
func UserBoardsDir() string {
	return inUserHome("boards")
}

// ErrNoSuchBoardType is returned for a type name that is neither shipped nor
// in the catalogue.
var ErrNoSuchBoardType = errors.New("no such board type")

// ErrLanePick is returned for lanes no board can be built from: none, one
// that does not exist, or one twice.
var ErrLanePick = errors.New("cannot build a board from these lanes")

// ErrShippedBoardType is returned for a board to put into the catalogue that
// is named like a type jaira ships: the shipped type would always win over it.
var ErrShippedBoardType = errors.New("jaira ships a board type of that name")

// ErrBoardExists is returned when the board to create already has lanes.
var ErrBoardExists = errors.New("board already exists")

// BoardType is one type, as 'jaira boards types' lists it: shipped, or a
// board in the personal catalogue (Catalogue).
type BoardType struct {
	Name        string
	Description string
	Lanes       []string
	Catalogue   bool

	// newTickets is the content of its new-tickets file, nil without one.
	newTickets []byte
}

// BoardTypes lists the shipped types and the catalogue's boards, sorted by
// name. A catalogue board named like a shipped type is left out: the shipped
// one wins, so a new binary's version of it is never hidden behind an old
// copy. A catalogue directory that does not read as a type is skipped rather
// than failing the list.
func BoardTypes() ([]BoardType, error) {
	entries, err := fs.ReadDir(boardTypesFS, boardTypesDir)
	if err != nil {
		return nil, err
	}
	var out []BoardType
	shipped := map[string]bool{}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		bt, err := boardType(boardTypesFS, path.Join(boardTypesDir, e.Name()), e.Name())
		if err != nil {
			return nil, err
		}
		shipped[bt.Name] = true
		out = append(out, bt)
	}
	if dir := UserBoardsDir(); dir != "" {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !e.IsDir() || !boardNameRe.MatchString(e.Name()) || shipped[e.Name()] {
				continue
			}
			bt, err := boardType(os.DirFS(dir), e.Name(), e.Name())
			if err != nil {
				continue
			}
			bt.Catalogue = true
			out = append(out, bt)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// boardType reads the type in directory dir of fsys: its description, its
// order and, where it has one, its rule for new tickets.
func boardType(fsys fs.FS, dir, name string) (BoardType, error) {
	desc, err := fs.ReadFile(fsys, path.Join(dir, descriptionFileName))
	if err != nil {
		return BoardType{}, fmt.Errorf("board type %s: %w", name, err)
	}
	order, err := fs.ReadFile(fsys, path.Join(dir, orderFileName))
	if err != nil {
		return BoardType{}, fmt.Errorf("board type %s: %w", name, err)
	}
	if len(strings.Fields(string(order))) == 0 {
		return BoardType{}, fmt.Errorf("board type %s: its order file names no lane", name)
	}
	newTickets, err := fs.ReadFile(fsys, path.Join(dir, newTicketsFileName))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return BoardType{}, fmt.Errorf("board type %s: %w", name, err)
	}
	return BoardType{
		Name:        name,
		Description: strings.Join(strings.Fields(string(desc)), " "),
		Lanes:       strings.Fields(string(order)),
		newTickets:  newTickets,
	}, nil
}

// isShippedType reports whether jaira ships a type called name.
func isShippedType(name string) bool {
	_, err := fs.Stat(boardTypesFS, path.Join(boardTypesDir, name, orderFileName))
	return err == nil
}

// typeLanes resolves type typ and, for each of its lanes in order, the
// lane's file content: the type's own file for an id it has one for, the
// built-in lane's otherwise. A shipped type is looked up first, then the
// catalogue.
func typeLanes(typ string) (BoardType, [][]byte, error) {
	var bt BoardType
	var err error
	fsys, dir := fs.FS(boardTypesFS), path.Join(boardTypesDir, typ)
	if !isShippedType(typ) && boardNameRe.MatchString(typ) && UserBoardsDir() != "" {
		fsys, dir = os.DirFS(UserBoardsDir()), typ
		err = noLinksInBoard(filepath.Join(UserBoardsDir(), typ))
	}
	if err == nil {
		bt, err = boardType(fsys, dir, typ)
	}
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return BoardType{}, nil, fmt.Errorf("%w %q; 'jaira boards types' lists them", ErrNoSuchBoardType, typ)
		}
		return BoardType{}, nil, err
	}
	raws, err := dirLanes(fsys, dir, bt)
	return bt, raws, err
}

// dirLanes is the file content of each lane of bt, whose files are in dir
// of fsys: its own file for an id it has one for, the built-in lane's
// otherwise. Every own file must parse and be named in the order, or the
// board would come out a lane short without a word.
func dirLanes(fsys fs.FS, dir string, bt BoardType) ([][]byte, error) {
	own := map[string][]byte{}
	files, _ := fs.Glob(fsys, path.Join(dir, "*.md"))
	for _, f := range files {
		raw, err := fs.ReadFile(fsys, f)
		if err != nil {
			return nil, err
		}
		l, err := Parse(raw, "boardtype:"+f)
		if err != nil {
			return nil, err
		}
		if !slices.Contains(bt.Lanes, l.ID) {
			return nil, fmt.Errorf("board type %s has lane %q in %s, which its order file does not name", bt.Name, l.ID, path.Base(f))
		}
		if own[l.ID] != nil {
			return nil, fmt.Errorf("board type %s has a second file for lane %q, %s", bt.Name, l.ID, path.Base(f))
		}
		own[l.ID] = raw
	}
	builtins, err := Builtins()
	if err != nil {
		return nil, err
	}
	builtinByID := indexByID(builtins)

	var raws [][]byte
	for _, id := range bt.Lanes {
		raw, ok := own[id]
		if !ok {
			b, found := builtinByID[id]
			if !found {
				return nil, fmt.Errorf("board type %s names lane %q, which it has no file for and jaira does not ship", bt.Name, id)
			}
			if raw, err = Bytes(b); err != nil {
				return nil, err
			}
		}
		raws = append(raws, raw)
	}
	return raws, nil
}

// CreateBoard writes board name of type typ into
// <root>/.jaira/boards/<name>/lanes/: the type's lane files, its order file,
// and description as the board's description. It refuses today's board and
// a board that already has lane files, with ErrBoardExists, and writes
// nothing then. It returns the lanes directory it wrote.
func CreateBoard(root, name, typ, description string) (string, []string, error) {
	bt, raws, err := typeLanes(typ)
	if err != nil {
		return "", nil, err
	}
	dir, err := createBoardDir(root, name, bt.Lanes, raws, description, bt.newTickets)
	if err != nil {
		return "", nil, err
	}
	return dir, bt.Lanes, nil
}

// CreateBoardWithLanes is CreateBoard with the lanes picked one by one
// instead of a type: ids, in that order, each one a lane of set (today's
// board) or one Installable offers — the same lanes the lane settings
// screen shows. An id that is neither is refused before anything is written,
// and so is one from outside today's board while a lane file there does not
// load.
func CreateBoardWithLanes(root, name string, set *Set, ids []string, description string) (string, error) {
	raws, err := pickedLanes(root, set, ids)
	if err != nil {
		return "", err
	}
	return createBoardDir(root, name, ids, raws, description, nil)
}

// CreateCatalogueBoard is CreateBoard into the personal catalogue alone:
// nothing is written in any repository. It returns the directory it wrote,
// and refuses a name the catalogue already has with ErrBoardExists.
func CreateCatalogueBoard(name, typ, description string) (string, []string, error) {
	bt, raws, err := typeLanes(typ)
	if err != nil {
		return "", nil, err
	}
	dir, err := createCatalogueDir(name, bt.Lanes, raws, description, bt.newTickets)
	if err != nil {
		return "", nil, err
	}
	return dir, bt.Lanes, nil
}

// CreateCatalogueBoardWithLanes is CreateBoardWithLanes into the personal
// catalogue alone; root is only where the lanes of set come from.
func CreateCatalogueBoardWithLanes(root, name string, set *Set, ids []string, description string) (string, error) {
	raws, err := pickedLanes(root, set, ids)
	if err != nil {
		return "", err
	}
	return createCatalogueDir(name, ids, raws, description, nil)
}

// createCatalogueDir is createBoardDir for the personal catalogue. It needs
// no lock: of two at once, placeNew lets one through.
func createCatalogueDir(name string, ids []string, raws [][]byte, description string, newTickets []byte) (string, error) {
	norm, err := NormalizeBoard(name)
	if err != nil {
		return "", err
	}
	if norm == "" {
		return "", fmt.Errorf("%w: %q is what every repository calls today's board", ErrBoardExists, DefaultBoardName)
	}
	dst, err := cataloguePath(norm)
	if err != nil {
		return "", err
	}
	return dst, writeBoardDir(dst, ids, raws, description, newTickets, placeNew)
}

// cataloguePath is where the personal catalogue keeps board name. It refuses
// a name jaira ships a type of.
func cataloguePath(name string) (string, error) {
	if isShippedType(name) {
		return "", fmt.Errorf("%w: %s", ErrShippedBoardType, name)
	}
	if UserBoardsDir() == "" {
		return "", errNoCatalogue
	}
	return filepath.Join(UserBoardsDir(), name), nil
}

// pickedLanes is the file content of each lane in ids, for a board built
// from them; CreateBoardWithLanes says which ids it refuses.
func pickedLanes(root string, set *Set, ids []string) ([][]byte, error) {
	if len(ids) == 0 {
		return nil, fmt.Errorf("%w: a board needs at least one lane", ErrLanePick)
	}
	pickable, err := PickableLanes(set)
	if err != nil {
		return nil, err
	}
	byID := indexByID(pickable)
	// A lane of today's board that does not load is missing from set, and the
	// built-in lane of its id must not stand in for it unsaid. Which id a file
	// that does not load meant is a guess, so any such file stops every lane
	// that is not on today's board.
	broken := unloadedFiles(root, "", set)
	seen := map[string]bool{}
	raws := make([][]byte, 0, len(ids))
	for _, id := range ids {
		if len(broken) > 0 && !slices.Contains(set.IDs(), id) {
			return nil, fmt.Errorf("%w: lane %q is not on today's board as it loaded, and lane file %s there could not be loaded; repair it or move it away first: %s", ErrLanePick, id, broken[0], strings.Join(set.Warnings, "; "))
		}
		l, ok := byID[id]
		if !ok {
			var known []string
			for _, p := range pickable {
				known = append(known, p.ID)
			}
			return nil, fmt.Errorf("%w: there is no lane %q; lanes there are: %s", ErrLanePick, id, strings.Join(known, ", "))
		}
		if seen[id] {
			return nil, fmt.Errorf("%w: lane %q is named twice", ErrLanePick, id)
		}
		seen[id] = true
		raw, err := copyBytes(l)
		if err != nil {
			return nil, err
		}
		raws = append(raws, raw)
	}
	return raws, nil
}

// PickableLanes is every lane a new board can be built from: set's own, and
// each built-in and catalogue lane set does not have (Installable), placed
// where 'jaira lanes add' would put it — behind the terminal lane no ticket
// would ever reach it.
func PickableLanes(set *Set) ([]*Lane, error) {
	more, err := Installable(set)
	if err != nil {
		return nil, err
	}
	byID := indexByID(append(append([]*Lane{}, set.Lanes...), more...))
	board := set
	if set.Terminal() == nil {
		board = &Set{byID: byID} // the offered terminal lane is the one to stay before
	}
	ids := set.IDs()
	for _, l := range more {
		ids, _ = insertAfterAnchor(ids, l, board, more)
	}
	out := make([]*Lane, 0, len(ids))
	for _, id := range ids {
		out = append(out, byID[id])
	}
	return out, nil
}

// createBoardDir checks that board name can be created in root and writes it
// there, returning its lanes directory. Both happen under one lock, so of two
// processes creating one name at the same time the second is refused.
func createBoardDir(root, name string, ids []string, raws [][]byte, description string, newTickets []byte) (string, error) {
	norm, err := NormalizeBoard(name)
	if err != nil {
		return "", err
	}
	if norm == "" {
		return "", fmt.Errorf("%w: %q is today's board, in %s", ErrBoardExists, DefaultBoardName, ProjectLanesDir(root))
	}
	unlock, err := (&ticket.Store{Root: root}).Lock("boards")
	if err != nil {
		return "", err
	}
	defer unlock()
	dir := boardLanesDir(root, norm)
	if hasLaneFiles(dir) {
		return "", fmt.Errorf("%w: %s already has lanes in %s", ErrBoardExists, norm, dir)
	}
	place := placeNew
	if _, err := os.Stat(dir); err == nil {
		place = placeInto
	}
	return dir, writeBoardDir(dir, ids, raws, description, newTickets, place)
}

// writeBoardDir writes a board-type-shaped directory: one file per lane,
// the order file, the description and, unless nil, the new-tickets file. It
// is written beside dst first and only then put there by place, so a write
// that fails leaves dst as it was.
func writeBoardDir(dst string, ids []string, raws [][]byte, description string, newTickets []byte, place func(tmp, dst string) error) error {
	parent := filepath.Dir(dst)
	if err := noLinkedDirs(parent); err != nil {
		return err
	}
	if err := os.MkdirAll(parent, 0o755); err != nil {
		return err
	}
	work, err := os.MkdirTemp(parent, ".new-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(work)
	tmp := filepath.Join(work, "board")
	if err := os.Mkdir(tmp, 0o755); err != nil {
		return err
	}
	files := map[string][]byte{
		orderFileName:       []byte(strings.Join(ids, "\n") + "\n"),
		descriptionFileName: []byte(strings.TrimSpace(description) + "\n"),
	}
	if newTickets != nil {
		files[newTicketsFileName] = newTickets
	}
	for i, id := range ids {
		files[id+".md"] = raws[i]
	}
	for name, b := range files {
		if err := os.WriteFile(filepath.Join(tmp, name), b, 0o644); err != nil {
			return err
		}
	}

	return place(tmp, dst)
}

// placeNew moves the finished board tmp to dst, and refuses a dst that holds
// anything with ErrBoardExists.
func placeNew(tmp, dst string) error {
	// An empty directory is nobody's board. Remove fails on any other, and so
	// does the rename when another process was faster.
	if fi, err := os.Lstat(dst); err == nil && fi.IsDir() {
		os.Remove(dst)
	}
	if err := os.Rename(tmp, dst); err != nil {
		if _, statErr := os.Lstat(dst); statErr == nil {
			return fmt.Errorf("%w: %s already exists; refusing to overwrite", ErrBoardExists, dst)
		}
		return err
	}
	return nil
}

// placeOver moves the finished board tmp to dst in place of what is there.
// Another process may do the same between the two renames; then what it put
// there is replaced in turn, and the last one stands.
func placeOver(tmp, dst string) error {
	var err error
	for i := range 20 {
		old := fmt.Sprintf("%s.old%d", tmp, i)
		if err = os.Rename(dst, old); err != nil && !os.IsNotExist(err) {
			return err
		}
		if err = os.Rename(tmp, dst); err == nil {
			return nil
		}
		os.Rename(old, dst) // back to what was there, unless somebody replaced it
	}
	return err
}

// placeInto is placeOver for a directory dst that holds no lane file. What an
// earlier board of that name left there, its order, description and rule for
// new tickets, gives way; any other file is somebody's and comes along.
// Something other than a file is refused before anything changes.
func placeInto(tmp, dst string) error {
	if err := noLinks(dst); err != nil {
		return err
	}
	entries, err := os.ReadDir(dst)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.Type().IsRegular() {
			return fmt.Errorf("%s is not a file of a board; move it away first", filepath.Join(dst, e.Name()))
		}
		if slices.Contains([]string{orderFileName, descriptionFileName, newTicketsFileName}, e.Name()) {
			continue
		}
		fi, err := e.Info()
		if err != nil {
			return err
		}
		b, err := os.ReadFile(filepath.Join(dst, e.Name()))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(tmp, e.Name()), b, fi.Mode().Perm()); err != nil {
			return err
		}
		// The umask may have taken bits away; Windows has neither.
		if runtime.GOOS != "windows" {
			if err := os.Chmod(filepath.Join(tmp, e.Name()), fi.Mode().Perm()); err != nil {
				return err
			}
		}
	}
	return placeOver(tmp, dst)
}
