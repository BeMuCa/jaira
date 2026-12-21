package lane

import (
	"bytes"
	"os"
	"path/filepath"
)

// The write-through and catalogue rules of editing a lane file, shared by the
// terminal's lane screen and the page's lane editor: one body, so the two
// cannot disagree about when a copy goes into the catalogue.

// CatalogueNewLane copies the lane file the 'n' key wrote, now that the
// editor has closed on it, into the personal catalogue (UserLanesDir):
// the catalogue is what every board's '+' offers, and a lane that only one
// board's directory holds is a lane the person's other boards never see. It
// runs after the editor rather than when the skeleton is written because only
// then does the file carry the id the person gave it.
//
// It returns the message for the lane screen, empty when there is nothing to
// say. A skeleton left unedited is not catalogued, silently, and neither is a
// file the person deleted in the editor; an edited one that still carries the
// template's placeholder id stays on the board with a message saying why. An id
// the catalogue already holds is never overwritten: that copy may be the one
// other boards run, and the message says so instead.
func CatalogueNewLane(path string) (msg string, isErr bool) {
	b, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return "", false
	}
	if err != nil {
		return err.Error(), true
	}
	if string(b) == Template {
		return "", false
	}
	if l, err := Parse(b, path); err == nil {
		if l.ID == PlaceholderID() {
			return "on this board only, not in your catalogue: " + l.ID + " is the template's placeholder id; to put a lane in your catalogue, make it with n and give it an id of its own", true
		}
		if IsBuiltinID(l.ID) {
			return "on this board only, not in your catalogue: " + l.ID + " is a built-in lane's id, and a catalogue file of that id would replace the built-in on every board", true
		}
	}
	l, dst, err := Adopt(path, UserLanesDir(), false)
	if err != nil {
		return "on this board only, not in your catalogue: " + err.Error(), true
	}
	return l.ID + " is on this board and in your catalogue (" + dst + ")", false
}

// PlaceholderID is the id Template carries. A new lane still holding it
// is a skeleton the person has not named yet, whatever else they changed.
func PlaceholderID() string {
	l, err := Parse([]byte(Template), "template.md")
	if err != nil {
		return ""
	}
	return l.ID
}

// IsBuiltinID reports whether id names a lane compiled into the binary.
func IsBuiltinID(id string) bool {
	builtins, _ := Builtins()
	for _, b := range builtins {
		if b.ID == id {
			return true
		}
	}
	return false
}

// CatalogueTwin returns the catalogue file of id and its bytes when it holds
// exactly what the board file at path holds — the pair WriteThrough keeps
// together — and nothing when there is no such file or the two already differ.
// A built-in's id gets nothing either: its catalogue file is an override every
// board without its own lane directory runs, and an E on one board must not
// change the built-in for all of them.
func CatalogueTwin(path, id string) (string, []byte) {
	if IsBuiltinID(id) {
		return "", nil
	}
	cat := filepath.Join(UserLanesDir(), id+".md")
	catBytes, err := os.ReadFile(cat)
	if err != nil {
		return "", nil
	}
	boardBytes, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(catBytes, boardBytes) {
		return "", nil
	}
	return cat, catBytes
}

// WriteThrough copies an E edit of a board lane into the catalogue when the
// catalogue copy was the same file before the edit. Without it the two
// copies part: other boards keep the old version, the lane screen calls this
// one drifted, and R pulls the old catalogue copy back over the edit. The
// catalogue copy is only replaced while it still holds the bytes it held when
// the editor opened; one that changed meanwhile, a board file that no longer
// parses, or one whose id the edit changed, is left alone and the message
// says so.
func WriteThrough(edited, catPath string, before []byte) (msg string, isErr bool) {
	b, err := os.ReadFile(edited)
	if err != nil || bytes.Equal(b, before) {
		return "", false
	}
	l, err := Parse(b, edited)
	if err != nil {
		return "your catalogue keeps the old copy: " + err.Error(), true
	}
	if l.ID+".md" != filepath.Base(catPath) {
		return "the id is now " + l.ID + ", so your catalogue keeps the old copy (" + catPath + ")", true
	}
	now, err := os.ReadFile(catPath)
	if err != nil || !bytes.Equal(now, before) {
		return "your catalogue copy changed meanwhile and was left alone (" + catPath + ")", true
	}
	if err := os.WriteFile(catPath, b, 0o644); err != nil {
		return err.Error(), true
	}
	return "saved on this board and in your catalogue (" + catPath + ")", false
}

// OverridePath is the catalogue file an edit of the built-in l is made in: the
// override copy under UserLanesDir, exported from the binary first when there
// is none yet. The override is the same mechanism a hand-written file of the
// same id uses.
func OverridePath(l *Lane) (string, error) {
	dst := filepath.Join(UserLanesDir(), l.ID+".md")
	if _, err := os.Stat(dst); os.IsNotExist(err) {
		return Export(l, UserLanesDir(), false)
	}
	return dst, nil
}
