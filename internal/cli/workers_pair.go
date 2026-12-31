package cli

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/inbox"
	"github.com/BeMuCa/jaira/core/people"
	"github.com/BeMuCa/jaira/core/queue"
	"github.com/BeMuCa/jaira/core/remote"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
)

// pairRounds is how many times each half of the pairing code is hashed: it makes a
// search for a key with the same half slow, and the code still shows at once.
const pairRounds = 200000

// pairCode is the code both computers show for one pair of keys. It has one half for
// each key, 40 bits each, in the order of the fingerprints, so both show the same.
// Halves, not one hash over both: somebody who puts keys of their own between the two
// computers would have to find a key with the same half as each real one (about 2^58
// hashes each), where one hash over both only asks for any two that collide.
func pairCode(a, b string) string {
	fps := []string{a, b}
	slices.Sort(fps)
	var s string
	for _, fp := range fps {
		sum := []byte("jaira pair v1\n" + fp)
		for range pairRounds {
			h := sha256.Sum256(sum)
			sum = h[:]
		}
		s += strings.ToUpper(hex.EncodeToString(sum[:5]))
	}
	return s[0:5] + "-" + s[5:10] + " " + s[10:15] + "-" + s[15:20]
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

// The side of the pairing this computer is on, remembered per clone so that the
// command of the other side says so instead of going through.
const (
	sideFile = "worker-setup-side"
	sideRun  = "run"  // runs workers: 'jaira worker setup'
	sideSend = "send" // starts them elsewhere: 'jaira worker setup --send'
)

func checkSide(node *remote.Node, side string) error {
	path := filepath.Join(node.Box.Dir, sideFile)
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	switch was := strings.TrimSpace(string(b)); {
	case was == side:
		return nil
	case was == sideRun:
		return fail(ExitValidation, "wrong_computer", "this computer (%s) was set up to run workers: 'setup --send' belongs on the computer you already use. To change sides, remove %s", hostName(), path)
	default:
		return fail(ExitValidation, "wrong_computer", "this computer (%s) is the one that starts workers elsewhere: 'jaira worker setup' belongs on the new computer. To change sides, remove %s", hostName(), path)
	}
}

func keepSide(node *remote.Node, side string) error {
	return ticket.WriteAtomic(filepath.Join(node.Box.Dir, sideFile), []byte(side+"\n"))
}

// confirmPairs shows the code of each candidate and confirms those the person says
// yes to; allow also lets them start workers here. It returns how many it confirmed.
func confirmPairs(w io.Writer, r *bufio.Reader, node *remote.Node, st pairState, cands []string, allow bool) (int, error) {
	done := 0
	for _, fp := range cands {
		fmt.Fprintf(w, "other computer: %s\ncode: %s - the same code must show on that computer\n", fp, pairCode(st.here, fp))
		question := "Does the other computer show the same code?"
		if allow {
			question = "Does the other computer show the same code, and may it start agents on THIS computer (" + hostName() + ")?"
		}
		if !askYes(r, w, question) {
			fmt.Fprintf(w, "not confirmed. Nothing is allowed for %s.\n", fp)
			continue
		}
		c, err := node.Box.Confirm(st.name, fp, true, nil)
		switch {
		case errors.Is(err, inbox.ErrNotSigned):
			fmt.Fprintf(w, "warning: confirmed here, but the signature did not reach the remote: %v - run this again\n", err)
		case err != nil:
			return done, fail(ExitError, "error", "%v", err)
		case len(c.Against) > 0:
			return done, fail(ExitValidation, "doubtful_key", "%s does not count yet, their line also has other names: jaira people trust %s %s says which", fp, st.name, fp)
		}
		if allow {
			if _, err := node.Allow(fp, true); err != nil {
				return done, fail(ExitError, "error", "%v", err)
			}
			fmt.Fprintf(w, "%s may start workers here now (on this computer, %s).\n", fp, hostName())
		}
		done++
	}
	return done, nil
}

// fingerprints of the keys that wait for this computer's word.
func (st pairState) waiting() (out []string) {
	for _, c := range st.cands {
		out = append(out, c.Fingerprint)
	}
	return out
}

// notAllowed are computers confirmed here that may not start workers here yet, as a
// run that stopped between the two leaves them.
func (st pairState) notAllowed() (out []string) {
	for _, p := range st.others {
		if !p.Allowed {
			out = append(out, p.Fingerprint)
		}
	}
	return out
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
	var send, check, autostart bool
	cmd := &cobra.Command{
		Use:   "setup",
		Short: "Connect this computer to your others for workers: one command on each side",
		Long: `Run on the NEW computer, which will run the workers: 'jaira worker setup'.
Run on the computer you already use, which starts them there: 'jaira worker setup --send'.

Both print which computer they are on, and a short code. Compare the code on both
screens; answer y on each side only when they match. Nothing is allowed before that.
The new side then lets the other start workers here and sets "max-workers" to the
suggestion for this computer, unless it is set already. It asks only what is open.

--autostart runs 'jaira worker listen' as a systemd --user service instead of in
this terminal, so that it starts after login. Stopping or restarting it ends no
worker. It is refused where a service would not reach the board's remote.

--check changes nothing: it says for each point what is missing and the next command.
A person runs these at a terminal; --check runs anywhere.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if send && check || autostart && (send || check) {
				return fail(ExitUsage, "usage", "--send, --check and --autostart do not go together")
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
			if send {
				return setupSend(cmd)
			}
			return setupRun(cmd, autostart)
		},
	}
	cmd.Flags().BoolVar(&send, "send", false, "on the computer you already use: confirm the new one from here")
	cmd.Flags().BoolVar(&autostart, "autostart", false, "run 'jaira worker listen' by itself after login, as a systemd --user service, instead of here")
	cmd.Flags().BoolVar(&check, "check", false, "say what is missing and the next command; changes nothing")
	return cmd
}

// setupName settles the jaira name of this person before this computer's key goes
// onto a line. It asks only when that is open: when nothing names them, or, on the
// new computer, when no other key stands under the name although the board's people
// list knows keys under other names - the same person under another git name. The
// computer already in use is never asked that: its name is the one to join.
func setupName(r *bufio.Reader, w io.Writer, box *inbox.Box, side string) (string, error) {
	name := identity()
	if name == "" || name == coreidentity.Unknown {
		fmt.Fprint(w, "Your name on the board's people list: ")
		line, _ := r.ReadString('\n')
		if name = strings.TrimSpace(line); name == "" {
			return "", fail(ExitValidation, "no_name", "no name given; nothing was set up")
		}
		return name, takeName(name)
	}
	// Under JAIRA_USER the name is not this computer's to change.
	if side != sideRun || coreidentity.ByEnv() {
		return name, nil
	}
	keys, err := box.Keys(name)
	if err != nil {
		return "", err
	}
	if slices.ContainsFunc(keys, func(k inbox.PersonKey) bool { return !k.Here }) {
		return name, nil
	}
	l, err := people.Load(box.Repo)
	if err != nil {
		return "", err
	}
	mine := l.Find(name)
	var others []string
	for i := range l.People {
		if p := &l.People[i]; p != mine && len(p.Keys) > 0 {
			others = append(others, inbox.Clean(p.Name))
		}
	}
	if len(others) == 0 {
		return name, nil
	}
	fmt.Fprintf(w, "No other computer of yours is under the name %q. The board knows: %s\nIf one of these is you, type it, else press Enter: ", inbox.Clean(name), strings.Join(others, ", "))
	line, _ := r.ReadString('\n')
	typed := strings.TrimSpace(line)
	if typed == "" {
		return name, nil
	}
	i := slices.IndexFunc(others, func(o string) bool { return strings.EqualFold(o, typed) })
	if i < 0 {
		return "", fail(ExitValidation, "no_name", "%q is none of them; nothing was changed", typed)
	}
	return others[i], takeName(others[i])
}

// takeName is 'jaira whoami --set <name> --join': the name of this computer, and the
// yes that the entry which has it is this person.
func takeName(name string) error {
	if err := coreidentity.SetMachineName(name); err != nil {
		return fail(ExitError, "error", "%v", err)
	}
	if err := joinName(g.dir); err != nil {
		return fail(ExitError, "error", "%v", err)
	}
	peopleCache = nil
	return nil
}

// setupState is the common start of both sides: the side, the name, this computer's
// key on the list, and what is open now. The key is published last: it goes onto the
// line of the name, which has to be settled by then.
func setupState(cmd *cobra.Command, r *bufio.Reader, side string) (*remote.Node, pairState, error) {
	var none pairState
	node := refs.Remote()
	if node == nil {
		return nil, none, fail(ExitError, "no_home", "there is no home directory to keep this computer's key in")
	}
	if err := checkSide(node, side); err != nil {
		return nil, none, err
	}
	// The other computer's key and signature are on the remote, not here yet.
	if err := refs.Repo.Fetch(); err != nil {
		return nil, none, fail(ExitError, "offline", "%v - both computers meet on the board's remote; run it again once it answers", err)
	}
	peopleCache = nil
	name, err := setupName(r, cmd.OutOrStdout(), node.Box, side)
	if err != nil {
		return nil, none, err
	}
	// The store again: who this computer acts as is taken once, when it is opened.
	if _, err := openStore(); err != nil {
		return nil, none, err
	}
	if node, err = remoteNode(); err != nil {
		return nil, none, err
	}
	// remoteNode publishes the key and says nothing when that fails, and without it
	// on the list the other computer never sees this one.
	if _, err := node.Box.PublishKey(); err != nil {
		return nil, none, fail(ExitError, "not_published", "this computer's key did not reach the people list on the board's remote: %v - it needs the right to push there; run this again then", err)
	}
	st, err := readPairState(node, name)
	if err != nil {
		return nil, st, fail(ExitError, "error", "%v", err)
	}
	return node, st, nil
}

func setupRun(cmd *cobra.Command, autostart bool) error {
	w, r := cmd.OutOrStdout(), bufio.NewReader(cmd.InOrStdin())
	node, st, err := setupState(cmd, r, sideRun)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "this computer: %s, %s (the NEW one, which runs workers)\n", hostName(), st.here)
	// A computer confirmed but not allowed is offered only while none is allowed: a
	// run that stopped between the two. Later ones are other computers that run
	// workers, or ones the person took back.
	cands := st.waiting()
	if len(st.allowed) == 0 {
		cands = append(cands, st.notAllowed()...)
	} else {
		for _, fp := range st.notAllowed() {
			fmt.Fprintf(w, "%s is yours and may not start workers here; if it should: jaira worker allow %s\n", fp, fp)
		}
	}
	done, err := confirmPairs(w, r, node, st, cands, true)
	if err != nil {
		return err
	}
	if done == 0 && len(st.allowed) == 0 {
		if len(cands) > 0 {
			return fail(ExitValidation, "not_confirmed", "no code was confirmed; nothing is allowed")
		}
		return fail(ExitValidation, "no_other", "no key of another computer of yours is on the board. Run 'jaira worker setup --send' on the computer you already use, then this again")
	}
	if err := keepSide(node, sideRun); err != nil {
		return err
	}
	limit, why := settings.WorkerLimit()
	if why != "" {
		return fail(ExitUsage, "bad_setting", "%s", why)
	}
	if limit == 0 {
		n := queue.SuggestedWorkers()
		if err := setWorkerLimit(n); err != nil {
			return fail(ExitError, "error", "%v", err)
		}
		fmt.Fprintf(w, "max-workers set to %d, suggested for this computer; change it with: jaira worker max <n>\n", n)
	}
	fmt.Fprintln(w, "On the other computer run, if not done yet: jaira worker setup --send")
	if autostart {
		return installListen(cmd, node)
	}
	release := holdListen(node)
	if release == nil {
		fmt.Fprintln(w, "Done. 'jaira worker listen' runs here already.")
		return nil
	}
	release()
	fmt.Fprintln(w, "Done. Starting 'jaira worker listen' here; stop it with Ctrl-C.")
	listen := newWorkerListenCmd()
	listen.SetContext(cmd.Context())
	listen.SetOut(w)
	listen.SetErr(cmd.ErrOrStderr())
	return listen.RunE(listen, nil)
}

func setupSend(cmd *cobra.Command) error {
	w, r := cmd.OutOrStdout(), bufio.NewReader(cmd.InOrStdin())
	node, st, err := setupState(cmd, r, sideSend)
	if err != nil {
		return err
	}
	fmt.Fprintf(w, "this computer: %s, %s (the one you already use)\n", hostName(), st.here)
	// Confirmed before: confirming again signs what did not reach the remote then.
	var before []string
	for _, peer := range st.others {
		// One that cannot be signed again - its key stands under another of this
		// person's names - must not keep a new computer from being confirmed.
		if _, err := node.Box.Confirm(st.name, peer.Fingerprint, true, nil); err != nil {
			fmt.Fprintf(w, "warning: %s is confirmed here, but could not be signed again for the others: %v\n", peer.Fingerprint, err)
			continue
		}
		before = append(before, peer.Fingerprint)
	}
	cands := st.waiting()
	done, err := confirmPairs(w, r, node, st, cands, false)
	if err != nil {
		return err
	}
	switch {
	case done == 0 && len(cands) > 0:
		return fail(ExitValidation, "not_confirmed", "no code was confirmed")
	case done == 0 && len(st.others) == 0:
		return fail(ExitValidation, "no_other", "no new computer's key is on the board. Run 'jaira worker setup' on the new computer first, then this again")
	}
	if done == 0 && len(before) == 0 {
		return fail(ExitError, "not_signed", "no new key is waiting, and none confirmed before could be signed again: see the warnings above")
	}
	if err := keepSide(node, sideSend); err != nil {
		return err
	}
	if done == 0 {
		fmt.Fprintf(w, "No new key is waiting. Confirmed before: %s. For a new computer, run 'jaira worker setup' on it first, then this again.\n", strings.Join(before, ", "))
		return nil
	}
	fmt.Fprintln(w, "Done here. On the new computer run, if not done yet: jaira worker setup")
	return nil
}

type point struct {
	Point  string `json:"point"`
	Status string `json:"status"`
	Next   string `json:"next"`
}

// setupCheck says for each point of the pairing what is missing. It publishes and
// confirms nothing.
func setupCheck(cmd *cobra.Command) error {
	var pts []point
	add := func(p, status, next string) { pts = append(pts, point{p, status, next}) }
	name := identity()
	if name == "" || name == coreidentity.Unknown {
		add("name", "missing", "jaira whoami --set <name>")
	} else {
		add("name", name, "")
	}
	var node *remote.Node
	if err := refs.Usable(); err != nil {
		add("remote", "missing: "+err.Error(), "git remote add origin <url>")
	} else {
		add("remote", "ok", "")
		node = refs.Remote()
	}
	var st pairState
	if node != nil {
		var err error
		if st, err = readPairState(node, name); err != nil && !errors.Is(err, fs.ErrNotExist) {
			// Nothing else can be told from a state that was not read.
			add("key", "unknown: "+err.Error(), "")
			return printPoints(cmd, pts)
		}
	}
	if st.here == "" {
		add("key", "missing", "jaira worker setup")
	} else {
		add("key", st.here, "")
	}
	pair := fmt.Sprintf("%d confirmed, %d waiting", len(st.others), len(st.cands))
	switch {
	case len(st.cands) > 0:
		add("pairing", pair, "jaira worker setup (on the computer you already use: --send)")
	case len(st.others) == 0:
		add("pairing", pair, "jaira worker setup here, jaira worker setup --send on the computer you already use")
	default:
		add("pairing", pair, "")
	}
	if node != nil {
		if b, _ := os.ReadFile(filepath.Join(node.Box.Dir, sideFile)); strings.TrimSpace(string(b)) == sideSend {
			add("side", "starts workers on your other computers; nothing to allow or to run here", "")
			return printPoints(cmd, pts)
		}
	}
	if len(st.allowed) == 0 {
		add("allowed", "no computer may start workers here", "jaira worker setup")
	} else {
		add("allowed", fmt.Sprintf("%d may start workers here", len(st.allowed)), "")
	}
	switch limit, why := settings.WorkerLimit(); {
	case why != "":
		add("max-workers", why, "jaira worker max <n>")
	case limit == 0:
		add("max-workers", "not set", fmt.Sprintf("jaira worker max %d", queue.SuggestedWorkers()))
	default:
		add("max-workers", fmt.Sprint(limit), "")
	}
	listening := false
	if node != nil && st.here != "" {
		if release := holdListen(node); release != nil {
			release()
		} else {
			listening = true
		}
	}
	if listening {
		add("listener", "runs", "")
	} else {
		add("listener", "does not run", "jaira worker listen")
	}
	return printPoints(cmd, pts)
}

func printPoints(cmd *cobra.Command, pts []point) error {
	w := cmd.OutOrStdout()
	if g.jsonOut {
		return emit(w, map[string]any{"computer": hostName(), "points": pts})
	}
	fmt.Fprintf(w, "this computer: %s\n", hostName())
	for _, p := range pts {
		line := fmt.Sprintf("%-12s %s", p.Point, p.Status)
		if p.Next != "" {
			line += "  -> " + p.Next
		}
		fmt.Fprintln(w, line)
	}
	return nil
}
