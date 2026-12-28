package hooks

import (
	"encoding/json"
	"fmt"

	"toolshed/internal/journal"
)

// EraseForgotten removes the personal data of forgotten members from the outbox
// in dir. It is for programs without a running Dispatcher, which does the same
// when a member is forgotten.
func EraseForgotten(dir string, forgotten map[string]bool) error {
	if len(forgotten) == 0 {
		return nil
	}
	path := outboxPath(dir)
	pending, err := readOutbox(path)
	if err != nil {
		return err
	}
	changed, err := eraseBodies(pending, forgotten)
	if err != nil {
		return fmt.Errorf("%s: %w", OutboxFile, err)
	}
	if !changed {
		return nil
	}
	return writeOutbox(path, pending)
}

// eraseBodies changes the bodies that hold personal data of forgotten members.
// The deliveries themselves are still made, with the same ID.
func eraseBodies(pending []*delivery, forgotten map[string]bool) (changed bool, err error) {
	for _, p := range pending {
		var msg message
		if err := json.Unmarshal(p.Body, &msg); err != nil {
			return changed, fmt.Errorf("delivery %s: %w", p.ID, err)
		}
		ev, erased, err := journal.Event{Type: msg.Type, Data: msg.Data}.Forget(forgotten)
		if err != nil {
			return changed, fmt.Errorf("delivery %s: %w", p.ID, err)
		}
		if !erased {
			continue
		}
		msg.Data = ev.Data
		if p.Body, err = json.Marshal(msg); err != nil {
			return changed, err
		}
		changed = true
	}
	return changed, nil
}

// forget erases the member an event is about from the deliveries that are still
// to be made. The outbox is written in any case, because the file may hold more
// than that.
func (d *Dispatcher) forget(ev journal.Event) error {
	var ref struct {
		ID string `json:"id"`
	}
	if err := ev.Decode(&ref); err != nil {
		return err
	}
	if _, err := eraseBodies(d.pending, map[string]bool{ref.ID: true}); err != nil {
		return err
	}
	return d.save()
}
