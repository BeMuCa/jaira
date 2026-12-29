package cli

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/gitwt"
	"github.com/BeMuCa/jaira/core/ticket"
)

// checkKinds are the kinds of run that only say yes or no. Every other one may
// leave something behind - a binary, node_modules, a film - that is missing in
// the next worktree, so it always runs.
var checkKinds = map[string]bool{"suite": true, "browser": true}

// checkEnv are the variables that change what a check finds, whatever the
// project. A project adds its own in .jaira/tests-env, one name per line.
var checkEnv = []string{
	"CI", "TZ", "LANG", "LC_ALL", "GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE",
	"CGO_ENABLED", "GOARCH", "GODEBUG", "GOEXPERIMENT", "GOFLAGS", "GOMAXPROCS", "GOOS", "GOTOOLCHAIN", "GOWORK",
	"NODE_ENV", "NODE_OPTIONS", "NODE_PATH",
}

var (
	envName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	hidden  = regexp.MustCompile(`(?m)^([Sa-z] |. 160000 )`)
)

var hostname = os.Hostname // a test is on another machine with it

// stand is what a check ran on. Two with the same key are the same check.
type stand struct{ key, commit, machine string }

// checkStand is what the command args would run on now. Without a key its result
// holds for nobody else, and why says the reason, "" when .jaira/tests-once in the
// folder of the command does not list it: then nobody expects it to be kept.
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
		c.Dir = abs
		// Its variables choose another repository or another answer.
		c.Env = slices.DeleteFunc(os.Environ(), func(v string) bool { return strings.HasPrefix(strings.ToUpper(v), "GIT_") })
		out, err := c.Output()
		return strings.TrimSpace(string(out)), err
	}
	commit, err := git("rev-parse", "--verify", "-q", "HEAD")
	if err != nil {
		return stand{}, "" // no commit yet
	}
	// Whoever lists a command says that it tests this tree and nothing else.
	listed, _ := committed(git, abs, "tests-once")
	if !slices.ContainsFunc(listed, func(line string) bool {
		return slices.Equal(strings.Fields(line), args)
	}) {
		return stand{}, ""
	}
	names := slices.Clone(checkEnv)
	more, err := committed(git, abs, "tests-env")
	if err != nil {
		return stand{}, err.Error()
	}
	for _, n := range more {
		if !envName.MatchString(n) {
			return stand{}, fmt.Sprintf("%q in .jaira/tests-env is no name of a variable", n)
		}
		names = append(names, n)
	}
	// jaira writes the ticket files itself, on every move of a ticket.
	changed, err := git("--no-optional-locks", "status", "--porcelain", "--untracked-files=normal",
		"--", ":/", ":(exclude)"+ticket.DirName+"/tickets")
	if err != nil {
		return stand{}, "git status failed: " + err.Error()
	}
	if changed != "" {
		return stand{}, "the working tree has uncommitted changes"
	}
	// S and a small letter are files whose changes git was told not to show, and
	// 160000 is a submodule, whose own state git tells only in part.
	files, err := git("ls-files", "-v", "-s", "--", ":/")
	if err != nil {
		return stand{}, "git ls-files failed: " + err.Error()
	}
	if hidden.MatchString(files) {
		return stand{}, "git does not show every change here: the tree has a submodule, or files it was told to hide (git ls-files -v)"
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
		cmp.Or(gitwt.MainCheckout(top), top), rel, args, commit,
		host, runtime.GOOS, runtime.GOARCH, tools, env,
	})
	if err != nil {
		return stand{}, err.Error()
	}
	sum := sha256.Sum256(b)
	return stand{key: hex.EncodeToString(sum[:]), commit: commit, machine: host}, ""
}

// committed is what the file name in .jaira of the folder abs holds on HEAD, one
// entry per line, blank lines and # comments left out; none without the file. One
// that is there in any other way - a link, ignored by git - is an error.
func committed(git func(...string) (string, error), abs, name string) (entries []string, err error) {
	path := ticket.DirName + "/" + name
	entry, err := git("ls-tree", "HEAD", path)
	if err != nil {
		return nil, fmt.Errorf("git ls-tree failed: %w", err)
	}
	if _, err := os.Lstat(filepath.Join(abs, path)); entry == "" && errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if !strings.HasPrefix(entry, "100") {
		return nil, errors.New(path + " is no plain file of this commit")
	}
	text, err := git("show", "HEAD:./"+path)
	if err != nil {
		return nil, fmt.Errorf("git show failed: %w", err)
	}
	for _, line := range strings.Split(strings.TrimPrefix(text, "\uFEFF"), "\n") {
		if line = strings.TrimSpace(line); line != "" && !strings.HasPrefix(line, "#") {
			entries = append(entries, line)
		}
	}
	return entries, nil
}

// hasInput says that something but a terminal or the null device feeds f.
func hasInput(f *os.File) bool {
	fi, err := f.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice != 0 {
		return false
	}
	return !fi.Mode().IsRegular() || fi.Size() > 0
}
