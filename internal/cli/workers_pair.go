package cli

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/remote"
	"github.com/BeMuCa/jaira/core/settings"
)

// pairRounds is how many times the pairing code is hashed: slow enough that the code
// cannot be searched for, fast enough to show at once.
const pairRounds = 200000

// pairCode is the short code both computers show for one pair of keys. It is the same
// whichever computer computes it, because the two fingerprints are sorted first.
// A person compares it on both screens; equal codes mean nobody stood between them.
func pairCode(a, b string) string {
	fps := []string{a, b}
	slices.Sort(fps)
	sum := []byte(strings.Join(fps, "\n"))
	for range pairRounds {
		h := sha256.Sum256(sum)
		sum = h[:]
	}
	s := strings.ToUpper(hex.EncodeToString(sum[:6]))
	return s[0:4] + "-" + s[4:8] + "-" + s[8:12]
}

// pairState is what this computer knows about its pairing, read fresh every time so
// that a second run goes on where the first stopped.
type pairState struct {
	name    string
	here    string            // this computer's fingerprint; "" when no key exists yet
	cands   []inbox.PersonKey // keys on your own line that are not confirmed and not this computer
	others  []remote.Peer     // your other computers whose key is confirmed
	allowed []remote.Peer     // those of them that may start workers here
}

func readPairState(node *remote.Node, name string) (pairState, error) {
	st := pairState{name: name}
	peers, err := node.Peers()
	if err != nil {
		return st, err
	}
	for _, p := range peers {
		switch {
		case p.Here:
			st.here = p.Fingerprint
		case p.Allowed:
			st.allowed = append(st.allowed, p)
			st.others = append(st.others, p)
		default:
			st.others = append(st.others, p)
		}
	}
	if name == "" {
		return st, nil
	}
	keys, err := node.Box.Keys(name)
	if err != nil {
		return st, err
	}
	for _, k := range keys {
		if !k.Confirmed && !k.Here {
			st.cands = append(st.cands, k)
		}
	}
	return st, nil
}

// askYes reads one line and says whether it is yes. Anything but yes is no.
func askYes(r *bufio.Reader, w io.Writer, prompt string) bool {
	fmt.Fprint(w, prompt+" [y/N] ")
	line, _ := r.ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes", "j", "ja":
		return true
	}
	return false
}

// requirePerson refuses anywhere but a terminal of a person on this computer.
func requirePerson(what string) error {
	if !atATerminal() || forAgent() {
		return fail(ExitValidation, "person_only", "%s is done by a person, at a terminal on this computer", what)
	}
	return nil
}

func newWorkerSetupCmd() *cobra.Command {
	var send, check bool
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Connect this computer to your others for workers: one command on each side",
		Long: `Run on the NEW computer, which will run the workers: 'jaira worker setup'.
Run on the computer you already use, which starts them there: 'jaira worker setup --send'.

Both print which computer they are on, and a short code. Compare the code on both
screens; answer y on each side only when they match. Nothing is allowed before that.
The new side then lets the other start workers here and sets "max-workers" to the
suggestion for this computer, unless it is set already. It asks only what is open.

--check changes nothing: it says for each point what is missing and the next command.
A person runs these at a terminal; --check runs anywhere.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if send && check {
				return fail(ExitUsage, "usage", "--send and --check do not go together")
			}
			if _, err := openStore(); err != nil {
				return err
			}
			if check {
				return setupCheck(cmd)
			}
			if err := requirePerson("worker setup"); err != nil {
				return err
			}
			if err := refs.Usable(); err != nil {
				return fail(ExitValidation, "no_refs", "%v - your computers talk over the board's remote", err)
			}
			node, err := remoteNode()
			if err != nil {
				return err
			}
			if send {
				return setupSend(cmd, node)
			}
			return setupRun(cmd, node)
		},
	}
	cmd.Flags().BoolVar(&send, "send", false, "on the computer you already use: confirm the new one from here")
	cmd.Flags().BoolVar(&check, "check", false, "say what is missing and the next command; changes nothing")
	return cmd
}

// setupName is the jaira name of this person, asked for once when there is none.
func setupName(r *bufio.Reader, w io.Writer) (string, error) {
	if n := identity(); n != "" {
		return n, nil
	}
	fmt.Fprint(w, "Your name on the board's people list: ")
	line, _ := r.ReadString('\n')
	name := strings.TrimSpace(line)
	if name == "" {
		return "", fail(ExitValidation, "no_name", "no name given; nothing was set up")
	}
	if err := coreidentity.SetMachineName(name); err != nil {
		return "", err
	}
	return identity(), nil
}

func setupRun(cmd *cobra.Command, node *remote.Node) error {
	w, r := cmd.OutOrStdout(), bufio.NewReader(os.Stdin)
	name, err := setupName(r, w)
	if err != nil {
		return err
	}
	if _, err := node.Box.PublishKey(); err != nil {
		return fail(ExitError, "error", "%v", err)
	}
	st, err := readPairState(node, name)
	if err != nil {
		return fail(ExitError, "error", "%v", err)
	}
	fmt.Fprintf(w, "this computer: %s (the NEW one, which runs workers)\n", st.here)
	if len(st.cands) == 0 {
		return fail(ExitValidation, "no_other", "no key of another computer of yours is waiting on the board. Run 'jaira worker setup --send' on the computer you already use, then this again")
	}
	for _, c := range st.cands {
		code := pairCode(st.here, c.Fingerprint)
		fmt.Fprintf(w, "other computer: %s\ncode: %s - the same code must show on that computer\n", c.Fingerprint, code)
		if !askYes(r, w, "Does the other computer show the same code?") {
			fmt.Fprintf(w, "not confirmed. Nothing is allowed for %s.\n", c.Fingerprint)
			continue
		}
		if _, err := node.Box.Confirm(name, c.Fingerprint, true, func(string) {}); err != nil && !errors.Is(err, inbox.ErrNotSigned) {
			return fail(ExitError, "error", "%v", err)
		}
		if _, err := node.Allow(c.Fingerprint, true); err != nil {
			return fail(ExitError, "error", "%v", err)
		}
		fmt.Fprintf(w, "%s may start workers here now.\n", c.Fingerprint)
	}
	if limit, _ := settings.WorkerLimit(); limit == 0 {
		sug := suggestWorkers()
		if err := setWorkerLimit(sug); err != nil {
			return fail(ExitError, "error", "%v", err)
		}
		fmt.Fprintf(w, "max-workers set to %d (suggested for this computer).\n", sug)
	}
	fmt.Fprintln(w, "Done. Starting 'jaira worker listen' here; stop it with Ctrl-C.")
	return (newWorkerListenCmd()).RunE(cmd, nil)
}

func setupSend(cmd *cobra.Command, node *remote.Node) error {
	w, r := cmd.OutOrStdout(), bufio.NewReader(os.Stdin)
	name, err := setupName(r, w)
	if err != nil {
		return err
	}
	st, err := readPairState(node, name)
	if err != nil {
		return fail(ExitError, "error", "%v", err)
	}
	if len(st.allowed) > 0 {
		return fail(ExitValidation, "runs_workers", "this computer already lets %s start workers here: --send is for the computer you already use, not the one that runs them", st.allowed[0].Called())
	}
	fmt.Fprintf(w, "this computer: %s (the one you already use)\n", st.here)
	if len(st.cands) == 0 {
		return fail(ExitValidation, "no_other", "no new computer's key is waiting on the board. Run 'jaira worker setup' on the new computer first, then this again")
	}
	for _, c := range st.cands {
		code := pairCode(st.here, c.Fingerprint)
		fmt.Fprintf(w, "other computer: %s\ncode: %s - the same code must show on that computer\n", c.Fingerprint, code)
		if !askYes(r, w, "Does the other computer show the same code?") {
			fmt.Fprintf(w, "not confirmed. Nothing is signed for %s.\n", c.Fingerprint)
			continue
		}
		if _, err := node.Box.Confirm(name, c.Fingerprint, true, func(string) {}); err != nil && !errors.Is(err, inbox.ErrNotSigned) {
			return fail(ExitError, "error", "%v", err)
		}
		fmt.Fprintf(w, "%s is confirmed as your computer. Now run 'jaira worker setup' on it.\n", c.Fingerprint)
	}
	return nil
}

// setupCheck says for each point of the pairing what is missing, changes nothing.
func setupCheck(cmd *cobra.Command) error {
	w := cmd.OutOrStdout()
	type point struct {
		Point, Status, Next string
	}
	var pts []point
	name := identity()
	if name == "" {
		pts = append(pts, point{"name", "missing", "jaira whoami --set <name>"})
	} else {
		pts = append(pts, point{"name", name, ""})
	}
	if err := refs.Usable(); err != nil {
		pts = append(pts, point{"remote", "missing: " + err.Error(), "git remote add origin <url>, or jaira remote"})
	} else {
		pts = append(pts, point{"remote", "ok", ""})
	}
	var st pairState
	if refs.Usable() == nil {
		node, err := remoteNode()
		if err == nil {
			st, err = readPairState(node, name)
		}
		if err != nil {
			pts = append(pts, point{"key", "unknown: " + err.Error(), ""})
		}
	}
	switch {
	case st.here == "":
		pts = append(pts, point{"key", "missing", "jaira worker setup"})
	default:
		pts = append(pts, point{"key", st.here, ""})
	}
	pair := fmt.Sprintf("%d confirmed, %d waiting", len(st.others), len(st.cands))
	next := ""
	if len(st.others) == 0 {
		next = "jaira worker setup --send on the computer you already use, then jaira worker setup here"
	} else if len(st.cands) > 0 {
		next = "jaira worker setup"
	}
	pts = append(pts, point{"pairing", pair, next})
	pts = append(pts, point{"allowed", fmt.Sprintf("%d may start workers here", len(st.allowed)), ""})
	limit, why := settings.WorkerLimit()
	switch {
	case why != "":
		pts = append(pts, point{"max-workers", why, "jaira worker max <n>"})
	case limit == 0:
		pts = append(pts, point{"max-workers", "not set", fmt.Sprintf("jaira worker max %d", suggestWorkers())})
	default:
		pts = append(pts, point{"max-workers", fmt.Sprint(limit), ""})
	}
	if g.jsonOut {
		return emit(w, map[string]any{"points": pts})
	}
	for _, p := range pts {
		line := fmt.Sprintf("%-12s %s", p.Point, p.Status)
		if p.Next != "" {
			line += "  -> " + p.Next
		}
		fmt.Fprintln(w, line)
	}
	return nil
}
