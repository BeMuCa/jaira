package cli

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/BeMuCa/jaira/core/gitwt"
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
type stand struct{ key, commit, machine string }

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
	output := func(dir, name string, args ...string) (string, error) {
		c := exec.Command(name, args...)
		c.Dir = dir
		out, err := c.Output()
		return strings.TrimSpace(string(out)), err
	}
	commit, err := output(top, "git", "rev-parse", "--verify", "-q", "HEAD")
	if err != nil {
		return stand{}, "" // no commit yet
	}
	// jaira writes the ticket files itself, on every move of a ticket.
	changed, err := output(top, "git", "--no-optional-locks", "status", "--porcelain", "--untracked-files=normal",
		"--ignore-submodules=none", "--", ":/", ":(exclude,top)"+ticket.DirName+"/tickets")
	if err != nil {
		return stand{}, "git status failed: " + err.Error()
	}
	if changed != "" {
		return stand{}, "the working tree has uncommitted changes"
	}
	if hasInput(os.Stdin) {
		return stand{}, "it is given input, which nobody compares (</dev/null gives it none)"
	}
	names, err := boardEnv(top)
	if err != nil {
		return stand{}, err.Error()
	}
	host, err := hostname()
	if err != nil {
		return stand{}, err.Error()
	}
	env := map[string]string{}
	for _, n := range append(names, checkEnv...) {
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
	// Where one is not installed or fails, it is so the next time too. In the
	// folder of the command: go.mod and .nvmrc choose the version.
	goes, _ := output(abs, "go", "env", "GOVERSION", "GOOS", "GOARCH", "CGO_ENABLED", "GOFLAGS", "GOEXPERIMENT")
	node, _ := output(abs, "node", "--version")
	b, err := json.Marshal([]any{
		cmp.Or(gitwt.MainCheckout(top), top), rel, args, files, commit,
		host, runtime.GOOS, runtime.GOARCH, goes, node, env,
	})
	if err != nil {
		return stand{}, err.Error()
	}
	sum := sha256.Sum256(b)
	return stand{key: hex.EncodeToString(sum[:]), commit: commit, machine: host}, ""
}

// argFiles is the hash of every file args name, --flag=file too: a script in a
// temporary folder is no part of the commit, and it changes between two runs.
func argFiles(dir string, args []string) (map[string]string, error) {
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
				return nil, err
			}
			h := sha256.New()
			_, err = io.Copy(h, f)
			f.Close()
			if err != nil {
				return nil, err
			}
			sums[name] = hex.EncodeToString(h.Sum(nil))
		}
	}
	return sums, nil
}

// hasInput says that something but a terminal or the null device feeds f.
func hasInput(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice != 0 {
		return false
	}
	return !fi.Mode().IsRegular() || fi.Size() > 0
}

// boardEnv is the names in .jaira/tests-env; blank lines and # comments are
// left out.
func boardEnv(top string) (names []string, err error) {
	b, err := os.ReadFile(filepath.Join(top, ticket.DirName, "tests-env"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for _, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l != "" && !strings.HasPrefix(l, "#") {
			names = append(names, l)
		}
	}
	return names, nil
}
