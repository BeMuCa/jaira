package desk

import (
	"toolshed/internal/journal"
	"toolshed/internal/model"
	"toolshed/internal/store"
)

// AddMember adds a new member. ID, Blocked and Forgotten of m are ignored; JoinedAt is
// kept when it is set, because imported members joined earlier.
func (d *Desk) AddMember(m model.Member) (store.MemberRow, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if m.Tier == "" {
		m.Tier = model.TierBasic
	}
	m = m.Clean()
	if err := m.Validate(); err != nil {
		return store.MemberRow{}, invalid(err)
	}
	if other, taken := d.store.MemberByEmail(m.Email); taken {
		e := answer(Refused, CodeEmailTaken, "email_taken", other.ID, m.Email)
		e.Field = "email"
		return store.MemberRow{}, e
	}
	now := d.now()
	m.ID, m.Blocked, m.Forgotten = d.store.NextMemberID(), false, false
	if m.JoinedAt.IsZero() {
		m.JoinedAt = now
	}
	if err := d.commit(now, journal.MemberAdded, m); err != nil {
		return store.MemberRow{}, err
	}
	return d.member(m.ID)
}

// Block keeps a member from borrowing. Returning stays possible. Blocking a
// member twice changes nothing.
func (d *Desk) Block(id string) (store.MemberRow, error) {
	return d.setBlocked(id, true, journal.MemberBlocked)
}

// Unblock lets a member borrow again.
func (d *Desk) Unblock(id string) (store.MemberRow, error) {
	return d.setBlocked(id, false, journal.MemberUnblocked)
}

func (d *Desk) setBlocked(id string, blocked bool, eventType string) (store.MemberRow, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	m, err := d.member(id)
	if err != nil {
		return store.MemberRow{}, err
	}
	if m.Forgotten {
		return store.MemberRow{}, refuse(CodeMemberForgotten, id)
	}
	if m.Blocked == blocked {
		return m, nil
	}
	if err := d.commit(d.now(), eventType, store.Ref{ID: id}); err != nil {
		return store.MemberRow{}, err
	}
	return d.member(id)
}

// Forget erases name, email and phone of a member from everything the program
// keeps. The loans stay, with "former member" in the place of the name. It is
// refused while the member has something at home, because then the desk still
// needs to know who it is.
func (d *Desk) Forget(id string) (store.MemberRow, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	m, err := d.member(id)
	if err != nil {
		return store.MemberRow{}, err
	}
	if m.Forgotten {
		return store.MemberRow{}, refuse(CodeMemberForgotten, id)
	}
	if m.OpenLoans > 0 {
		return store.MemberRow{}, refuse(CodeOpenLoans, id, m.OpenLoans)
	}
	ev, err := d.store.Append(d.now(), d.by, journal.MemberForgotten, store.Ref{ID: id})
	if err != nil {
		return store.MemberRow{}, err
	}
	// Subscribers with a file of their own erase the member there when they get the
	// event.
	err = d.store.EraseForgotten()
	d.bus.Publish(ev)
	if err != nil {
		return store.MemberRow{}, err
	}
	return d.member(id)
}

func (d *Desk) member(id string) (store.MemberRow, error) {
	m, ok := d.store.Member(id, d.Today())
	if !ok {
		return store.MemberRow{}, notFound("member", id, "")
	}
	return m, nil
}
