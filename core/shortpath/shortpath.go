// Package shortpath says when a change is too much for the short path
// (short-path: bugfix): too many lines, or a file this board never lets
// through with fewer checks.
package shortpath

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"github.com/BeMuCa/jaira/core/gitrepo"
	"github.com/BeMuCa/jaira/core/ticket"
)

// DefaultMaxLines is the limit of a board that names none.
const DefaultMaxLines = 100

// Rules is what a board's .jaira/bugfix says.
type Rules struct {
	// MaxLines is how many lines, added plus removed, a change may have
	// outside tests and generated files.
	MaxLines int
	never    []pattern
	extra    []pattern // generated files this board names itself
}

type pattern struct {
	text string
	re   *regexp.Regexp
}

// Path is where the board at root keeps its rules.
func Path(root string) string { return filepath.Join(root, ticket.DirName, "bugfix") }

// Load reads the rules of the board at root: "key: value" lines, blank lines
// and # comments left out. No file is the default. A line nobody can read is
// an error, never skipped: it may be the one that names a path.
func Load(root string) (Rules, error) {
	r := Rules{MaxLines: DefaultMaxLines}
	b, err := os.ReadFile(Path(root))
	if os.IsNotExist(err) {
		return r, nil
	}
	if err != nil {
		return r, err
	}
	for i, line := range strings.Split(strings.TrimPrefix(string(b), "\uFEFF"), "\n") {
		if line = strings.TrimSpace(line); line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, _ := strings.Cut(line, ":")
		value = strings.TrimSpace(value)
		bad := func(why string) error {
			return fmt.Errorf(".jaira/bugfix line %d, %q: %s", i+1, line, why)
		}
		switch strings.TrimSpace(key) {
		case "max-lines":
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 {
				return r, bad("max-lines is a whole number above 0")
			}
			r.MaxLines = n
		case "never", "generated":
			p, err := compile(value)
			if err != nil {
				return r, bad(err.Error())
			}
			if strings.TrimSpace(key) == "never" {
				r.never = append(r.never, p)
			} else {
				r.extra = append(r.extra, p)
			}
		default:
			return r, bad("the keys are max-lines, never and generated")
		}
	}
	return r, nil
}

// compile reads a path much as .gitignore does: from the repository root when
// it has a slash inside, at any depth when it has none, a folder with all that
// is in it, * within one name and ** across folders.
func compile(value string) (pattern, error) {
	p := strings.TrimRight(filepath.ToSlash(value), "/")
	anchored := strings.Contains(p, "/")
	if p = strings.TrimPrefix(path.Clean("/"+p), "/"); p == "" {
		return pattern{}, fmt.Errorf("a path is missing")
	}
	if strings.Contains(value, "..") {
		return pattern{}, fmt.Errorf("a path counts from the repository root and has no .. in it")
	}
	// Left as it stands, such a line would match nothing and nobody would know.
	if i := strings.IndexFunc(p, func(c rune) bool {
		return !unicode.IsLetter(c) && !unicode.IsMark(c) && !unicode.IsDigit(c) && !strings.ContainsRune("/._-+@*?", c)
	}); i >= 0 {
		return pattern{}, fmt.Errorf("one path a line, of letters, digits and / . _ - + @, with * and ? as wildcards: write ? for any other character, and no comment behind it")
	}
	var re strings.Builder
	re.WriteString("^")
	if !anchored {
		re.WriteString("(?:.*/)?")
	}
	for i := 0; i < len(p); {
		switch {
		case strings.HasPrefix(p[i:], "**/"):
			re.WriteString("(?:.*/)?")
			i += 3
		case strings.HasPrefix(p[i:], "**"):
			re.WriteString(".*")
			i += 2
		case p[i] == '*':
			re.WriteString("[^/]*")
			i++
		case p[i] == '?':
			re.WriteString("[^/]")
			i++
		default:
			j := i + 1
			for j < len(p) && p[j] != '*' && p[j] != '?' {
				j++
			}
			re.WriteString(regexp.QuoteMeta(p[i:j]))
			i = j
		}
	}
	re.WriteString("(?:/.*)?$")
	c, err := regexp.Compile(re.String())
	return pattern{text: value, re: c}, err
}

// notCounted are tests and generated files as most projects name them.
var notCounted = func() []pattern {
	var out []pattern
	for _, v := range []string{
		"*_test.*", "*.test.*", "*.spec.*", "*_spec.*", "test_*.py", "conftest.py", "*Test.java", "*Tests.cs",
		"test/", "tests/", "__tests__/", "spec/", "testdata/", "*.snap",
		"dist/", "vendor/", "node_modules/", "*.lock", "package-lock.json", "pnpm-lock.yaml", "go.sum",
		"*.min.js", "*.min.css", "*.map", "*.pb.go", "*_pb2.py", "*_generated.*", "*.generated.*", "*.sha256",
	} {
		p, err := compile(v)
		if err != nil {
			panic(err)
		}
		out = append(out, p)
	}
	return out
}()

func matching(ps []pattern, file string) (string, bool) {
	for _, p := range ps {
		if p.re.MatchString(file) {
			return p.text, true
		}
	}
	return "", false
}

// ownRules are the files the short path is decided by. A ticket that changes
// them would be judged by its own word.
var ownRules = regexp.MustCompile(`(?:^|/)\.jaira/(?:bugfix$|lanes/|boards/[^/]+/lanes/)`)

// Judge says why files are too much for the short path, "" when they are not.
// A path the board names counts whatever the file is, tests included.
func (r Rules) Judge(files []gitrepo.ChangedFile) string {
	lines := 0
	for _, f := range files {
		if ownRules.MatchString(f.Path) {
			return fmt.Sprintf("it changes %s, which decides what the short path leaves out", f.Path)
		}
		if rule, hit := matching(r.never, f.Path); hit {
			return fmt.Sprintf("it changes %s, and .jaira/bugfix says never: %s", f.Path, rule)
		}
		if _, skip := matching(notCounted, f.Path); skip {
			continue
		}
		if _, skip := matching(r.extra, f.Path); skip {
			continue
		}
		lines += f.Lines
	}
	if lines > r.MaxLines {
		return fmt.Sprintf("it changes %d lines without tests and generated files, and the limit is %d", lines, r.MaxLines)
	}
	return ""
}

// Outgrown judges ticket t's change as git at dir sees it, by the rules of
// the board at root. uncommitted takes the working tree along.
func Outgrown(root, dir string, t *ticket.Ticket, uncommitted bool) (string, error) {
	rules, err := Load(root)
	if err != nil {
		return "", err
	}
	files, err := (&gitrepo.Repo{Dir: dir}).ChangeOf(t, uncommitted)
	if err != nil {
		return "", err
	}
	return rules.Judge(files), nil
}
