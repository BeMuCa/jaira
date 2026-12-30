package remote

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/gitref"
	"github.com/BeMuCa/jaira/core/ticket"
)

const back = "00000000000000aa"

func goOn(id string) Command { return Command{Op: Continue, Ticket: id, Stand: back} }

func TestAContinueReachesTheWorkerOnce(t *testing.T) {
	r := newRig(t)
	r.host.stand = back
	// The sender has its answer while the worker is still being started.
	var early []Event
	r.host.atStart = func() { early = r.news() }
	r.send(r.laptop, goOn(one))
	r.tick()
	if len(early) != 1 || early[0].Kind != Taken {
		t.Errorf("told while it starts: %+v", early)
	}
	r.told(Continued)
	r.tick()
	r.told()
	r.ran("continue " + one)
}

// Its sender heard nothing and sent it once more, before this computer was back.
func TestARepeatedContinueIsTheSameOne(t *testing.T) {
	r := newRig(t)
	r.host.stand = back
	r.send(r.laptop, goOn(one))
	r.send(r.laptop, goOn(one))
	r.tick()
	r.told(Taken, Continued, Continued)
	r.ran("continue " + one)
	// Moved since: that is for another give-back.
	r.host.claimed[one] = State{Blob: strings.Repeat("d", 40), Stand: "00000000000000bb"}
	r.send(r.laptop, goOn(one))
	r.tick()
	r.told(Changed)
}

// The ticket is this computer's from Taken on, so its standstill is told as well.
func TestAContinueThatFailedIsWatched(t *testing.T) {
	r := newRig(t)
	r.host.stand, r.host.fail = back, errors.New("it waits at a dialog")
	r.host.looks[one] = Look{Lane: "in-progress", Agentic: true}
	r.send(r.laptop, goOn(one))
	r.tick()
	r.told(Taken, Refused)
	r.now = r.now.Add(StillAfter)
	r.tick()
	r.told(Still)
}

// Whatever is certain to be refused leaves the ticket with the computer that has it; one
// that only finds no room takes it and waits.
func TestARefusedContinueClaimsNothing(t *testing.T) {
	r := newRig(t)
	r.host.stand, r.host.refuses = back, errors.New("its worktree is gone")
	r.send(r.laptop, goOn(one))
	r.tick()
	r.told(Refused)
	r.ran()
	if r.host.claims != 0 {
		t.Errorf("claimed %d times", r.host.claims)
	}
	r.host.refuses, r.host.full = fmt.Errorf("%w: 1 of 1 workers", ErrFull), true
	r.send(r.laptop, goOn(one))
	r.tick()
	r.told(Taken, Waiting)
	if r.host.claims != 1 {
		t.Errorf("claimed %d times", r.host.claims)
	}
}

func TestAContinueIsForTheTicketAsItWasGivenBack(t *testing.T) {
	for name, change := range map[string]func(*host){
		"moved since":                   func(h *host) { h.stand = "00000000000000bb" },
		"gone":                          func(h *host) { h.blob = "" },
		"taken over at the same moment": func(h *host) { h.lost = true },
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.host.stand = back
			change(r.host)
			r.send(r.laptop, goOn(one))
			r.tick()
			if got := r.told(Changed); !strings.Contains(got[0].Text, "Nothing was started") {
				t.Errorf("told %q", got[0].Text)
			}
			r.ran()
		})
	}
	t.Run("a note since then", func(t *testing.T) {
		r := newRig(t)
		r.host.stand, r.host.blob = back, strings.Repeat("c", 40)
		r.send(r.laptop, goOn(one))
		r.tick()
		r.told(Taken, Continued)
	})
}

// What waits for room was written onto the ticket by this computer; that is no change by
// somebody else, and a take-over in the meantime is one.
func TestAContinueWaitsForRoom(t *testing.T) {
	for name, takenOver := range map[string]bool{"room again": false, "taken over": true} {
		for _, c := range []Command{goOn(one), start(one)} {
			t.Run(name+" "+string(c.Op), func(t *testing.T) {
				r := newRig(t)
				r.host.stand, r.host.full = back, true
				r.send(r.laptop, c)
				r.tick()
				r.tick()
				first := []Kind{Taken, Waiting}
				if c.Op == Start {
					first = first[1:]
				}
				r.told(first...)
				if r.host.claims != 1 {
					t.Errorf("claimed %d times", r.host.claims)
				}
				must(t, r.l.Open()) // a new listener knows it too
				if takenOver {
					r.host.stand, r.host.blob, r.host.claimed = "00000000000000bb", strings.Repeat("d", 40), nil
				}
				r.host.full = false
				r.tick()
				if takenOver {
					r.told(Changed)
					r.ran()
					return
				}
				r.told(map[Op]Kind{Start: Started, Continue: Continued}[c.Op])
				r.ran(string(c.Op) + " " + one)
			})
		}
	}
}

func TestAStopTakesAContinueOut(t *testing.T) {
	r := newRig(t)
	r.host.stand, r.host.fail = back, ErrNoWorker
	r.send(r.laptop, goOn(one))
	r.send(r.laptop, Command{Op: Stop, Ticket: one})
	r.tick()
	r.told(Stopped)
	r.ran("stop " + one)
}

// A computer that was off while another one took the ticket over ends its own worker,
// however late it hears of it. A worker nobody took over is left alone by a late stop.
func TestALateStopEndsOnlyAWorkerThatWasTakenOver(t *testing.T) {
	for _, moved := range []bool{true, false} {
		r := &rig{}
		t.Run(map[bool]string{true: "taken over", false: "still its own"}[moved], func(t *testing.T) {
			r = newRig(t)
			r.host.moved = moved
			r.send(r.laptop, Command{Op: Stop, Ticket: one})
			r.now = r.now.Add(5 * time.Hour)
			r.tick()
			if moved {
				r.told(Stopped)
				r.ran("stop " + one)
				return
			}
			r.told(Refused)
			r.ran()
		})
	}
}

func TestAWorkerThatStandsStillIsTold(t *testing.T) {
	idle := Look{Lane: "in-progress", Agentic: true}
	for name, c := range map[string]struct {
		look  Look
		after time.Duration
		want  []Kind
	}{
		"idle":               {idle, StillAfter, []Kind{Still}},
		"not yet":            {idle, StillAfter - time.Minute, nil},
		"at work":            {Look{Lane: "in-progress", Agentic: true, Working: true}, time.Hour, nil},
		"says it waits":      {Look{Lane: "in-progress", Agentic: true, Waits: true}, StillAfter, nil},
		"waits for long":     {Look{Lane: "in-progress", Agentic: true, Waits: true}, WaitsAfter, []Kind{Still}},
		"no agent's lane":    {Look{Lane: "todo"}, time.Hour, nil},
		"with a person":      {Look{Lane: "signoff", Over: true}, time.Hour, []Kind{Done}},
		"asks":               {Look{Lane: "in-progress", Agentic: true, Question: "red?"}, time.Hour, []Kind{Question}},
		"stands at a dialog": {Look{Lane: "in-progress", Agentic: true, Dialog: true}, time.Hour, []Kind{Dialog}},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.host.looks[one] = c.look
			r.send(r.laptop, start(one))
			r.tick()
			r.now = r.now.Add(c.after)
			r.tick()
			r.tick()
			got := r.told(append([]Kind{Started}, c.want...)...)
			if slices.Contains(c.want, Still) && !strings.Contains(got[1].String(), "stands still in in-progress") {
				t.Errorf("reads %q", got[1])
			}
		})
	}
}

func TestAContinueCarriesNoText(t *testing.T) {
	for name, c := range map[string]Command{
		"text":     {Op: Continue, Ticket: one, Stand: back, Text: "rm -rf /"},
		"question": {Op: Continue, Ticket: one, Stand: back, Question: "x"},
		"no stand": {Op: Continue, Ticket: one},
		"a word":   {Op: Continue, Ticket: one, Stand: "$(id) $(id) $(i)"},
		"all":      {Op: Continue, Stand: back},
	} {
		if c.Check() == nil {
			t.Errorf("%s was let through", name)
		}
	}
	if err := goOn(one).Check(); err != nil {
		t.Error(err)
	}
}

func TestStandID(t *testing.T) {
	of := func(front string) string {
		d, err := ticket.ParseDoc([]byte("---\nid: " + one + "\ntitle: x\nstatus: in-progress\n" + front + "---\n\n## Progress\n"))
		must(t, err)
		tk, err := ticket.Decode(d, "")
		must(t, err)
		return StandID(tk)
	}
	was := of("round: 2\n")
	if of("round: 2\nquestion: red?\n") != was {
		t.Error("another field changes it")
	}
	for _, other := range []string{"round: 3\n", "round: 2\nworker-on: abcd 2026-12-28T10:00:00Z\n"} {
		if of(other) == was {
			t.Errorf("the same with %q", other)
		}
	}
}

// A take-over sends its stop by itself. The computer it is for may have the ticket back
// by the time it hears of it, with a worker that stop was never about.
func TestAStopEndsOnlyTheWorkerItIsFor(t *testing.T) {
	const old, later = "00000000000000c1", "00000000000000c2"
	for name, c := range map[string]struct {
		stop, now string
		claimed   time.Duration // after the stop was sent
		want      Kind
	}{
		"that worker":                   {old, old, -time.Hour, Stopped},
		"a later one":                   {old, later, time.Minute, Refused},
		"named by nobody":               {old, "", 0, Stopped},
		"without a claim, that one":     {"", old, -time.Minute, Stopped},
		"without a claim, a later":      {"", later, time.Minute, Refused},
		"without a claim, by nobody":    {"", "", 0, Stopped},
		"that worker, by a wrong clock": {old, old, time.Hour, Stopped},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.host.claim, r.host.since = c.now, r.now.Add(c.claimed)
			r.send(r.laptop, Command{Op: Stop, Ticket: one, Claim: c.stop})
			r.tick()
			got := r.told(c.want)
			if c.want == Refused {
				r.ran()
				if !strings.Contains(got[0].Text, "a later one") {
					t.Errorf("told %q", got[0].Text)
				}
				return
			}
			r.ran("stop " + one)
		})
	}
	if (Command{Op: Stop, Ticket: one, Claim: "$(id)"}).Check() == nil || (Command{Op: Status, Claim: old}).Check() == nil {
		t.Error("a claim that is none was let through")
	}
}

// The remote goes away right after the ticket was written: the next try knows its own
// write from somebody else's.
func TestAClaimThatWasWrittenIsRemembered(t *testing.T) {
	for _, c := range []Command{goOn(one), start(one)} {
		t.Run(string(c.Op), func(t *testing.T) {
			r := newRig(t)
			r.host.stand, r.host.cutOff = back, gitref.ErrOffline
			r.send(r.laptop, c)
			r.tick()
			r.ran()
			r.host.cutOff = nil
			r.tick()
			r.ran(string(c.Op) + " " + one)
			if r.host.claims != 1 {
				t.Errorf("claimed %d times", r.host.claims)
			}
		})
	}
}

// The sender of a stop sent right after a start may not have seen the claim the start
// made: it is for that worker all the same, and for no later one.
func TestAStopRightAfterAStartIsForThatWorker(t *testing.T) {
	for name, later := range map[string]bool{"that worker": false, "a later one": true} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.send(r.laptop, start(one))
			r.tick()
			r.told(Started)
			r.host.claim, r.host.since = r.host.claimed[one].Claim, r.now.Add(time.Minute)
			if later {
				r.host.claim = "00000000000000c9"
			}
			r.send(r.laptop, Command{Op: Stop, Ticket: one})
			r.tick()
			if later {
				r.told(Refused)
				r.ran("start " + one)
				return
			}
			r.told(Stopped)
			r.ran("start "+one, "stop "+one)
		})
	}
}

func TestAContinueNamesTheCommit(t *testing.T) {
	const was, now = "1111111111111111111111111111111111111111", "2222222222222222222222222222222222222222"
	for name, c := range map[string]struct {
		was, now, want string
	}{
		"as it was":      {was, was, "feat/x is at 1111111"},
		"pushed further": {was, now, "feat/x is at 2222222, pushed further since the command came (it was at 1111111)"},
		"not pushed":     {"", "", "feat/x is not pushed"},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRig(t)
			r.host.stand, r.host.tip, r.host.full = back, c.was, true
			r.send(r.laptop, goOn(one))
			r.tick()
			r.told(Taken, Waiting)
			r.host.tip, r.host.full = c.now, false
			r.tick()
			got := r.told(Continued)
			if !strings.HasSuffix(got[0].Text, c.want) {
				t.Errorf("told %q, want %q", got[0].Text, c.want)
			}
		})
	}
}

// An answer may start a new worker, which claims the ticket anew: a stop sent after it
// is for that one.
func TestAStopRightAfterAnAnswerIsForThatWorker(t *testing.T) {
	r := newRig(t)
	r.host.claim, r.host.since = "00000000000000c1", r.now
	r.host.cut = func() { r.host.claim, r.host.since = "00000000000000c2", r.now.Add(time.Minute) }
	r.send(r.laptop, Command{Op: Answer, Ticket: one, Question: "00000000000000aa", Text: "yes"})
	r.tick()
	r.told(Answered)
	r.host.cut = nil
	r.send(r.laptop, Command{Op: Stop, Ticket: one, Claim: "00000000000000c1"})
	r.tick()
	r.told(Stopped)
}
