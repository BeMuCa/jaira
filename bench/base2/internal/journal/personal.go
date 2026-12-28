package journal

import (
	"encoding/json"
	"fmt"

	"toolshed/internal/model"
)

// personal names the event types whose data tells who a member is, and says what
// is put in the place of each field when the member is forgotten. The field "id"
// of the data is the ID of the member.
var personal = map[string]map[string]string{
	MemberAdded: {"name": model.FormerMember, "email": "", "phone": ""},
}

// Forget returns the event without the personal data of the members that are
// forgotten. changed is false when there was nothing to erase.
func (ev Event) Forget(forgotten map[string]bool) (clean Event, changed bool, err error) {
	fields := personal[ev.Type]
	if fields == nil {
		return ev, false, nil
	}
	var ref struct {
		ID string `json:"id"`
	}
	if err := ev.Decode(&ref); err != nil || !forgotten[ref.ID] {
		return ev, false, err
	}
	// Fields the program does not know stay as they are.
	var data map[string]any
	if err := ev.Decode(&data); err != nil {
		return ev, false, err
	}
	for field, instead := range fields {
		if data[field] != nil && data[field] != instead {
			data[field], changed = instead, true
		}
	}
	if !changed {
		return ev, false, nil
	}
	if ev.Data, err = json.Marshal(data); err != nil {
		return ev, false, fmt.Errorf("event %d (%s): %w", ev.Seq, ev.Type, err)
	}
	return ev, true, nil
}
