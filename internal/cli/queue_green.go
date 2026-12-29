package cli

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gitwt"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// checkKinds are the kinds of run that only say yes or no. Every other one may
// leave something behind - a binary, node_modules, a film - that is missing in
// the next worktree, so it always runs.
var checkKinds = map[string]bool{"suite": true, "browser": true}

// checkEnv are the variables that change what a check finds, whatever the
// project. A board adds its own in .jaira/tests-env, one name per line.
var checkEnv = []string{
	"CI", "TZ", "LANG", "LC_ALL",
	"CGO_ENABLED", "GOARCH", "GODEBUG", "GOEXPERIMENT", "GOFLAGS", "GOMAXPROCS", "GOOS", "GOTOOLCHAIN", "GOWORK",
	"NODE_ENV", "NODE_OPTIONS", "NODE_PATH",
}

var (
	envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	hidden  = regexp.MustCompile(`(?m)^[Sa-z] `)
)

var hostname = os.Hostname // a test is on another machine with it

// stand is what a check ran on. Two with the same key are the same check.
type stand struct{ key, commit, files, machine string }

// checkStand is what the command args would run on now. Without a key its result
// holds for nobody else, and why says the reason, "" outside a repository.
func checkStand(args []string) (s stand, why string) {
	abs, err := filepath.Abs(g.dir)
	if err == nil {
		abs, err = filepath.EvalSymlinks(abs) // the tree the command really runs in
	}
	if err != nil {
		return stand{}, err.Error()
	}
	top := gitwt.Top(abs)
	if top == "" {
		return stand{}, ""
	}
	git := func(args ...string) (string, error) {
		c := exec.Command("git", args...)
		c.Dir = top
		out, err := c.Output()
		return strings.TrimSpace(string(out)), err
	}
	commit, err := git("rev-parse", "--verify", "-q", "HEAD")
	if err != nil {
		return stand{}, "" // no commit yet
	}
	status := []string{"--no-optional-locks", "status", "--porcelain", "--untracked-files=normal",
		"--ignore-submodules=none", "--", ":/"}
	// Every list that may be meant: those of the tree itself, whether or not it
	// holds a board, and that of the board its tickets are on.
	roots := []string{top}
	for d := abs; d != top; d = filepath.Dir(d) {
		roots = append(roots, d)
	}
	switch board, err := ticket.Discover(abs); {
	case errors.Is(err, ticket.ErrNoStore):
	case err != nil:
		return stand{}, err.Error()
	default:
		roots = append(roots, board.Root)
		// jaira writes the ticket files itself, on every move of a ticket.
		if in, err := filepath.Rel(top, board.WorkTree()); err == nil && filepath.IsLocal(in) {
			status = append(status, ":(exclude,top,literal)"+filepath.ToSlash(filepath.Join(in, ticket.DirName, "tickets")))
		}
	}
	names := slices.Clone(checkEnv)
	for _, root := range roots {
		more, err := settings.TestsEnv(root)
		if err != nil {
			return stand{}, err.Error()
		}
		for _, n := range more {
			if !envName.MatchString(n) {
				return stand{}, fmt.Sprintf("%q in .jaira/tests-env is no name of a variable", n)
			}
		}
		names = append(names, more...)
	}
	changed, err := git(status...)
	if err != nil {
		return stand{}, "git status failed: " + err.Error()
	}
	if changed != "" {
		return stand{}, "the working tree has uncommitted changes"
	}
	// S and a small letter are files whose changes git was told not to show.
	listed, err := git("ls-files", "-v")
	if err != nil {
		return stand{}, "git ls-files failed: " + err.Error()
	}
	if hidden.MatchString(listed) {
		return stand{}, "git is told to hide changes of some files (git ls-files -v)"
	}
	if hasInput(os.Stdin) {
		return stand{}, "it is given input, which nobody compares (</dev/null gives it none)"
	}
	host, err := hostname()
	if err != nil {
		return stand{}, err.Error()
	}
	env := map[string]string{}
	for _, n := range names {
		if v, ok := os.LookupEnv(n); ok {
			env[n] = v
		}
	}
	rel, err := filepath.Rel(top, abs)
	if err != nil {
		return stand{}, err.Error()
	}
	files, why := argFiles(top, abs, args)
	if why != "" {
		return stand{}, why
	}
	tools := []string{}
	for _, tool := range [][]string{
		{"go", "env", "GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS", "GOEXPERIMENT"},
		{"node", "--version"},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		c := exec.CommandContext(ctx, tool[0], tool[1:]...)
		c.WaitDelay = time.Second // for what it started
		// Asked as the command would find it: go.mod, a go.work above, the go
		// env file and .nvmrc choose the version there.
		c.Dir = abs
		out, err := c.Output()
		cancel()
		if err != nil && !errors.Is(err, exec.ErrNotFound) { // not installed is an answer
			return stand{}, tool[0] + " does not say its version: " + err.Error()
		}
		tools = append(tools, string(out))
	}
	b, err := json.Marshal([]any{
		cmp.Or(gitwt.MainCheckout(top), top), rel, args, files, commit,
		host, runtime.GOOS, runtime.GOARCH, tools, env,
	})
	if err != nil {
		return stand{}, err.Error()
	}
	sum := sha256.Sum256(b)
	return stand{key: hex.EncodeToString(sum[:]), commit: commit, files: files, machine: host}, ""
}

// notPlain is an argument that is more than a name, a flag or a pattern: a line
// for a shell or another interpreter, or something one of them expands. Where it
// leads nobody here can say.
var notPlain = regexp.MustCompile("^-[A-Za-z]{0,3}c$|[\\s;&<>'\"`\\\\]|\\$[A-Za-z_{(@*0-9]")

// leadsOut is a path in an argument that may leave the working tree: absolute,
// upwards, of a home folder, or behind an @.
var leadsOut = regexp.MustCompile(`(^|=|,|^-[A-Za-z])(/|~|@)|:(/[^/]|~|@)|(^|[=,:/]|^-[A-Za-z])\.\.(/|$)`)

// argFiles is the hash of every file args name: a script in a temporary folder
// is no part of the commit, and it changes between two runs. why says that one
// of args may lead out of the working tree at top, where neither its commit nor
// its changes say what runs; what is not understood counts as that. dir is the
// folder of the command, and both are free of links.
func argFiles(top, dir string, args []string) (files, why string) {
	sums := map[string]string{}
	for i, arg := range args {
		if i > 0 && notPlain.MatchString(arg) {
			return "", fmt.Sprintf("%.40q may lead anywhere; only a plain command is kept, so put a line for a shell into a script", arg)
		}
		_, value, _ := strings.Cut(arg, "=")
		names := []string{arg, value}
		if len(arg) > 2 && arg[0] == '-' && arg[1] != '-' {
			names = append(names, arg[2:])
		}
		named := false // one of names is a file, or the null device
		for _, name := range names {
			if name == "" {
				continue
			}
			p := name
			if !filepath.IsAbs(p) {
				p = filepath.Join(dir, p)
			}
			fi, err := os.Stat(p)
			switch {
			case name == os.DevNull:
				named = true
			case err == nil && fi.Mode().IsRegular():
				f, err := os.Open(p)
				if err != nil {
					return "", err.Error()
				}
				h := sha256.New()
				_, err = io.Copy(h, f)
				f.Close()
				if err != nil {
					return "", err.Error()
				}
				sums[name], named = hex.EncodeToString(h.Sum(nil)), true
			case err == nil && !fi.IsDir():
				return "", name + " on its command line is no file that can be compared"
			case !filepath.IsAbs(name) && !within(top, p):
				return "", name + " on its command line is outside this working tree; run it from there"
			}
		}
		if !named && (filepath.IsAbs(arg) || filepath.IsAbs(value) || leadsOut.MatchString(arg)) {
			return "", arg + " on its command line may lead out of this working tree; run it from the folder it tests"
		}
	}
	return fmt.Sprint(sums), "" // sorted by name
}

// within says that p, or the last folder above it that exists, belongs to the
// working tree at top, and to no other one inside it.
func within(top, p string) bool {
	for {
		if real, err := filepath.EvalSymlinks(p); err == nil {
			if fi, err := os.Stat(real); err != nil || !fi.IsDir() {
				real = filepath.Dir(real)
			}
			return gitwt.Top(real) == top
		}
		up := filepath.Dir(p)
		if up == p {
			return false
		}
		p = up
	}
}

// hasInput says that something but a terminal or the null device feeds f.
func hasInput(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice != 0 {
		return false
	}
	return !fi.Mode().IsRegular() || fi.Size() > 0
}
