package hooks

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"toolshed/internal/journal"
)

// Records is what Verify needs to know about the state of the library.
type Records interface {
	Seq() int64
	Has(id string) bool
	Forgotten() map[string]bool
}

// Verify checks that the deliveries in the outbox of dir fit the records and
// returns what is wrong, one line per finding.
func Verify(dir string, records Records) ([]string, error) {
	pending, err := readOutbox(outboxPath(dir))
	if err != nil {
		return nil, err
	}
	var found []string
	seen := map[string]bool{}
	forgotten := records.Forgotten()
	for _, p := range pending {
		report := func(format string, args ...any) {
			found = append(found, fmt.Sprintf("%s: delivery %s: ", OutboxFile, p.ID)+fmt.Sprintf(format, args...))
		}
		if seen[p.ID] {
			report("is there twice")
		}
		seen[p.ID] = true

		var msg message
		if err := json.Unmarshal(p.Body, &msg); err != nil {
			report("the body cannot be read: %v", err)
			continue
		}
		var seq int64
		if _, err := fmt.Sscanf(msg.ID, "evt-%d", &seq); err != nil {
			report("%q is not the ID of an event", msg.ID)
		} else if seq > records.Seq() {
			report("is about event %d, but the last event is %d", seq, records.Seq())
		}
		if p.ID != msg.ID+"-"+p.Hook {
			report("does not match event %s for hook %s", msg.ID, p.Hook)
		}
		if msg.Type != p.Event || !slices.Contains(journal.Types, msg.Type) {
			report("has the event type %q, the body has %q", p.Event, msg.Type)
			continue
		}
		var ref struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(msg.Data, &ref); err != nil || !records.Has(ref.ID) {
			group, _, _ := strings.Cut(msg.Type, ".")
			report("is about %s %q, which does not exist", group, ref.ID)
		}
		ev := journal.Event{Type: msg.Type, Data: msg.Data}
		if _, left, err := ev.Forget(forgotten); err == nil && left {
			report("has personal data of %s, who is forgotten", ref.ID)
		}
	}
	return found, nil
}
