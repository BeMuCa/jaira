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
	files, err := argFiles(abs, args)
	if err != nil {
		return stand{}, err.Error()
	}
	tools := []string{}
	for _, tool := range [][]string{
		{"go", "env", "GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS", "GOEXPERIMENT"},
		{"node", "--version"},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
		c := exec.CommandContext(ctx, tool[0], tool[1:]...)
		c.WaitDelay = time.Second // for what it started
		c.Dir = abs               // .nvmrc chooses the version
		// The one installed, without a download: another that go.mod asks for
		// is part of the commit.
		c.Env = append(os.Environ(), "GOTOOLCHAIN=local")
		out, _ := c.Output() // not installed, or failing, is so the next time too
		late := ctx.Err() != nil
		cancel()
		if late {
			return stand{}, tool[0] + " does not say its version"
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

// argFiles is the hash of every file args name, --flag=file too: a script in a
// temporary folder is no part of the commit, and it changes between two runs.
func argFiles(dir string, args []string) (string, error) {
	sums := map[string]string{}
	for _, a := range args {
		_, value, _ := strings.Cut(a, "=")
		for _, name := range []string{a, value} {
			p := name
			if !filepath.IsAbs(p) {
				p = filepath.Join(dir, p)
			}
			if fi, err := os.Stat(p); name == "" || err != nil || !fi.Mode().IsRegular() {
				continue
			}
			f, err := os.Open(p)
			if err != nil {
				return "", err
			}
			h := sha256.New()
			_, err = io.Copy(h, f)
			f.Close()
			if err != nil {
				return "", err
			}
			sums[name] = hex.EncodeToString(h.Sum(nil))
		}
	}
	return fmt.Sprint(sums), nil // sorted by name
}

// hasInput says that something but a terminal or the null device feeds f.
func hasInput(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice != 0 {
		return false
	}
	return !fi.Mode().IsRegular() || fi.Size() > 0
}
