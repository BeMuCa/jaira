// Package worker reads what spawn.sh wrote down about the agents it started,
// and asks whoever runs one - Herdr, or Claude Code's background service - how
// it is doing.
//
// The start itself stays in the dispatcher role's spawn.sh, which carries what
// was learned about trust dialogs, places on the machine, parents and ports.
// Its record, one file per agent under the git common directory, is the only
// list there is: an agent without one was not started by jaira, and nothing
// here lists, reads or stops it.
package worker

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// Record is one agent spawn.sh started.
type Record struct {
	Pane   string // the tab's pane, or bg-<id> of a background session
	Ticket string // as it was handed to spawn.sh: see Handle
	Lane   string // worker, dispatch, or the one lane it was started on
	// Also are the other tickets the same agent carries, comma separated: one
	// string keeps a Record comparable. Records gives one Record per ticket.
	Also string
	// Started is the ticket the tab is labelled with, where that is not Ticket.
	Started  string
	Worktree string
	Herdr    string // hc, claude-bg, or the path of the herdr binary
	Since    time.Time
	// Parked is when close-tab.sh left its tab open for a give-back, zero for never.
	Parked time.Time
	// Shared: started with --no-worktree in the main checkout, where others work too.
	Shared bool
}

// Handle is the ticket's six characters. spawn.sh takes a handle in either case
// or a full id, and labels the tab with what it was given.
func (r Record) Handle() string { return ticket.Handle(strings.ToUpper(r.Ticket)) }

// ClaudeBG is what a record of a background session has in Herdr.
const ClaudeBG = "claude-bg"

// Starter is who runs the agent: herdr or claude-bg.
func (r Record) Starter() string {
	if r.Herdr == ClaudeBG {
		return ClaudeBG
	}
	return "herdr"
}

// Records reads the agents started in the repository whose git common
// directory is common, newest first. A record that names no pane or no ticket
// is left out: nothing can be asked about it.
func Records(common string) ([]Record, error) {
	dir := filepath.Join(common, "jaira", "panes")
	files, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	var out []Record
	for _, e := range files {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue // .<pane>.<pid>: close-tab.sh is writing it
		}
		f := filepath.Join(dir, e.Name())
		b, err := os.ReadFile(f)
		if errors.Is(err, os.ErrNotExist) {
			continue // reap.sh removes them at any moment
		}
		if err != nil {
			return nil, err
		}
		kv := map[string]string{}
		for _, l := range strings.Split(string(b), "\n") {
			if k, v, ok := strings.Cut(strings.TrimRight(l, "\r"), "="); ok {
				kv[k] = v
			}
		}
		r := Record{Pane: kv["pane"], Ticket: kv["ticket"], Lane: kv["lane"], Also: kv["also"], Worktree: kv["worktree"], Herdr: kv["herdr"], Shared: kv["shared"] == "1"}
		// server-<ID> is no terminal: server.sh writes it for reap.sh, for the
		// worktree of a ticket brought home from another machine.
		if r.Pane == "" || r.Ticket == "" || strings.HasPrefix(r.Pane, "server-") {
			continue
		}
		if s, err := strconv.ParseInt(kv["since"], 10, 64); err == nil {
			r.Since = time.Unix(s, 0)
		} else if st, err := os.Stat(f); err == nil {
			r.Since = st.ModTime().Truncate(time.Second) // written before since= was, which counts whole seconds
		}
		if s, err := strconv.ParseInt(kv["parked"], 10, 64); err == nil {
			r.Parked = time.Unix(s, 0)
		}
		out = append(out, perTicket(r)...)
	}
	slices.SortStableFunc(out, func(a, b Record) int {
		return cmp.Or(b.Since.Compare(a.Since), cmp.Compare(a.Pane, b.Pane))
	})
	return out, nil
}

// Agent is what its starter says about an agent, in Herdr's words.
type Agent string

const (
	Working Agent = "working"
	Idle    Agent = "idle"
	Blocked Agent = "blocked" // at a dialog only a person answers
	// Starting is a tab opened less than StartFor ago in which claude is not up yet: it
	// may still come.
	Starting Agent = "starting"
	Gone     Agent = "" // closed, ended, or the pane is somebody else's now
)

// StartFor is how long a tab without claude counts as one that is starting. spawn.sh
// itself waits forty seconds and leaves the tab open then.
const StartFor = 3 * time.Minute

// herdrHere is the Herdr this process runs in, for a record written before
// herdr= was: the rule of spawn.sh and reap.sh.
func herdrHere() string {
	if os.Getenv("HERDR_ENV") != "1" && os.Getenv("HC_TERMINAL_ID") != "" {
		if _, err := exec.LookPath(cmp.Or(os.Getenv("HC_BIN"), "hc")); err == nil {
			return "hc"
		}
	}
	return cmp.Or(os.Getenv("HERDR_BIN_PATH"), "herdr")
}

// Scripts is the directory with the dispatcher role's scripts.
type Scripts string

// askFor bounds one question. herdr-hc.sh and claude-bg.sh keep shorter bounds
// of their own; this is for a herdr binary that hangs.
const askFor = 45 * time.Second

// Call makes one herdr call at whoever runs r.
func (s Scripts) Call(ctx context.Context, r Record, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, askFor)
	defer cancel()
	name := cmp.Or(r.Herdr, herdrHere())
	switch name {
	case ClaudeBG:
		name, args = "bash", append([]string{filepath.Join(string(s), "claude-bg.sh")}, args...)
	case "hc":
		name, args = "bash", append([]string{filepath.Join(string(s), "herdr-hc.sh")}, args...)
	}
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.WaitDelay = time.Second
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		said := strings.TrimSpace(errOut.String() + "\n" + out.String())
		// Only these two say the pane is gone, hc's and old herdr's; not
		// command_not_found and the like.
		if strings.Contains(said, `"not_found"`) || strings.Contains(said, `"pane_not_found"`) || strings.Contains(said, `"tab_not_found"`) {
			return nil, ErrGone
		}
		return nil, fmt.Errorf("%s gave no answer: %w: %s", r.Starter(), err, said)
	}
	return out.Bytes(), nil
}

// ErrGone is a pane its starter does not know any more.
var ErrGone = errors.New("the agent is gone")

// Look asks how r is doing and returns the tab it is in. A pane id is handed
// out again after a restart of Herdr, so the tab has to carry the label
// spawn.sh gave it: another one is somebody else's, and r is gone. The id of a
// background session is never given out twice, and a person may rename one, so
// there the name says nothing. An error
// means nobody answered, which says nothing about the agent.
func (s Scripts) Look(ctx context.Context, r Record) (state Agent, tab string, err error) {
	b, err := s.Call(ctx, r, "pane", "get", r.Pane)
	if errors.Is(err, ErrGone) {
		return Gone, "", nil
	}
	if err != nil {
		return Gone, "", err
	}
	var p struct {
		Result struct {
			Pane struct {
				Tab    string `json:"tab_id"`
				Agent  string `json:"agent"`
				Status string `json:"agent_status"`
			} `json:"pane"`
		} `json:"result"`
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return Gone, "", fmt.Errorf("%s answered something else than JSON: %w", r.Starter(), err)
	}
	pane := p.Result.Pane
	if pane.Tab == "" {
		return Gone, "", nil
	}
	if r.Herdr != ClaudeBG {
		b, err = s.Call(ctx, r, "tab", "get", pane.Tab)
		if errors.Is(err, ErrGone) {
			return Gone, "", nil
		}
		if err != nil {
			return Gone, "", err
		}
		var t struct {
			Result struct {
				Tab struct {
					Label string `json:"label"`
				} `json:"tab"`
			} `json:"result"`
		}
		if err := json.Unmarshal(b, &t); err != nil {
			return Gone, "", fmt.Errorf("%s answered something else than JSON: %w", r.Starter(), err)
		}
		if t.Result.Tab.Label != cmp.Or(r.Started, r.Ticket)+"/"+r.Lane {
			return Gone, "", nil
		}
	}
	if pane.Agent == "" || pane.Agent == "-" {
		if age := time.Since(r.Since); age >= 0 && age < StartFor && r.Herdr != ClaudeBG {
			return Starting, pane.Tab, nil
		}
		return Gone, pane.Tab, nil // the tab is open, claude in it has ended
	}
	switch pane.Status {
	case "blocked":
		return Blocked, pane.Tab, nil
	case "working":
		return Working, pane.Tab, nil
	}
	return Idle, pane.Tab, nil
}

// cacheFor is how long the prompt cache of a worker lasts after its last answer:
// JAIRA_CACHE_WINDOW in seconds, as close-tab.sh reads it, else an hour.
func cacheFor() time.Duration {
	if n, err := strconv.Atoi(os.Getenv("JAIRA_CACHE_WINDOW")); err == nil && n >= 0 {
		return time.Duration(n) * time.Second
	}
	return time.Hour
}

// Warm says whether an agent whose turn is over still has its prompt cache. Since when
// it is idle only Herdr App knows; elsewhere it is when the worker parked its tab.
// Known by neither, it is cold.
func (s Scripts) Warm(ctx context.Context, r Record) bool {
	since := r.Parked
	if b, err := s.Call(ctx, r, "pane", "get", r.Pane); err == nil {
		var p struct {
			Result struct {
				Pane struct {
					Ms int64 `json:"status_ms"`
				} `json:"pane"`
			} `json:"result"`
		}
		if json.Unmarshal(b, &p) == nil && p.Result.Pane.Ms > 0 {
			if at := time.UnixMilli(p.Result.Pane.Ms); at.After(since) {
				since = at
			}
		}
	}
	return !since.IsZero() && time.Since(since) < cacheFor()
}

// Busy is what busy.sh says still runs in the worktree, "" for nothing.
func (s Scripts) Busy(ctx context.Context, worktree string) string {
	ctx, cancel := context.WithTimeout(ctx, askFor)
	defer cancel()
	out, _ := exec.CommandContext(ctx, "bash", filepath.Join(string(s), "busy.sh"), worktree).Output()
	return strings.TrimSpace(string(out))
}

// Tail is the last n lines the agent's terminal shows, as plain text. A run of
// empty lines counts as one: a screen claude has not filled yet is mostly those.
func (s Scripts) Tail(ctx context.Context, r Record, n int) ([]string, error) {
	b, err := s.Call(ctx, r, "pane", "read", r.Pane, "--lines", strconv.Itoa(n))
	if err != nil {
		return nil, err
	}
	lines := slices.CompactFunc(Screen(b), func(a, b string) bool { return a == "" && b == "" })
	return lines[max(0, len(lines)-n):], nil
}

// Stop ends the agent by closing its tab, or its background session.
func (s Scripts) Stop(ctx context.Context, r Record, tab string) error {
	_, err := s.Call(ctx, r, "tab", "close", tab)
	if errors.Is(err, ErrGone) {
		return nil
	}
	return err
}

// Type types one line into the agent's terminal and presses Enter. A background session
// takes none.
func (s Scripts) Type(ctx context.Context, r Record, line string) error {
	if r.Herdr == ClaudeBG {
		return errors.New("nothing can be typed into a background session")
	}
	if _, err := s.Call(ctx, r, "pane", "send-text", r.Pane, line); err != nil {
		return err
	}
	time.Sleep(time.Second) // as spawn.sh: an Enter that comes too soon is lost
	_, err := s.Call(ctx, r, "pane", "send-keys", r.Pane, "enter")
	return err
}

// perTicket is r once for each ticket it carries, the one it was started on
// first: whoever looks for the worker of a ticket finds it under every one.
func perTicket(r Record) []Record {
	out := []Record{r}
	if r.Also == "" {
		return out
	}
	all := append([]string{r.Ticket}, strings.Split(r.Also, ",")...)
	for i := 1; i < len(all); i++ {
		c := r
		c.Started, c.Ticket, c.Also = r.Ticket, all[i], strings.Join(slices.Delete(slices.Clone(all), i, i+1), ",")
		out = append(out, c)
	}
	return out
}
