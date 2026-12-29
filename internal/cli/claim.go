package cli

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/BeMuCa/jaira/core/edit"
	coreidentity "github.com/BeMuCa/jaira/core/identity"
	"github.com/BeMuCa/jaira/core/session"
	"github.com/BeMuCa/jaira/core/ticket"
)

// ClaimTTL is how long a claim is honoured without being renewed; see
// ticket.ClaimTTL, which the board reads too.
const ClaimTTL = ticket.ClaimTTL

// ClaimActive and StaleClaim are the lease rules of core/session.
var (
	ClaimActive = session.ClaimActive
	StaleClaim  = session.StaleClaim
)

// staleClaimLine is the one-line warning, or "" when there is nothing to say.
func staleClaimLine(t *ticket.Ticket, sessionID string) string {
	holder, since, stale := StaleClaim(t, sessionID)
	if !stale {
		return ""
	}
	return staleLine(t, holder, since)
}

func staleLine(t *ticket.Ticket, holder string, since time.Duration) string {
	if since == 0 {
		return fmt.Sprintf("%s carries an abandoned claim by %s (no timestamp)", ticket.Handle(t.ID), holder)
	}
	return fmt.Sprintf("%s carries an abandoned claim by %s, last renewed %s ago", ticket.Handle(t.ID), holder, rough(since))
}

func newClaimCmd() *cobra.Command {
	var release, steal bool
	var sessionID string
	cmd := &cobra.Command{
		Use:   "claim <id>",
		Short: "Take a short-lived claim on a ticket",
		Long: `Marks a ticket as being worked on by this session.

Claims exist so parallel sessions do not pick up the same ticket. They are leases,
not locks: a claim that is not renewed within 30 minutes is treated as abandoned,
so a crashed session never leaves work permanently unreachable and there is
nothing to unlock by hand.

It does not touch the assignee: a ticket that belongs to somebody else stays
theirs, and the claim says whose it is. 'jaira take <id>' takes it over.

Claiming is advisory. It keeps 'jaira next' from handing the same work to two
sessions; it does not prevent a deliberate move.

Taking over a claim that has expired is allowed and needs no flag, but it is
reported: whose claim it was and how long ago it was last renewed. Silence there
would let two sessions work the same ticket with nothing anywhere saying so.

--release gives a claim up: your own at any time, somebody else's only once it
has expired — that clears an abandoned claim's warning without waiting. A claim
another session is actively renewing is refused.`,
		Args:    exactArgs(1),
		PostRun: startsSession,
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := openStore()
			if err != nil {
				return err
			}
			if sessionID, err = edit.CleanLine("the session id", sessionID); err != nil {
				return err
			}
			if sessionID == "" {
				sessionID = session.DefaultID()
			}
			if release {
				t, err := edit.ReleaseClaim(s, args[0], sessionID)
				if err != nil {
					return err
				}
				if err := session.ForgetClaimProcess(t.ID); err != nil {
					fmt.Fprintf(cmd.ErrOrStderr(), "jaira: warning: %v\n", err)
				}
				if g.jsonOut {
					return emit(cmd.OutOrStdout(), map[string]any{"released": true, "id": t.ID})
				}
				fmt.Fprintf(cmd.OutOrStdout(), "Released %s\n", ticket.Handle(t.ID))
				return nil
			}

			now := time.Now()
			res, err := edit.Claim(s, args[0], sessionID, steal, now)
			if err != nil {
				return err
			}
			t := res.Ticket
			tookOver := ""
			if res.Stale {
				tookOver = staleLine(t, res.Holder, res.Since)
			}
			// Lets the board on this machine keep the ticket marked as worked
			// past the lease, for as long as the agent's process runs.
			if err := session.RecordClaimProcess(t.ID, sessionID); err != nil {
				fmt.Fprintf(cmd.ErrOrStderr(), "jaira: warning: %v\n", err)
			}
			ensureCommitHooks(s, cmd.ErrOrStderr())
			fireHook("claim", s, t)
			firePlugins("claim", s, t, "", nil, shownName)
			others := t.Assignee != "" && !coreidentity.IsMe(s.Root, t.Assignee)
			if g.jsonOut {
				out := map[string]any{
					"claimed": true, "id": t.ID, "session": sessionID,
					"expires_at": ticket.FormatTime(now.Add(ClaimTTL)),
				}
				if tookOver != "" {
					out["took_over"] = tookOver
				}
				if others {
					out["assigned_to"] = t.Assignee
				}
				return emit(cmd.OutOrStdout(), out)
			}
			fmt.Fprintf(cmd.OutOrStdout(), "Claimed %s until %s\n",
				ticket.Handle(t.ID), now.Add(ClaimTTL).Format("15:04"))
			if tookOver != "" {
				fmt.Fprintf(cmd.ErrOrStderr(), "%s\n", tookOver)
			}
			if others {
				h := ticket.Handle(t.ID)
				fmt.Fprintf(cmd.ErrOrStderr(), "%s is assigned to %s and stays so; 'jaira take %s' takes it over\n", h, shownName(t.Assignee), h)
			}
			return nil
		},
	}
	f := cmd.Flags()
	f.BoolVar(&release, "release", false, "give up a claim")
	f.BoolVar(&steal, "steal", false, "take a claim held by another live session")
	f.StringVar(&sessionID, "session", "", "session identifier (defaults to a stable per-shell value)")
	return cmd
}

func rough(d time.Duration) string { return edit.Rough(d) }

// laneOutput is the structured result a lane's agent returns.
type laneOutput struct {
	Outcome struct {
		What     string `json:"what"`
		Why      string `json:"why"`
		Resolves string `json:"resolves"`
	} `json:"outcome"`
	Commits    []string `json:"commits"`
	Question   string   `json:"question"`
	ExecutedBy string   `json:"executed_by"`
}

// readLaneOutput parses an agent's structured output and reports which fields the
// lane demanded but did not receive.
//
// Validation lives here, in the tool, rather than being left to the agent's own
// judgement about whether it followed the contract. The agent supplies content;
// whether that content satisfies the contract is not its call to make.
func readLaneOutput(r io.Reader, produces []string) (*laneOutput, []string, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, nil, err
	}
	raw = []byte(strings.TrimSpace(string(raw)))
	if len(raw) == 0 {
		return nil, nil, fmt.Errorf("expected a JSON object on stdin")
	}
	var out laneOutput
	if err := json.Unmarshal(raw, &out); err != nil {
		return nil, nil, fmt.Errorf("could not parse the lane output: %w", err)
	}
	get := func(field string) string {
		switch field {
		case ticket.FieldOutcomeWhat:
			return out.Outcome.What
		case ticket.FieldOutcomeWhy:
			return out.Outcome.Why
		case ticket.FieldOutcomeResolves:
			return out.Outcome.Resolves
		case ticket.FieldQuestion:
			return out.Question
		case ticket.FieldCommits, "diff":
			return strings.Join(out.Commits, ",")
		}
		return ""
	}
	var missing []string
	for _, p := range produces {
		if strings.TrimSpace(get(p)) == "" {
			missing = append(missing, p)
		}
	}
	return &out, missing, nil
}
