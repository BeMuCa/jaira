package settings

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/BeMuCa/jaira/core/refsync"
	"github.com/BeMuCa/jaira/core/snapshot"
)

// The things jaira repeats by itself whose interval a person can change, by the name
// settings.json has for them. "fetch" and "snapshot" had a field of their own before
// there was a list, and keep it.
const (
	EveryFetch        = "fetch"
	EverySnapshot     = "snapshot"
	EveryPullRequests = "pull-requests"
	EveryReleaseCheck = "release-check"
	EveryBoardFiles   = "board-files"
	EveryBoardRefs    = "board-refs"
	EveryBoardReparse = "board-reparse"
	EveryWebFetch     = "web-fetch"
	EveryComputers    = "other-computers"
	// The cockpit's; hooks/intervals.ts there has the same table.
	EveryCockpitMessages     = "cockpit-messages"
	EveryCockpitPhone        = "cockpit-phone"
	EveryCockpitPhoneAsks    = "cockpit-phone-asks"
	EveryCockpitPullRequests = "cockpit-pull-requests"
	EveryCockpitCleanup      = "cockpit-cleanup"
)

// Where a recurring task runs.
const (
	InCommands = "beside commands"
	InBoard    = "open board"
	InWeb      = "jaira web"
	InWorkers  = "workers"
	InCockpit  = "cockpit"
)

// Recurring is one thing jaira does again and again without being asked.
type Recurring struct {
	// ID is what settings.json and the record of the last run call it.
	ID string
	// Name and Does say to a person what it is, Does in one sentence.
	Name, Does string
	In         string
	Default    time.Duration
	// Min is the shortest interval that counts, and Why what it protects.
	Min time.Duration
	Why string
	// Max is the longest one, 0 for longest, and Till what would stop working above it.
	Max  time.Duration
	Till string
	// Fixed is why the interval cannot be changed; "" when it can.
	Fixed string
	// Also is what starts it besides the interval; "" for nothing.
	Also string
}

// Recurrings is all of them. A new timer has to be entered here, or in the list of
// timers that are none in recurring_test.go, which finds it otherwise.
var Recurrings = []Recurring{
	{ID: EveryFetch, Name: "Fetch the refs", In: InCommands + ", " + InBoard, Default: refsync.DefaultFetchEvery, Min: time.Minute,
		Does: "Fetches tickets, milestones, people and messages from the remote; a command only starts it beside itself and never waits.",
		Why:  "each one asks the server your whole team shares",
		Also: "the start of the board; 'jaira fetch'; and the commands that have to know the newest state themselves: pull, msg, handover, reject, inbox --fetch, people trust and distrust, mailbox, whoami, answering on, steer, and 'jaira worker' with --on, continue, watch and listen"},
	{ID: "journal", Name: "Journal of merges and releases", In: InCommands + ", " + InWeb,
		Does:  "Asks gh or glab for merged pull requests and releases and writes them into the journal.",
		Fixed: "it goes with the fetch: change that one",
		Also:  "'jaira journal sync'"},
	{ID: "unsent", Name: "Send what is waiting", In: InCommands, Default: refsync.ResendEvery,
		Does:  "Tries again to send what a command could not, as the remote was away.",
		Fixed: "it only runs while something waits, and only when you run a command",
		Also:  "every fetch, which sends first"},
	{ID: EveryPullRequests, Name: "State of your pull requests", In: InCommands + ", " + InBoard, Default: refsync.PRInterval, Min: 5 * time.Minute,
		Does: "Asks GitHub or GitLab for comments, merges and review requests, for the inbox.",
		Why:  "the forge counts how often you ask and stops answering",
		Also: "no other way: it comes with a fetch once its interval is over, so never more often than that"},
	{ID: EverySnapshot, Name: "Backup of the board", In: InCommands, Default: snapshot.DefaultEvery, Min: time.Hour,
		Does: "Writes the whole board as files onto the snapshot branch.",
		Why:  "each one is a commit pushed to the remote",
		Also: "'jaira snapshot'"},
	{ID: EveryReleaseCheck, Name: "Look for a new jaira", In: InCommands + ", " + InBoard, Default: time.Hour, Min: 15 * time.Minute,
		Does: "Asks GitHub which jaira is the newest.",
		Why:  "GitHub answers a computer without a login 60 times an hour",
		Also: "'jaira self upgrade --check'"},
	{ID: "board-version", Name: "Show a new jaira", In: InBoard, Default: time.Minute,
		Does:  "Reads what the last look for a new jaira found, for the corner of the board.",
		Fixed: "it reads one small file on this computer"},
	{ID: EveryBoardFiles, Name: "Look at the ticket files", In: InBoard, Default: 2 * time.Second, Min: time.Second,
		Does: "Asks each ticket file whether it changed and reads those that did.",
		Why:  "on a big board every look costs time on the processor",
		Max:  10 * time.Second, Till: "the board wakes with it, and everything else there waits for that",
		Also: "a change the system reports, at once; and what you do on the board"},
	{ID: EveryBoardRefs, Name: "Look at the refs in the clone", In: InBoard, Default: 30 * time.Second, Min: 10 * time.Second,
		Does: "Asks git whether a ref moved in this clone; it asks no remote.",
		Why:  "each one starts git",
		Also: "a change the system reports, and every fetch"},
	{ID: EveryBoardReparse, Name: "Read every ticket anew", In: InBoard, Default: 15 * time.Minute, Min: time.Minute,
		Does: "Reads all ticket files, also those that look unchanged.",
		Why:  "it reads and parses the whole board",
		Also: "the start of the board"},
	{ID: "board-watch", Name: "Watch new folders", In: InBoard + ", " + InWeb, Default: 2 * time.Second,
		Does:  "Asks the system to report changes in folders that were not there before.",
		Fixed: "it only looks whether the folders exist; without it their changes would show late"},
	{ID: EveryWebFetch, Name: "Fetch for the page", In: InWeb, Default: time.Minute, Min: 30 * time.Second,
		Does: "Fetches the refs of the projects somebody looks at on the page, the others every 10 minutes, or at this interval where it is longer.",
		Why:  "each one asks the server your whole team shares",
		Also: "the opening of a project on the page. A change counts from the next start of 'jaira web'"},
	{ID: "web-page", Name: "Reload the page", In: InWeb, Default: time.Minute,
		Does:  "The page in the browser reads its data again, messages every 15 seconds and what waits for an answer every few.",
		Fixed: "it asks only the jaira on this computer, and changes are pushed to it at once anyway"},
	{ID: EveryComputers, Name: "Workers on other computers", In: InWorkers, Default: 20 * time.Second, Min: 10 * time.Second,
		Does: "'jaira worker watch' and 'jaira worker listen' ask the remote for news of your other computers.",
		Why:  "each one asks the server your whole team shares",
		Max:  time.Minute, Till: "after about a minute and a half the other computer takes this one for switched off",
		Also: "no other way; 'jaira worker watch --every' sets it for one call"},
	{ID: "remote-overview", Name: "Tell the overview who works", In: InWorkers, Default: 10 * time.Minute,
		Does:  "'jaira worker listen' tells your other computers when a worker only went from working to idle or back.",
		Fixed: "workers do that with every answer; everything else is told at once"},
	{ID: "pr-watch", Name: "Watch a pull request", In: InWorkers, Default: time.Minute,
		Does:  "'jaira pr --watch' asks the forge until something changed.",
		Fixed: "it is chosen in the call, with --every"},
	{ID: "cockpit-minute", Name: "The cockpit's look at the board", In: InCockpit, Default: time.Minute,
		Does:  "Reads the board, the workers and who waits, and wakes the teamlead where something stands still.",
		Fixed: "the countdown of the prompt cache and the standstill of a worker are counted in minutes",
		Also:  "the start of the session, the end of every answer, and every button"},
	{ID: EveryCockpitMessages, Name: "Messages for the teamlead", In: InCockpit, Default: 20 * time.Second, Min: 15 * time.Second,
		Does: "Asks whether a message came for your teamlead ('jaira answering', 'jaira steer'), in the teamlead's session alone.",
		Why:  "jaira asks the remote for messages at most every 15 seconds, for all sessions together",
		Max:  10 * time.Minute, Till: "what you write from your other computer counts for an hour only",
		Also: "no other way. Above one minute a message takes longer than 'jaira steer' says"},
	{ID: EveryCockpitPhone, Name: "Decisions from the phone", In: InCockpit, Default: 10 * time.Second, Min: 5 * time.Second,
		Does: "Takes what you decided on a phone, while one is registered, and answers from other sessions.",
		Why:  "each one starts a jaira",
		Max:  time.Minute, Till: "you wait at the phone for it",
		Also: "the minute's look at the board, and a question from an open page"},
	{ID: EveryCockpitPhoneAsks, Name: "Questions from an open page", In: InCockpit, Default: 2 * time.Second, Min: time.Second,
		Does: "Looks whether the open page on a phone asks for something, while one is open.",
		Why:  "more often than every second nobody notices",
		Max:  10 * time.Second, Till: "the page gives up on a question after a minute"},
	{ID: EveryCockpitPullRequests, Name: "Pull requests in the Overview", In: InCockpit, Default: 5 * time.Minute, Min: time.Minute,
		Does: "Asks the forge for the open pull requests, while the Overview is open.",
		Why:  "the forge counts how often you ask and stops answering",
		Also: "the opening of the Overview"},
	{ID: EveryCockpitCleanup, Name: "Clear away merged tickets", In: InCockpit, Default: 10 * time.Minute, Min: 5 * time.Minute,
		Does: "Closes the tabs and removes the worktrees of tickets whose pull request is merged; only inside Herdr.",
		Why:  "it asks the forge about every ticket that has a tab",
		Also: "every round of a teamlead"},
	{ID: "cockpit-new-pr", Name: "Look for a new pull request", In: InCockpit, Default: time.Minute,
		Does:  "After an acceptance, looks for the pull request that is about to be opened.",
		Fixed: "it ends by itself after 20 looks"},
	{ID: "cockpit-workers", Name: "The Workers tab", In: InCockpit, Default: 5 * time.Second,
		Does:  "Reads who works on what, while the tab is open.",
		Fixed: "it goes with the moving picture there and stops when you leave the tab"},
}

// RecurringByID is the one with this name, the zero Recurring for none.
func RecurringByID(id string) Recurring {
	for _, r := range Recurrings {
		if r.ID == id {
			return r
		}
	}
	return Recurring{}
}

// everyEntries is "every" by name, a map to write into. With an error it is empty.
func (s Settings) everyEntries() (map[string]json.RawMessage, error) {
	var all map[string]json.RawMessage
	if len(s.Every) > 0 && json.Unmarshal(s.Every, &all) != nil {
		return map[string]json.RawMessage{}, errors.New(`"every" in settings.json is no list of names and times, as in {"board-refs": "1m"}`)
	}
	if all == nil { // null, too
		all = map[string]json.RawMessage{}
	}
	return all, nil
}

// EveryProblem says that "every" cannot be read, so that all intervals under it have
// their default; "" when it can.
func (s Settings) EveryProblem() string {
	if _, err := s.everyEntries(); err != nil {
		return `"every" in settings.json cannot be read: the defaults count`
	}
	return ""
}

// written is what settings.json has for the interval, "" for nothing. A value that is no
// text comes as it stands there, which is no time either.
func (s Settings) written(id string) string {
	switch id {
	case EveryFetch:
		return strings.TrimSpace(s.FetchEvery)
	case EverySnapshot:
		return strings.TrimSpace(s.SnapshotEvery)
	}
	all, _ := s.everyEntries() // EveryProblem says when it cannot be read
	var text string
	if raw := all[id]; json.Unmarshal(raw, &text) != nil {
		return string(raw)
	}
	return strings.TrimSpace(text)
}

// Interval is how often the recurring task runs: what settings.json says, else the
// default, and never outside of its bounds.
func (s Settings) Interval(id string) time.Duration {
	r := RecurringByID(id)
	if r.Fixed != "" {
		return r.Default
	}
	return min(max(every(s.written(id), r.Default), r.Min), r.longest())
}

// IntervalProblem says why what settings.json has for the interval does not count, ""
// when it does or there is nothing.
func (s Settings) IntervalProblem(id string) string {
	w, r := s.written(id), RecurringByID(id)
	if w == "" || r.Fixed != "" {
		return ""
	}
	if err := r.check(w); err != nil {
		return fmt.Sprintf("settings.json says %q: %v, so %s counts", w, err, ShortDuration(s.Interval(id)))
	}
	return ""
}

// longest is Max, or where that is 0 what keeps a slip of the finger from switching a
// task off for good.
func (r Recurring) longest() time.Duration { return cmp.Or(r.Max, 90*24*time.Hour) }

// Bounds says between what the interval has to be, and why.
func (r Recurring) Bounds() string {
	low := "at least " + ShortDuration(r.Min) + ", as " + r.Why
	if r.Max == 0 {
		return low
	}
	return low + "; at most " + ShortDuration(r.Max) + ", as " + r.Till
}

func (r Recurring) check(value string) error {
	d, err := time.ParseDuration(value)
	switch {
	case err != nil || d <= 0:
		return fmt.Errorf("it takes a time like 90s, 10m or 72h")
	case d < r.Min || r.Max > 0 && d > r.Max:
		return errors.New(r.Bounds())
	case d > r.longest():
		return fmt.Errorf("at most %s", ShortDuration(r.longest()))
	}
	return nil
}

// SetInterval writes the interval into settings.json; "" goes back to the default.
func SetInterval(id, value string) (Settings, error) {
	r := RecurringByID(id)
	if r.ID == "" || r.Fixed != "" {
		return Settings{}, fmt.Errorf("%q has no interval that can be changed", id)
	}
	if value = strings.TrimSpace(value); value != "" {
		if err := r.check(value); err != nil {
			return Settings{}, err
		}
	}
	var bad error
	now, err := Update(func(s *Settings) {
		switch id {
		case EveryFetch:
			s.FetchEvery = value
		case EverySnapshot:
			s.SnapshotEvery = value
		default:
			all, err := s.everyEntries()
			if err != nil {
				bad = fmt.Errorf("%w. Nothing was saved: repair it by hand", err)
				return
			}
			delete(all, id)
			if value != "" {
				all[id] = json.RawMessage(strconv.Quote(value))
			}
			if s.Every = nil; len(all) > 0 {
				s.Every, bad = json.Marshal(all)
			}
		}
	})
	return now, errors.Join(bad, err)
}

// ShortDuration is d without the units that are zero: 10m, not 10m0s.
func ShortDuration(d time.Duration) string {
	s := d.String()
	if strings.HasSuffix(s, "m0s") {
		s = strings.TrimSuffix(s, "0s")
	}
	if strings.HasSuffix(s, "h0m") {
		s = strings.TrimSuffix(s, "0m")
	}
	return s
}
