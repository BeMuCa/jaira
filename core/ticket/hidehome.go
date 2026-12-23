package ticket

import (
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// HideHome replaces the home directory of whoever runs jaira with ~ in what a
// command wrote into d. A ticket is public the moment it is on its ref, and an
// absolute path carries the person's user name.
//
// before is the document as it stood before the command, nil for a new one.
// Only what is not in there yet is changed: rewriting a line nobody touched
// would turn one note into a diff over the whole ticket.
//
// Store.Create and Store.Mutate call it; code that writes a ticket past the
// store has to call it itself.
func HideHome(before []byte, d *Doc) error {
	h := personsHome()
	if h == nil || !h.path.MatchString(d.String()) {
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
			if h.hideNew(was, items, h.inText) {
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
		hide := h.inText
		if key == FieldReviewCheck {
			hide = h.inCommand
		}
		was, _, _ := old.Scalar(key)
		lines := strings.Split(val, "\n")
		if h.hideNew(strings.Split(was, "\n"), lines, hide) {
			if err := d.SetScalar(key, strings.Join(lines, "\n")); err != nil {
				return err
			}
		}
	}
	lines := strings.Split(d.Body(), "\n")
	if h.hideNew(strings.Split(old.Body(), "\n"), lines, h.inText) {
		d.SetBody(strings.Join(lines, "\n"))
	}
	return nil
}

// HideHomeIn is what HideHome makes of one line of text, for a caller that
// compares what it was given with what a ticket already carries.
func HideHomeIn(text string) string {
	h := personsHome()
	if h == nil {
		return text
	}
	return h.inText(text)
}

// home finds one home directory in text, in every spelling it has.
type home struct{ path *regexp.Regexp }

func personsHome() *home {
	dir, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return newHome(dir)
}

// slashes is a separator as Windows paths carry it: either way round, and
// doubled where the path was escaped for JSON or a shell.
const slashes = `[\\/]+`

// newHome is nil for a directory that names nobody: none at all, a relative
// one, or the root.
func newHome(dir string) *home {
	segs := strings.FieldsFunc(dir, func(r rune) bool { return r == '/' || r == '\\' })
	for i, s := range segs {
		segs[i] = regexp.QuoteMeta(s)
	}
	switch {
	case len(dir) > 3 && dir[1] == ':' && len(segs) > 1:
		// C:\Users\ann, which Git Bash calls /c/Users/ann, Cygwin
		// /cygdrive/c/Users/ann and WSL /mnt/c/Users/ann.
		drive := dir[:1]
		return &home{regexp.MustCompile(`(?i)(?:` + drive + `:|/(?:mnt/|cygdrive/)?` + drive + `)` +
			slashes + strings.Join(segs[1:], slashes))}
	case strings.HasPrefix(dir, "/") && len(segs) > 0:
		// /home/ann, which Windows calls \\wsl.localhost\Ubuntu\home\ann when
		// it lies in WSL.
		return &home{regexp.MustCompile(`/` + strings.Join(segs, `/`) +
			`|(?i:[\\/]{2,}wsl(?:\.localhost|\$)` + slashes + `[^\\/\s]+)` + slashes + strings.Join(segs, slashes))}
	}
	return nil
}

// hideNew applies hide to every line of now that was does not hold, and
// reports whether that changed any. A checklist item counts by its text, so
// ticking an old one does not reword it.
func (h *home) hideNew(was, now []string, hide func(string) string) bool {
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
		if hidden := hide(l); hidden != l {
			now[i], changed = hidden, true
		}
	}
	return changed
}

// inText writes ~ for the home directory wherever a path starts with it.
func (h *home) inText(s string) string {
	return h.replace(s, func(before, _ string) (string, string) { return before, "~" })
}

// inCommand is inText for text a person copies into a shell. A shell expands ~
// only at the start of an unquoted word; anywhere else — "~/a b", --out=~/x,
// ~:/mnt — it would take it literally, so $HOME stands there.
func (h *home) inCommand(s string) string {
	const wordStart, wordEnd = " \t\r(<>;&|`{,", " \t\r)<>;&|`},./\\"
	return h.replace(s, func(before, after string) (string, string) {
		starts := before == "" || strings.ContainsRune(wordStart, rune(before[len(before)-1]))
		ends := after == "" || strings.ContainsRune(wordEnd, rune(after[0]))
		if starts && ends {
			return before, "~"
		}
		// Single quotes keep $HOME literal too, so it goes in front of them.
		if quoted, ok := strings.CutSuffix(before, "'"); ok &&
			(quoted == "" || strings.ContainsRune(wordStart, rune(quoted[len(quoted)-1]))) {
			return quoted, `"$HOME"'`
		}
		return before, "$HOME"
	})
}

// replace puts with's answer in place of every home directory in s that is a
// whole path start. with gets the text since the last replacement and the text
// behind the match, and returns the former with what to write after it.
func (h *home) replace(s string, with func(before, after string) (string, string)) string {
	var out strings.Builder
	done := 0
	for _, m := range h.path.FindAllStringIndex(s, -1) {
		if !startsPath(s[:m[0]]) || !endsName(s[m[1]:]) {
			continue
		}
		before, repl := with(s[done:m[0]], s[m[1]:])
		out.WriteString(before + repl)
		done = m[1]
	}
	return out.String() + s[done:]
}

// startsPath reports whether a path can begin after before: /mnt/old/home/ann
// and ./home/ann do not lead into the home directory. A file:// URL does.
func startsPath(before string) bool {
	if strings.HasSuffix(before, "file://") || strings.HasSuffix(before, "file:///") {
		return true
	}
	r, _ := utf8.DecodeLastRuneInString(before)
	return before == "" || !inName(r) && !strings.ContainsRune(`/\.~})`, r)
}

// endsName reports whether the last name of the home directory is over where
// after begins: /home/anna and /home/ann.old are other directories, while the
// full stop in "it is in /home/ann." is not part of the name.
func endsName(after string) bool {
	r, _ := utf8.DecodeRuneInString(strings.TrimLeft(after, "."))
	if strings.HasPrefix(after, ".") && (r == '/' || r == '\\') {
		return false
	}
	return strings.Trim(after, ".") == "" || !inName(r) && !strings.ContainsRune("~+@$", r)
}

func inName(r rune) bool {
	return r == '_' || r == '-' || unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsDigit(r)
}
