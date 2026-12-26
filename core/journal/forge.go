package journal

import (
	"encoding/json"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/BeMuCa/jaira/core/pr"
	"github.com/BeMuCa/jaira/core/ticket"
)

// Forge is when merged pull requests and releases were last asked for.
type Forge struct {
	// Since is when the journal began: what was merged before is history, not
	// news.
	Since time.Time `json:"since"`
	// ReadAt is the last time the forge answered in full.
	ReadAt time.Time `json:"read_at,omitzero"`
	// Problem is why the last try did not, "" when it did.
	Problem string `json:"problem,omitempty"`
}

// Forge reads that record; the zero value means nobody asked yet.
func (j *Journal) Forge() (f Forge) {
	b, err := os.ReadFile(j.file("forge.json"))
	if err != nil || json.Unmarshal(b, &f) != nil {
		return Forge{}
	}
	return f
}

// ReadForge asks for the merged pull requests and the releases and appends
// those since the journal began that it does not hold yet.
func (j *Journal) ReadForge(ask func() (*pr.History, error), now time.Time) error {
	f := j.Forge()
	if f.Since.IsZero() {
		f.Since = now.UTC().Truncate(time.Second)
	}
	h, askErr := ask()
	if h != nil {
		var facts []Entry
		for _, m := range h.Merged {
			if !m.At.Before(f.Since) {
				facts = append(facts, Entry{At: m.At, Kind: Merged, Tickets: m.Tickets, Ref: "#" + strconv.Itoa(m.Number), Text: m.Title})
			}
		}
		for _, r := range h.Released {
			if !r.At.Before(f.Since) {
				facts = append(facts, Entry{At: r.At, Kind: Release, Ref: r.Tag, Text: r.Name})
			}
		}
		if err := j.AddFacts(byTime(facts)); err != nil {
			return err
		}
	}
	f.Problem = ""
	if askErr != nil {
		f.Problem = OneLine(askErr.Error())
	} else {
		f.ReadAt = now.UTC().Truncate(time.Second)
	}
	b, err := json.Marshal(f)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(j.Dir, 0o700); err != nil {
		return err
	}
	return errors.Join(askErr, ticket.WriteAtomic(j.file("forge.json"), b))
}
