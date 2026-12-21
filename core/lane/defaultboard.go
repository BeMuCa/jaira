package lane

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BeMuCa/jaira/core/ticket"
)

// DefaultBoard is a per-user setting: which lanes a freshly initialised board
// gets, and which ticket Options start ticked. An absent file, an absent
// lanes: field, or an empty list all mean the same thing — the built-ins —
// which is easy to get backwards, so it is stated here rather than only in
// the file format.
type DefaultBoard struct {
	Lanes    []string
	Options  []string
	Path     string
	Warnings []string
	// Body is the prose below the frontmatter, preserved across a save so
	// SaveDefaultBoard never erases a note the user left themselves.
	Body string
}

// DefaultBoardPath is the per-user file that decides a new board's lanes and
// which ticket Options start ticked. $JAIRA_DEFAULT_BOARD overrides it — an
// explicit override rather than a sibling of UserLanesDir, because a test
// needs to point at a temp file and deriving a sibling path from an
// already-overridable directory breaks the day someone points
// JAIRA_LANES_DIR at something that is not <something>/lanes.
func DefaultBoardPath() string {
	if v := os.Getenv("JAIRA_DEFAULT_BOARD"); v != "" {
		return v
	}
	return inUserHome("default-board.md")
}

// LoadDefaultBoard reads DefaultBoardPath(). No file at all is the normal
// state, not a missing-configuration error, and returns a zero board. A file
// that exists but does not parse is warned about and treated the same as
// absent, rather than taking 'jaira init' or 'jaira lanes' down over one bad
// file — a teammate's shared default board naming their own lane, or a typo,
// must not break your board.
func LoadDefaultBoard() (*DefaultBoard, error) {
	path := DefaultBoardPath()
	b := &DefaultBoard{Path: path}
	raw, err := os.ReadFile(path)
	if err != nil {
		return b, nil // absent or unreadable: treated as no default board
	}
	d, err := ticket.ParseDoc(raw)
	if err != nil {
		b.Warnings = append(b.Warnings, fmt.Sprintf(
			"default board %s did not parse and was treated as absent: %v", path, err))
		return b, nil
	}
	if lanes, err := d.List("lanes"); err == nil {
		b.Lanes = lanes
	}
	if opts, err := d.List("options"); err == nil {
		b.Options = opts
	}
	b.Body = strings.TrimSpace(d.Body())
	return b, nil
}

// Selected says, for each lane of set and each option it declares, whether the
// default board selects it. An absent or empty lane selection means the
// built-ins (see DefaultBoard), so a first visit shows every default lane
// already ticked — saving straight away must not narrow the board to nothing.
func (b *DefaultBoard) Selected(set *Set) (lanes, options map[string]bool) {
	lanes, options = map[string]bool{}, map[string]bool{}
	if len(b.Lanes) == 0 {
		for _, l := range set.Lanes {
			lanes[l.ID] = l.Default
		}
	} else {
		in := make(map[string]bool, len(b.Lanes))
		for _, id := range b.Lanes {
			in[id] = true
		}
		for _, l := range set.Lanes {
			lanes[l.ID] = in[l.ID]
		}
	}
	opted := make(map[string]bool, len(b.Options))
	for _, o := range b.Options {
		opted[o] = true
	}
	for _, o := range set.Options() {
		options[o] = opted[o]
	}
	return lanes, options
}

// defaultBoardBody is the prose a freshly saved default board gets when it
// has none of its own yet — a file with an empty body reads as broken rather
// than as "nothing to say here".
const defaultBoardBody = `# Default board

Decides which lanes a freshly initialised board gets, and which ticket
Options start ticked. An absent file, an absent lanes: field, or an empty
list all mean the built-ins. Edit this file directly, or from jaira's home
screen with 'd'.`

// SaveDefaultBoard writes b to b.Path with lanes: and options: in a fixed
// order, so a saved file diffs predictably. The prose body is preserved
// verbatim if the file already had one.
func SaveDefaultBoard(b *DefaultBoard) error {
	if err := os.MkdirAll(filepath.Dir(b.Path), 0o755); err != nil {
		return err
	}
	body := strings.TrimSpace(b.Body)
	if body == "" {
		body = defaultBoardBody
	}
	var sb strings.Builder
	sb.WriteString("---\n")
	sb.WriteString("lanes: " + yamlFlowList(b.Lanes) + "\n")
	sb.WriteString("options: " + yamlFlowList(b.Options) + "\n")
	sb.WriteString("---\n\n")
	sb.WriteString(body)
	sb.WriteString("\n")
	return os.WriteFile(b.Path, []byte(sb.String()), 0o644)
}

// yamlFlowList renders a flow-style YAML list, [] for an empty one. Lane ids
// and option names are both simple, already-constrained identifiers
// ([a-z0-9-] for ids; option names come from the same well-behaved
// frontmatter fields), so no quoting is needed.
func yamlFlowList(items []string) string {
	if len(items) == 0 {
		return "[]"
	}
	return "[" + strings.Join(items, ", ") + "]"
}

// Materialise writes the lanes named by ids — resolved against set, which is
// the offer Load("") returns — into <root>/.jaira/lanes/ as files, and writes
// the order file in that same order. Load calls it the first time a board is
// opened with no lanes of its own; 'jaira init' therefore needs nothing more
// than to load the board it just created. An id set does not have is a
// warning, not a failure: one unknown name in a default board must not leave a
// board without lanes.
func Materialise(root string, set *Set, ids []string) (written []string, warnings []string, err error) {
	dir := ProjectLanesDir(root)
	var order []string
	for _, id := range ids {
		l, ok := set.Get(id)
		if !ok {
			warnings = append(warnings, fmt.Sprintf(
				"default board names lane %q, which is not installed; skipped", id))
			continue
		}
		raw, err := Bytes(l)
		if err != nil {
			return written, warnings, err
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return written, warnings, err
		}
		// Named from the resolved lane's own, already-validID-constrained ID —
		// never from the string in the default board — so a default board
		// naming something odd cannot escape dir (T-5-07).
		dst := filepath.Join(dir, l.ID+".md")
		if err := os.WriteFile(dst, raw, 0o644); err != nil {
			return written, warnings, err
		}
		written = append(written, dst)
		order = append(order, l.ID)
	}
	if len(order) > 0 {
		if err := SaveOrder(root, order); err != nil {
			return written, warnings, err
		}
	}
	return written, warnings, nil
}

// Validate checks a default board against the currently installed lanes,
// returning warnings in the same shape core/lane's own loader already uses:
// an unknown lane id, an unknown option, or (carried over from
// LoadDefaultBoard) an unparseable file. There is one warning channel,
// already surfaced by 'jaira lanes', --json, the TUI warnings block and
// every command through loadEnv — a second reporting path for the same
// class of problem would be the mistake here.
//
// board.Warnings is included as-is rather than re-derived: LoadDefaultBoard
// is the only place that knows whether the file failed to parse.
func Validate(board *DefaultBoard, set *Set) []string {
	warnings := append([]string{}, board.Warnings...)
	for _, id := range board.Lanes {
		if _, ok := set.Get(id); !ok {
			warnings = append(warnings, fmt.Sprintf(
				"default board names lane %q, which is not installed", id))
		}
	}
	known := make(map[string]bool, len(set.Options()))
	for _, o := range set.Options() {
		known[o] = true
	}
	for _, o := range board.Options {
		if !known[o] {
			warnings = append(warnings, fmt.Sprintf(
				"default board names option %q, which no installed lane requires", o))
		}
	}
	return warnings
}

// ResolveOptions turns a default board's option choices into the ticked/
// unticked list a new ticket's Options checklist needs, against the options
// this set's installed lanes actually declare. An option the board names
// that no lane requires is silently dropped here — 'jaira lanes' reporting
// that typo is Validate's job, not this function's.
func ResolveOptions(set *Set, board *DefaultBoard) []ticket.BodyOption {
	ticked := make(map[string]bool, len(board.Options))
	for _, o := range board.Options {
		ticked[o] = true
	}
	names := set.Options()
	out := make([]ticket.BodyOption, 0, len(names))
	for _, n := range names {
		out = append(out, ticket.BodyOption{Name: n, Ticked: ticked[n]})
	}
	return out
}
