package cli

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/BeMuCa/jaira/core/ticket"
)

// namedTesting puts a testing lane with this content on a named board.
func (st *staleSetup) namedTesting(t *testing.T, board string, content []byte) string {
	t.Helper()
	lanes := filepath.Join(st.dir, ticket.DirName, "boards", board, "lanes")
	if err := os.MkdirAll(lanes, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(lanes, "testing.md")
	mustWrite(t, p, content)
	mustWrite(t, filepath.Join(lanes, "order"), []byte("testing\n"))
	return p
}

func withLine(b []byte, line string) []byte {
	return []byte(string(b) + "\n" + line + "\n")
}

// withoutCRs drops the line ends git apply chose: with core.autocrlf=true, the
// usual setting on Windows, it writes an LF lane back with CRLF. jaira takes
// such a lane for the shipped version all the same (lane.Origin ignores line
// ends), so nobody is told again that it is behind.
func withoutCRs(b []byte) string { return strings.ReplaceAll(string(b), "\r\n", "\n") }

// An edited lane is named with its board and the command that shows what is
// new, on every board, in a real run and in a dry one, and never written.
func TestUpdateLanesNamesAnEditedLaneThatMissesANewerVersion(t *testing.T) {
	for _, args := range [][]string{{"--lanes"}, {"--lanes", "--dry-run"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			st := newStaleSetup(t)
			edited := withLine(st.laneOld, "mine")
			mustWrite(t, st.lan, edited)
			video := st.namedTesting(t, "video", edited)

			out, err := runUpdate(t, st.dir, args...)
			if exitCode(err) != ExitValidation {
				t.Fatalf("exit = %d (%v), want %d\n%s", exitCode(err), err, ExitValidation, out)
			}
			for _, want := range []string{
				"skipped " + st.lan + " (lane testing of board default was edited here, and a newer version ships; 'jaira lanes diff testing' shows what it changes)",
				"skipped " + video + " (lane testing of board video was edited here, and a newer version ships; 'jaira lanes diff testing --board video' shows what it changes)",
			} {
				if !hasLine(setupOutput(out), want) {
					t.Errorf("output lacks %q:\n%s", want, out)
				}
			}
			for _, p := range []string{st.lan, video} {
				if string(mustRead(t, p)) != string(edited) {
					t.Errorf("%s was written", p)
				}
			}
		})
	}
}

// An edited lane with nothing newer to take over is no news: no line, no
// exit 3, and nothing on the first command after an upgrade.
func TestAnEditedLaneOfTheCurrentVersionIsNotMentioned(t *testing.T) {
	st := newStaleSetup(t)
	edited := withLine(shippedLane(t, "testing"), "mine")
	mustWrite(t, st.lan, edited)
	video := st.namedTesting(t, "video", edited)
	for _, args := range [][]string{{"--lanes", "--dry-run"}, {"--lanes"}} {
		out, err := runUpdate(t, st.dir, args...)
		if err != nil {
			t.Fatalf("update %v: %v\n%s", args, err, out)
		}
		if setup := setupOutput(out); strings.Contains(setup, "testing") || !strings.Contains(setup, " 0 skipped") {
			t.Errorf("update %v mentions the lane:\n%s", args, setup)
		}
	}
	st.upgrade(t)
	_, stderr := captureStdio(t, func() { runCLI(t, st.dir, "list") })
	if strings.Contains(stderr, "testing") {
		t.Errorf("the first command after an upgrade mentions the lane:\n%s", stderr)
	}
	for _, p := range []string{st.lan, video} {
		if string(mustRead(t, p)) != string(edited) {
			t.Errorf("%s was written", p)
		}
	}
}

// 'jaira lanes diff' prints the same patch whether the copy was edited or not,
// and git apply takes it as it is, from the repository root. The apply runs on
// the unedited copy: whether an edit is in the way of a hunk is git's to say.
func TestLanesDiffIsThePatchToTheShippedVersion(t *testing.T) {
	for _, board := range []string{"", "video"} {
		t.Run("board "+board, func(t *testing.T) {
			st := newStaleSetup(t)
			path, args := st.lan, []string{"lanes", "diff", "testing"}
			if board != "" {
				path, args = st.namedTesting(t, board, st.laneOld), append(args, "--board", board)
			}
			patch, err := runCLI(t, st.dir, args...)
			if err != nil || patch == "" {
				t.Fatalf("lanes diff: %v\n%s", err, patch)
			}
			mustWrite(t, path, withLine(st.laneOld, "mine"))
			if edited, err := runCLI(t, st.dir, args...); err != nil || edited != patch {
				t.Errorf("the edit changed the patch (%v):\n%s", err, edited)
			}
			mustWrite(t, path, st.laneOld)
			apply := exec.Command("git", "apply")
			apply.Dir, apply.Stdin = st.dir, strings.NewReader(patch)
			if out, err := apply.CombinedOutput(); err != nil {
				t.Fatalf("git apply: %v\n%s\n%s", err, out, patch)
			}
			if withoutCRs(mustRead(t, path)) != string(shippedLane(t, "testing")) {
				t.Errorf("git apply did not bring the lane to the shipped version")
			}
			if out, err := runUpdate(t, st.dir, "--lanes"); err != nil {
				t.Errorf("update still names the lane after taking the change over: %v\n%s", err, out)
			}

			raw, err := runCLI(t, st.dir, append(args, "--json")...)
			if err != nil {
				t.Fatal(err)
			}
			var m map[string]any
			if err := json.Unmarshal([]byte(raw), &m); err != nil {
				t.Fatalf("%v\n%s", err, raw)
			}
			if m["newer"] != false || m["diff"] != "" || m["board"] != board {
				t.Errorf("after taking the change over: %v", m)
			}
		})
	}
}

func TestLanesDiffRefusesWhatItCannotCompare(t *testing.T) {
	st := newStaleSetup(t)
	mustWrite(t, filepath.Join(filepath.Dir(st.lan), "mine.md"), []byte("---\nid: mine\nname: Mine\nafter: todo\n---\n"))
	for _, args := range [][]string{{"nosuch"}, {"mine"}, {"testing", "--board", "nosuch"}, {"testing", "--board", "../x"}} {
		if out, err := runCLI(t, st.dir, append([]string{"lanes", "diff"}, args...)...); exitCode(err) != ExitUsage {
			t.Errorf("lanes diff %v: exit %d, want %d\n%s", args, exitCode(err), ExitUsage, out)
		}
	}
}

// The command printed on stderr takes the change over from any directory, for
// a lane with either line end and dashes in it, whatever the person's git config
// does to diffs. On Windows it runs in PowerShell, which re-encodes pipes.
func TestLanesDiffPrintsACommandThatWorksAnywhere(t *testing.T) {
	for _, crlf := range []bool{false, true} {
		t.Run(fmt.Sprintf("crlf %v", crlf), func(t *testing.T) {
			st := newStaleSetup(t)
			mustWrite(t, filepath.Join(st.home, ".gitconfig"), []byte("[diff]\n\tcontext = 0\n\tnoprefix = true\n\tmnemonicPrefix = true\n[color]\n\tui = always\n[core]\n\tattributesFile = ~/attributes\n"))
			mustWrite(t, filepath.Join(st.home, "attributes"), []byte("*.md -diff\n"))
			odd := filepath.Join(t.TempDir(), "a b it's")
			if err := os.Rename(st.dir, odd); err != nil {
				t.Fatal(err)
			}
			st.lan, st.dir = strings.Replace(st.lan, st.dir, odd, 1), odd
			// The first command here refreshes the moved board; the next leaves the lane alone.
			if out, err := runCLI(t, st.dir, "list"); err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			ends := func(b []byte) []byte {
				if crlf {
					return toCRLF(b)
				}
				return b
			}
			mustWrite(t, st.lan, ends(st.laneOld))
			var patch string
			_, stderr := captureStdio(t, func() { patch, _ = runCLI(t, st.dir, "lanes", "diff", "testing") })
			if !strings.Contains(patch, "—") {
				t.Fatal("the patch has no dash, so it shows nothing about encoding")
			}
			_, line, ok := strings.Cut(stderr, "keep your edits: ")
			if !ok {
				t.Fatalf("no command on stderr:\n%s", stderr)
			}
			apply := exec.Command("sh", "-c", line)
			if runtime.GOOS == "windows" {
				apply = exec.Command("powershell", "-NoProfile", "-Command", line)
			}
			apply.Dir = t.TempDir()
			if out, err := apply.CombinedOutput(); err != nil {
				t.Fatalf("%s: %v\n%s", line, err, out)
			}
			got := string(mustRead(t, st.lan))
			if !crlf {
				got = withoutCRs([]byte(got))
			}
			if got != string(ends(shippedLane(t, "testing"))) {
				t.Error("the lane is not the shipped version afterwards")
			}
			if _, file, _ := strings.Cut(line, " apply "); strings.HasPrefix(file, `"`+filepath.ToSlash(st.dir)) {
				t.Errorf("the patch file lies in the repository: %s", file)
			}
		})
	}
}

// The patch is shown even where it cannot be kept: the directory cannot be made,
// or the file in it cannot be written. No command is printed then, since the
// file it names may be missing or hold an older patch.
func TestLanesDiffShowsThePatchItCannotKeep(t *testing.T) {
	for _, blocked := range []string{"the directory", "the file"} {
		t.Run(blocked, func(t *testing.T) {
			st := newStaleSetup(t)
			want, err := runCLI(t, st.dir, "lanes", "diff", "testing")
			if err != nil || want == "" {
				t.Fatalf("lanes diff: %v\n%s", err, want)
			}
			s, err := ticket.Discover(st.dir)
			if err != nil {
				t.Fatal(err)
			}
			dir := filepath.Join(s.StateDir(), "lanes-diff")
			if err := os.RemoveAll(dir); err != nil {
				t.Fatal(err)
			}
			if blocked == "the directory" {
				mustWrite(t, dir, []byte("in the way"))
			} else if err := os.MkdirAll(filepath.Join(dir, "default.testing.patch", "in the way"), 0o755); err != nil {
				t.Fatal(err)
			}

			var out string
			_, stderr := captureStdio(t, func() { out, err = runCLI(t, st.dir, "lanes", "diff", "testing") })
			if err != nil || out != want {
				t.Errorf("err %v, patch:\n%s", err, out)
			}
			if !strings.Contains(stderr, "could not be kept") || strings.Contains(stderr, "git -C") {
				t.Errorf("stderr:\n%s", stderr)
			}

			_, stderr = captureStdio(t, func() { out, err = runCLI(t, st.dir, "lanes", "diff", "testing", "--json") })
			var m map[string]any
			if err != nil || json.Unmarshal([]byte(out), &m) != nil {
				t.Fatalf("--json: %v\n%s", err, out)
			}
			if m["diff"] != want || m["patch_file"] != "" || !strings.Contains(stderr, "could not be kept") {
				t.Errorf("--json: %v\nstderr: %s", m, stderr)
			}
		})
	}
}

func TestOneStrayLineEndDoesNotTurnThePatch(t *testing.T) {
	for in, want := range map[string]bool{"": false, "a\nb\nc\n": false, "a\r\nb\nc\n": false, "a\r\nb\r\nc\n": true, "a\r\nb\r\n": true} {
		if got := mostlyCRLF([]byte(in)); got != want {
			t.Errorf("mostlyCRLF(%q) = %v, want %v", in, got, want)
		}
	}
}
