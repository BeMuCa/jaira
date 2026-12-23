package ticket

import (
	"os"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// hideHome replaces the home directory of whoever runs jaira with ~ in what a
// command wrote into d. A ticket is public the moment it is on its ref, and an
// absolute path carries the person's user name.
//
// before is the document as it stood before the command, nil for a new one.
// Only what is not in there yet is changed: rewriting a line nobody touched
// would turn one note into a diff over the whole ticket.
func hideHome(before []byte, d *Doc) error {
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
		from := key
		if key == FieldReviewVerdictGaps {
			// jaira's own copy of review-gaps, compared with it later: a line
			// that was left alone there has to be left alone here.
			from = FieldReviewGaps
		}
		was, _, _ := old.Scalar(from)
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

// HideHomeIn is what hideHome makes of one line of text, for a caller that
// writes past the store or compares its text with what a ticket carries.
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
	return h.replace(s, func(_, _ string) string { return "~" })
}

// inCommand is inText for text a person copies into a shell. A shell expands ~
// only at the start of an unquoted word; anywhere else — "~/a b", --out=~/x,
// ~:/mnt — it takes it literally, so $HOME stands there. Single quotes keep
// $HOME literal too and are closed around it.
func (h *home) inCommand(s string) string {
	const breaks = " \t\r;&|()<>`"
	return h.replace(s, func(before, after string) string {
		switch openQuote(before) {
		case '\'':
			return `'"$HOME"'`
		case '"':
			return "$HOME"
		}
		n := len(before)
		starts := n == 0 || strings.IndexByte(breaks, before[n-1]) >= 0 && (n == 1 || before[n-2] != '\\')
		ends := after == "" || strings.IndexByte(breaks+`/\`, after[0]) >= 0 && !strings.HasPrefix(after, `\ `)
		if starts && ends {
			return "~"
		}
		return "$HOME"
	})
}

// openQuote is the shell quote still open at the end of s, 0 for none. A
// parenthesis starts afresh: in "$(cat 'x')" the x is in single quotes. An
// apostrophe behind a letter is one in prose, as in don't, and opens nothing.
func openQuote(s string) byte {
	var quote byte
	var outer []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case quote == '\'':
			if c == '\'' {
				quote = 0
			}
		case c == '\\':
			i++
		case c == '"':
			quote ^= '"'
		case c == '(' && (quote == 0 || s[i-1] == '$'):
			outer, quote = append(outer, quote), 0
		case quote != 0:
		case c == ')' && len(outer) > 0:
			outer, quote = outer[:len(outer)-1], outer[len(outer)-1]
		case c == '\'':
			if r, _ := utf8.DecodeLastRuneInString(s[:i]); !unicode.IsLetter(r) {
				quote = c
			}
		}
	}
	return quote
}

// replace puts with's answer in place of every home directory in s that is a
// whole path start. with gets the text before and behind the match.
func (h *home) replace(s string, with func(before, after string) string) string {
	var out strings.Builder
	done := 0
	for _, m := range h.path.FindAllStringIndex(s, -1) {
		before, after := s[:m[0]], s[m[1]:]
		if startsPath(before) && endsName(after) {
			out.WriteString(s[done:m[0]] + with(before, after))
			done = m[1]
		}
	}
	return out.String() + s[done:]
}

// opensPath is text a path begins after although its last character could belong
// to a name or a longer path: a file URL (file:///home/ann, vscode://file/...),
// a doubled slash, a line break written as \n, a compiler flag (-I/home/ann),
// markdown emphasis, and the \\?\ in front of a long Windows path.
var opensPath = regexp.MustCompile(`(?:file://(?:localhost)?/?|://file/?|\\[nrt]|(?:^|[\s"'=\x60])-[A-Za-z]|` +
	`(?:^|[^\pL\pM\pN_./\\~})-])[_/]|\\\\\?\\)$`)

// startsPath reports whether a path can begin after before: /mnt/old/home/ann
// and ./home/ann do not lead into the home directory.
func startsPath(before string) bool {
	r, _ := utf8.DecodeLastRuneInString(before)
	return before == "" || !inName(r) && !strings.ContainsRune(`/\.~})`, r) || opensPath.MatchString(before)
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
