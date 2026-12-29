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

var hostname = os.Hostname // a test is on another machine with it

// stand is what a check ran on. Two with the same key are the same check.
type stand struct{ key, commit, files, machine string }

// checkStand is what the command args would run on now. Without a key its result
// holds for nobody else, and why says the reason, "" outside a repository.
func checkStand(args []string) (s stand, why string) {
	abs, err := filepath.Abs(g.dir)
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
		names = append(names, more...)
	}
	changed, err := git(status...)
	if err != nil {
		return stand{}, "git status failed: " + err.Error()
	}
	if changed != "" {
		return stand{}, "the working tree has uncommitted changes"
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

// leadsAway is what in a shell line goes somewhere this process cannot follow: a
// variable, the output of a command, cd without a folder, a blank after a
// backslash. The $ that ends a pattern of go test -run is none of them.
var leadsAway = regexp.MustCompile("\\$[A-Za-z_{(@*0-9]|`|\\\\\\s|(^|[\\s;&|(])cd\\s*($|[;&|)-])")

// argPaths is every path arg may name: itself, the value of --flag=path, -Cpath,
// and each word of it, because it may be a line for a shell.
func argPaths(arg string) []string {
	seps := " \t\r\n'\"`;&|()<>=,{}"
	if runtime.GOOS != "windows" { // there it is part of a path
		seps += ":"
	}
	_, value, _ := strings.Cut(arg, "=")
	paths := append([]string{arg, value}, strings.FieldsFunc(arg, func(r rune) bool { return strings.ContainsRune(seps, r) })...)
	paths = append(paths, strings.FieldsFunc(arg, func(r rune) bool { return r == '\'' || r == '"' })...)
	for _, p := range paths {
		if len(p) > 2 && p[0] == '-' && p[1] != '-' {
			paths = append(paths, p[2:])
		}
	}
	return paths
}

// argFiles is the hash of every file args name: a script in a temporary folder
// is no part of the commit, and it changes between two runs. why says that args
// lead out of the working tree at top, where neither its commit nor its changes
// say what runs. dir is the folder of the command.
func argFiles(top, dir string, args []string) (files, why string) {
	home, _ := os.UserHomeDir()
	if real, err := filepath.EvalSymlinks(top); err == nil {
		top = real
	}
	sums := map[string]string{}
	for _, arg := range args {
		if m := leadsAway.FindString(arg); m != "" {
			return "", fmt.Sprintf("nobody can say where %q on its command line leads", strings.TrimSpace(m))
		}
		for _, name := range argPaths(arg) {
			p := strings.TrimSuffix(name, "/...") // of go: a folder and those below
			if p == "" || p == os.DevNull {
				continue
			}
			if p == "~" || strings.HasPrefix(p, "~/") {
				p = home + p[1:]
			}
			if !filepath.IsAbs(p) {
				p = filepath.Join(dir, p)
			}
			if real, err := filepath.EvalSymlinks(p); err == nil {
				p = real
			}
			in, err := filepath.Rel(top, p)
			inside := err == nil && filepath.IsLocal(in)
			if !inside && strings.ContainsAny(p, "*?[") {
				return "", name + " on its command line is outside this working tree"
			}
			fi, err := os.Stat(p)
			switch {
			case err != nil:
				if !inside {
					sums[name] = "missing"
				}
			case fi.IsDir():
				if !inside || gitwt.Top(p) != top {
					return "", name + " on its command line is outside this working tree; run it from there"
				}
			case fi.Mode().IsRegular():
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
				sums[name] = hex.EncodeToString(h.Sum(nil))
			}
		}
	}
	return fmt.Sprint(sums), "" // sorted by name
}

// hasInput says that something but a terminal or the null device feeds f.
func hasInput(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice != 0 {
		return false
	}
	return !fi.Mode().IsRegular() || fi.Size() > 0
}
