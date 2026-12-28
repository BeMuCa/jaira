package store

import (
	"bytes"
	"fmt"
	"maps"
	"slices"

	"toolshed/internal/journal"
	"toolshed/internal/model"
)

// checker collects what is wrong with the records.
type checker struct {
	*Store
	found []string
}

func (c *checker) report(format string, args ...any) {
	c.found = append(c.found, fmt.Sprintf(format, args...))
}

// Verify checks every kind of state against every other and returns what does
// not fit together, one line per finding. State that is added to the store gets
// its check here.
func (s *Store) Verify() []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	c := &checker{Store: s}
	c.checkItems()
	c.checkMembers()
	c.checkLoans()
	c.checkCopies()
	c.checkReminders()
	c.checkNumbers()
	c.checkLog()
	return c.found
}

func (c *checker) checkItems() {
	for _, it := range sortedRecords(c.items) {
		if err := it.Validate(); err != nil {
			c.report("%s: %v", it.ID, err)
		}
	}
}

func (c *checker) checkMembers() {
	emails := map[string]string{}
	for _, m := range sortedRecords(c.members) {
		if err := m.Validate(); err != nil {
			c.report("%s: %v", m.ID, err)
		}
		if m.Forgotten && m != m.Forget() {
			c.report("%s: is forgotten, but there is still personal data", m.ID)
		}
		if first := emails[m.Email]; m.Email != "" && first != "" {
			c.report("%s: has the same email as %s", m.ID, first)
		} else {
			emails[m.Email] = m.ID
		}
	}
}

func (c *checker) checkLoans() {
	for _, l := range sortedRecords(c.loans) {
		if _, ok := c.items[l.ItemID]; !ok {
			c.report("%s: item %s does not exist", l.ID, l.ItemID)
		}
		m, ok := c.members[l.MemberID]
		if !ok {
			c.report("%s: member %s does not exist", l.ID, l.MemberID)
		}
		if l.DueOn.IsZero() || l.LentAt.IsZero() {
			c.report("%s: lent or due day is missing", l.ID)
		}
		if l.FeeCents < 0 || l.Renewals < 0 {
			c.report("%s: fee or renewals are negative", l.ID)
		}
		if l.Open() && l.FeeCents != 0 {
			c.report("%s: has a fee of %s, but was not returned", l.ID, model.FormatMoney(l.FeeCents))
		}
		if l.Open() && m.Forgotten {
			c.report("%s: is open, but member %s is forgotten", l.ID, m.ID)
		}
	}
}

// checkCopies compares the open loans with the copies there are and with the
// number of lent copies that the item lists use.
func (c *checker) checkCopies() {
	lent := map[string]int{}
	for _, l := range c.loans {
		if l.Open() {
			lent[l.ItemID]++
		}
	}
	for _, id := range sortedIDs(c.items) {
		if copies := c.items[id].Copies; lent[id] > copies {
			c.report("%s: %d copies are lent, but there are only %d", id, lent[id], copies)
		}
		if c.out[id] != lent[id] {
			c.report("%s: %d copies are counted as lent, but the number of open loans is %d", id, c.out[id], lent[id])
		}
	}
}

func (c *checker) checkReminders() {
	for _, id := range sortedIDs(c.reminded) {
		if l, ok := c.loans[id]; !ok || !l.Open() {
			c.report("%s: has a reminder, but is not an open loan", id)
		}
	}
}

// checkNumbers looks at what the next IDs and the next event are derived from.
func (c *checker) checkNumbers() {
	checkIDs(c, model.ItemPrefix, c.items, c.lastItem)
	checkIDs(c, model.MemberPrefix, c.members, c.lastMember)
	checkIDs(c, model.LoanPrefix, c.loans, c.lastLoan)
	if c.firstSeq > 0 && c.firstSeq != c.snapshotSeq+1 {
		c.report("journal: begins with event %d, but the snapshot ends with event %d", c.firstSeq, c.snapshotSeq)
	}
}

func checkIDs[T any](c *checker, prefix string, records map[string]T, last int) {
	for _, id := range sortedIDs(records) {
		if n, ok := model.IDNumber(prefix, id); !ok {
			c.report("%s: is not an ID like %s-1", id, prefix)
		} else if n > last {
			c.report("%s: is beyond the last ID given out, number %d", id, last)
		}
	}
}

// checkLog compares the log with the records: what it noted last about a field
// must be the value the record has. The log of a library with a snapshot of
// format 1 does not reach back to the beginning, so changes may be missing there.
func (c *checker) checkLog() {
	var last int64
	noted := map[string]Changes{}
	renewals, returns := map[string]int{}, map[string]int{}
	for _, e := range c.log {
		if e.Seq <= last {
			c.report("log: event %d follows event %d", e.Seq, last)
		}
		last = e.Seq
		id := e.about()
		if c.record(id) == nil {
			c.report("log: event %d is about %q, which does not exist", e.Seq, id)
		}
		if noted[id] == nil {
			noted[id] = Changes{}
		}
		maps.Copy(noted[id], e.Changes)
		switch e.Type {
		case journal.LoanRenewed:
			renewals[id]++
		case journal.LoanReturned:
			returns[id]++
		}
	}
	if seq := c.journal.Seq(); last > seq {
		c.report("log: has event %d, but the last event is %d", last, seq)
	}
	for _, id := range sortedIDs(noted) {
		c.compare(id, noted[id])
	}
	for _, l := range sortedRecords(c.loans) {
		if renewals[l.ID] > l.Renewals {
			c.report("%s: was renewed %d times, but the log has %d renewals", l.ID, l.Renewals, renewals[l.ID])
		}
		if n := returns[l.ID]; n > 1 || (n == 1 && l.Open()) {
			c.report("%s: is %s, but the log has %d returns", l.ID, openOrReturned(l), n)
		}
	}
}

// compare checks the record id against the last values in the log.
func (c *checker) compare(id string, noted Changes) {
	record := c.record(id)
	if record == nil {
		return
	}
	fields := fieldsOf(record)
	for _, field := range slices.Sorted(maps.Keys(noted)) {
		if !bytes.Equal(fields[field], noted[field]) {
			c.report("%s: %s is %s, but the log says %s", id, field, fields[field], noted[field])
		}
	}
}

func openOrReturned(l model.Loan) model.LoanStatus {
	if l.Open() {
		return model.LoanOpen
	}
	return model.LoanReturned
}

// Has reports whether there is a record with this ID.
func (s *Store) Has(id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.record(id) != nil
}

// record returns the item, member or loan with this ID, or nil.
func (s *Store) record(id string) any {
	if it, ok := s.items[id]; ok {
		return it
	}
	if m, ok := s.members[id]; ok {
		return m
	}
	if l, ok := s.loans[id]; ok {
		return l
	}
	return nil
}
