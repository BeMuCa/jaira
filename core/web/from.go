package web

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// laneByID is the bulk move's from. A plain map keeps the last of a key sent
// twice, which would drop a lane check without a word; here two lanes for one
// key refuse the request.
type laneByID map[string]string

func (m *laneByID) UnmarshalJSON(raw []byte) error {
	d := json.NewDecoder(bytes.NewReader(raw))
	if t, err := d.Token(); err != nil || t == nil {
		return err
	} else if t != json.Delim('{') {
		return fmt.Errorf("from is an object of ticket and lane: %w", ErrInvalid)
	}
	if *m == nil {
		*m = laneByID{}
	}
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return err
		}
		id, lane := key.(string), ""
		if err := d.Decode(&lane); err != nil {
			return err
		}
		if first, ok := (*m)[id]; ok && first != lane {
			return fmt.Errorf("from names two lanes for %q: %w", id, ErrInvalid)
		}
		(*m)[id] = lane
	}
	return nil
}
