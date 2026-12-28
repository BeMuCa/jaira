package cli

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/lane"
	"github.com/BeMuCa/jaira/core/phone"
	"github.com/BeMuCa/jaira/core/project"
	"github.com/BeMuCa/jaira/core/settings"
	"github.com/BeMuCa/jaira/core/ticket"
	"github.com/BeMuCa/jaira/core/web"
)

// phones are those that may decide on this computer, in every project alike.
func phones() *phone.Registry {
	r := &phone.Registry{}
	if file := settings.Path(); file != "" {
		r.Home = filepath.Dir(file)
	}
	return r
}

// phonesOf is what phones asked for in the project s belongs to: one queue for
// each project on the page, under the name it has there, which every signature
// is over. A worktree counts as its main checkout, so its cockpit finds what
// was filed there; where that has no board, each worktree is a project itself.
func phonesOf(s *ticket.Store) *phone.Store {
	return &phone.Store{Registry: phones(), Project: web.ProjectKey(project.Board(s.Root))}
}

func newWebPhoneCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "device",
		Aliases: []string{"phone"},
		Short:   "Let a phone or a computer decide on the page: register one, list them, remove one",
		Long: `The devices that may press Execute on the page 'jaira web --allow-host <name>'
serves at /waiting: phones and computers, as many as you like. 'add' prints a
one-time code; type it there on the device, which then makes a passkey (Face ID,
Touch ID, Windows Hello, Android, or a security key with a PIN). A device
decides in every project the page shows, so once is enough and any folder will
do. docs/PHONE.md walks through it. 'jaira web phone' is the same command.`,
		Args: noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(&cobra.Command{
		Use:   "add [name]",
		Short: "Print a one-time code that registers one phone or computer",
		Long: `Prints a code that registers one device, valid for 5 minutes and 5 tries. Open
/waiting on it, through the name given to --allow-host, and type the code
there. Only at a terminal: an agent's shell is refused.`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !atATerminal() {
				return fail(ExitValidation, "needs_human", "a device is registered by a person at a terminal; run 'jaira web device add' there yourself")
			}
			name := "device"
			if len(args) == 1 {
				name = args[0]
			}
			code, err := phones().NewCode(name)
			if err != nil {
				return phoneFail(err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Code: %s\nOpen /waiting on the device within %d minutes and type it there.\n", code, int(phone.CodeFor.Minutes()))
			return nil
		},
	}, &cobra.Command{
		Use:   "ls",
		Short: "List the registered devices",
		Args:  noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			found, err := phones().Phones()
			if err != nil {
				return err
			}
			if g.jsonOut {
				arr := make([]map[string]any, 0, len(found))
				for _, p := range found {
					arr = append(arr, map[string]any{"name": p.Name, "host": p.Host, "added": p.Added})
				}
				return emit(cmd.OutOrStdout(), map[string]any{"phones": arr})
			}
			if len(found) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "No device is registered; 'jaira web device add' registers one.")
			}
			for _, p := range found {
				fmt.Fprintf(cmd.OutOrStdout(), "  %-20s %s   since %s\n", p.Name, p.Host, p.Added.Local().Format("2006-01-02 15:04"))
			}
			return nil
		},
	}, &cobra.Command{
		Use:   "rm <name>",
		Short: "Remove every device of that name, for all projects; what it signed and nobody carried out yet is refused",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := phones().Remove(args[0]); err != nil {
				return phoneFail(err)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Removed %s.\n", args[0])
			return nil
		},
	})
	return cmd
}

func phoneFail(err error) error {
	if errors.Is(err, phone.ErrRefused) {
		return fail(ExitValidation, "refused", "%v", err)
	}
	return err
}

const outcomeUsage = `the same in parts, as JSON: {"kind", "what", "from", "to", "round", "notes": [{"kind", "what"}]}`

// outcomeOf reads --outcome, nil where it was not given.
func outcomeOf(flag string) (*phone.Outcome, error) {
	if flag == "" {
		return nil, nil
	}
	var o phone.Outcome
	if err := json.Unmarshal([]byte(flag), &o); err != nil || o.Kind == "" {
		return nil, fail(ExitUsage, "usage", "--outcome is no JSON object with a kind: %s", flag)
	}
	return &o, nil
}

// newWebDecisionsCmd is the cockpit's side of the queue; no person types it.
func newWebDecisionsCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "decisions", Short: "What phones decided, for the cockpit to carry out", Hidden: true}
	var moved bool
	var text, outcome string
	done := &cobra.Command{
		Use:   "done <id>",
		Short: "Record what became of a decision 'take' handed out",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			parts, err := outcomeOf(outcome)
			if err != nil {
				return err
			}
			return phoneFail(phonesOf(s).Finish(args[0], moved, text, parts))
		},
	}
	done.Flags().BoolVar(&moved, "moved", false, "the ticket moved")
	done.Flags().StringVar(&text, "text", "", "what the phone shows as the details")
	done.Flags().StringVar(&outcome, "outcome", "", outcomeUsage)
	cmd.AddCommand(done, &cobra.Command{
		Use:   "take",
		Short: "Hand out the oldest decision, its signature and its ticket checked again; each one once",
		Args:  noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			st := phonesOf(s)
			phones, err := st.Phones()
			if err != nil {
				return err
			}
			// Where the cockpit reads whether an unlocked page is open, and so
			// whether 'web asks take' is worth starting.
			out := map[string]any{"phones": len(phones), "decision": nil, "page_open_file": st.PageOpenFile()}
			// A removed phone may have left a decision, which is closed here
			// with the reason; without either there is nothing to look at.
			records, err := st.Records()
			if err != nil {
				return err
			}
			if len(phones) == 0 && len(records) == 0 {
				return emit(cmd.OutOrStdout(), out)
			}
			if err := st.Look(); err != nil {
				return err
			}
			src, err := newWebSource(s.Root)
			if err != nil {
				return err
			}
			d, err := st.Take(func(d phone.Decision) error {
				now, err := src.Waiting()
				if err != nil {
					return err
				}
				return now.Holds(d)
			})
			if err != nil {
				return err
			}
			if d != nil {
				out["decision"] = map[string]any{"id": d.ID, "ticket": ticket.Handle(d.Ticket), "choices": d.Choices, "seen": d.Seen, "typed": d.Typed}
			}
			return emit(cmd.OutOrStdout(), out)
		},
	})
	return cmd
}

// newWebAsksCmd is the cockpit's side of what the page asks it for; no person
// types it. A queue of its own beside the decisions: a cockpit that knows no
// asks takes none, and a decision that takes long holds none up.
func newWebAsksCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "asks", Short: "What the page on a phone asks for, for the cockpit to answer", Hidden: true}
	var ok bool
	var answer, outcome string
	done := &cobra.Command{
		Use:   "done <id>",
		Short: "Record the answer to an ask 'take' handed out",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			if answer == "-" {
				b, err := io.ReadAll(cmd.InOrStdin())
				if err != nil {
					return err
				}
				answer = string(b)
			}
			parts, err := outcomeOf(outcome)
			if err != nil {
				return err
			}
			return phoneFail(phonesOf(s).FinishAsk(args[0], ok, answer, parts))
		},
	}
	done.Flags().BoolVar(&ok, "ok", false, "it was done; without it, the answer says why not")
	done.Flags().StringVar(&answer, "answer", "", "what the page gets; - reads it from standard input")
	done.Flags().StringVar(&outcome, "outcome", "", outcomeUsage)
	cmd.AddCommand(done, &cobra.Command{
		Use:   "take",
		Short: "Hand out the oldest ask, its signature checked again; each one once",
		Args:  noArgs(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			st := phonesOf(s)
			a, err := st.TakeAsk()
			if err != nil {
				return err
			}
			// A cockpit looks here far more often than for decisions: this
			// tells it that one waits, without a second jaira each time.
			// Decisions that cannot be read do not cost the ask just taken:
			// 'decisions take' looks at them, and says what is wrong.
			records, err := st.Records()
			waits := err != nil || slices.ContainsFunc(records, func(r phone.Record) bool { return r.State == phone.Waiting })
			out := map[string]any{"ask": nil, "decision_waits": waits}
			if a != nil {
				handle := ""
				if a.Ticket != "" {
					handle = ticket.Handle(a.Ticket)
				}
				out["ask"] = map[string]any{"id": a.ID, "kind": a.Kind, "ticket": handle, "text": a.Text}
			}
			return emit(cmd.OutOrStdout(), out)
		},
	})
	return cmd
}

// standOf is a fingerprint of everything a person decides on: the ticket's
// text with every note, its lane and where it may go. Not when it was last
// written, nor where its file lies: a claim or a pull changes neither. Nor by
// what name a person is shown: a rename the page has not read yet is no change.
func standOf(t *ticket.Ticket, lanes *lane.Set) string {
	j := ticketJSONAs(t, lanes, func(who string) string { return who })
	for _, k := range []string{"updated_at", "updated_by", "on-ref-only", "behind-ref", "creator", "assignee"} {
		delete(j, k)
	}
	b, err := json.Marshal([]any{j, t.Body})
	if err != nil {
		// Maps of strings, numbers and lists always marshal.
		panic(err)
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// workCommit is the newest commit of the ticket's work: the checkout it has
// of its own, and beside it the newest commit on any branch naming its id,
// for work on a branch no worktree holds. "" without either.
func workCommit(root, tree, handle string) string {
	var out []string
	ask := func(dir string, args ...string) {
		if b, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output(); err == nil {
			if sha := strings.TrimSpace(string(b)); sha != "" {
				out = append(out, sha)
			}
		}
	}
	if tree != "" {
		ask(tree, "rev-parse", "HEAD")
	}
	ask(root, "log", "--branches", "--remotes", "-1", "--format=%H", "-F", "--grep="+handle)
	return strings.Join(out, "+")
}
