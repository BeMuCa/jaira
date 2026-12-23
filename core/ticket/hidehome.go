package ticket

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// ErrHomeInCheck refuses a review-check that names the home directory. It holds
// commands a person copies, and what stands for the home directory there
// depends on the quotes, the lines and the heredoc around it: only whoever
// writes the command can say.
var ErrHomeInCheck = errors.New("ticket: review-check names your home directory, and the ticket is public; " +
	"write the path relative to the repository, as ~/... outside quotes, or as \"$HOME/...\" inside double quotes; nothing was written")

// hideHome replaces the home directory of whoever runs jaira with ~ in what a
// command wrote into d. A ticket is public the moment it is on its ref, and an
// absolute path carries the person's user name.
//
// before is the document as it stood before the command, nil for a new one.
// Only what is not in there yet is changed: rewriting a line nobody touched
// would turn one note into a diff over the whole ticket. In review-check it
// replaces nothing and returns ErrHomeInCheck.
func hideHome(before []byte, d *Doc) error {
	h := personsHome()
	if !h.in(d.String()) {
		return nil
	}
	old := NewDoc(nil, nil, "")
	if len(before) > 0 {
		var err error
		if old, err = ParseDoc(before); err != nil {
			return err
		}
	}
	for _, key := range d.Keys() {
		if d.Entry(key) == old.Entry(key) {
			continue
		}
		if items, err := d.List(key); err == nil {
			was, _ := old.List(key)
			if h.hideNew(was, items) {
				if err := d.SetList(key, items); err != nil {
					return err
				}
			}
			continue
		}
		val, _, err := d.Scalar(key)
		if err != nil {
			continue // a nested mapping; no command writes one
		}
		from := key
		if key == FieldReviewVerdictGaps {
			// jaira's own copy of review-gaps, compared with it later: a line
			// that was left alone there has to be left alone here.
			from = FieldReviewGaps
		}
		was, _, _ := old.Scalar(from)
		// The value a merge parked beside the field is on the ticket already.
		parked, _, _ := old.Scalar("conflict-theirs-" + key)
		lines := strings.Split(val, "\n")
		if h.hideNew(strings.Split(was+"\n"+parked, "\n"), lines) {
			if key == FieldReviewCheck {
				return ErrHomeInCheck
			}
			if err := d.SetScalar(key, strings.Join(lines, "\n")); err != nil {
				return err
			}
		}
	}
	lines := strings.Split(d.Body(), "\n")
	if h.hideNew(strings.Split(old.Body(), "\n"), lines) {
		d.SetBody(strings.Join(lines, "\n"))
	}
	return nil
}

// HideHomeIn is what hideHome makes of one line of text, for a caller that
// writes past the store or compares its text with what a ticket carries.
func HideHomeIn(text string) string {
	return personsHome().inText(text)
}

// home finds one home directory in text: a pattern per path that leads to it,
// each for every spelling of that path. Empty, it finds nothing.
type home []*regexp.Regexp

// personsHome is $HOME and, where that is a symlink, the directory behind it,
// which is what git and 'pwd -P' print.
func personsHome() home {
	dir, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	resolved, err := filepath.EvalSymlinks(dir)
	if err != nil || resolved == dir {
		return newHome(dir)
	}
	// The longer first: one may lie in the other, and what the shorter leaves
	// of it could be the name.
	if len(resolved) > len(dir) {
		dir, resolved = resolved, dir
	}
	return append(newHome(dir), newHome(resolved)...)
}

// slashes is a separator as Windows paths carry it: either way round, and
// doubled where the path was escaped for JSON or a shell.
const slashes = `[\\/]+`

// newHome is nil for no directory at all, a relative one and the root. It is
// nil for a Unix one right below the root as well: /root, /app and /tmp name
// nobody, and /app is also a host in http://app, a route and an import path.
// A person's /ann stays visible that way; text changed in silence is worse.
func newHome(dir string) home {
	segs := strings.FieldsFunc(dir, func(r rune) bool { return r == '/' || r == '\\' })
	for i, s := range segs {
		segs[i] = regexp.QuoteMeta(s)
	}
	switch {
	case len(dir) > 3 && dir[1] == ':' && len(segs) > 1:
		// C:\Users\ann, which Git Bash calls /c/Users/ann, Cygwin
		// /cygdrive/c/Users/ann and WSL /mnt/c/Users/ann.
		drive := dir[:1]
		return home{regexp.MustCompile(`(?i)(?:` + drive + `:|/(?:mnt/|cygdrive/)?` + drive + `)` +
			slashes + strings.Join(segs[1:], slashes))}
	case strings.HasPrefix(dir, "/") && len(segs) > 1:
		// /home/ann, which Windows calls \\wsl.localhost\Ubuntu\home\ann when
		// it lies in WSL.
		return home{regexp.MustCompile(`/` + strings.Join(segs, `/`) +
			`|(?i:[\\/]{2,}wsl(?:\.localhost|\$)` + slashes + `[^\\/\s]+)` + slashes + strings.Join(segs, slashes))}
	}
	return nil
}

// hideNew applies inText to every line of now that was does not hold, and
// reports whether that changed any. A checklist item counts by its text, so
// ticking an old one does not reword it.
func (h home) hideNew(was, now []string) bool {
	text := func(line string) string {
		if item, ok := parseCheckbox(strings.TrimSpace(line)); ok {
			return item.Text
		}
		return line
	}
	left := make(map[string]int, len(was))
	for _, l := range was {
		left[text(l)]++
	}
	changed := false
	for i, l := range now {
		if left[text(l)] > 0 {
			left[text(l)]--
			continue
		}
		if hidden := h.inText(l); hidden != l {
			now[i], changed = hidden, true
		}
	}
	return changed
}

// in reports whether s can hold the home directory at all.
func (h home) in(s string) bool {
	return slices.ContainsFunc(h, func(path *regexp.Regexp) bool { return path.MatchString(s) })
}

// inText writes ~ for the home directory wherever a path starts with it.
func (h home) inText(s string) string {
	for _, path := range h {
		var out strings.Builder
		done := 0
		for _, m := range path.FindAllStringIndex(s, -1) {
			if startsPath(s[:m[0]]) && endsName(s[m[1]:]) {
				out.WriteString(s[done:m[0]] + "~")
				done = m[1]
			}
		}
		s = out.String() + s[done:]
	}
	return s
}

// opensPath is text a path begins after although its last character could belong
// to a name or a longer path: a file URL (file:///home/ann, vscode://file/...),
// a doubled slash, a line break written as \n, a compiler flag (-I/home/ann),
// markdown emphasis, and the \\?\ in front of a long Windows path.
var opensPath = regexp.MustCompile(`(?:file://(?:localhost)?/?|://file/?|\\[nrt]|(?:^|[\s"'=\x60])-[A-Za-z]|` +
	`(?:^|[^\pL\pM\pN_./\\~})-])[_/]|\\\\\?\\)$`)

// beforeHost is a URL up to the slash its host follows: in http://home/ann the
// host is called home. A scheme begins a word, so the bin of
// PATH=/usr/bin://home/ann is none. Of file: URLs it is not asked: file://home/ann
// is a path somebody wrote with a slash too few.
var beforeHost = regexp.MustCompile(`(?:^|[^\pL\pM\pN/\\.+-])[A-Za-z][A-Za-z0-9+.-]*:/$`)

// startsPath reports whether a path can begin after before: /mnt/old/home/ann
// and ./home/ann do not lead into the home directory.
func startsPath(before string) bool {
	r, _ := utf8.DecodeLastRuneInString(before)
	return before == "" || !inName(r) && !strings.ContainsRune(`/\.~})`, r) ||
		opensPath.MatchString(before) && (strings.HasSuffix(before, "file:/") || !beforeHost.MatchString(before))
}

// endsName reports whether the last name of the home directory is over where
// after begins: /home/anna, /home/ann.old and /home/ann-2 are other
// directories, while the full stop in "it is in /home/ann." is punctuation.
func endsName(after string) bool {
	rest := strings.TrimLeft(after, "._-")
	r, _ := utf8.DecodeRuneInString(rest)
	if rest != after && (r == '/' || r == '\\') {
		return false
	}
	return rest == "" || !inName(r) && !strings.ContainsRune("~+@", r)
}

func inName(r rune) bool {
	return r == '_' || r == '-' || unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r)
}
