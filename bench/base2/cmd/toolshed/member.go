package main

import (
	"fmt"
	"strconv"

	"toolshed/internal/desk"
	"toolshed/internal/hooks"
	"toolshed/internal/model"
	"toolshed/internal/store"
	"toolshed/internal/textutil"
)

func (a *app) memberAdd(cmd *command, args []string) error {
	fs := a.flags(cmd.name)
	var m model.Member
	fs.StringVar(&m.Email, "email", "", "e-mail address")
	fs.StringVar(&m.Phone, "phone", "", "phone number")
	tier := fs.String("tier", string(model.TierBasic), "basic, plus or staff")
	pos, err := a.parse(cmd, fs, args)
	if err != nil {
		return err
	}
	m.Name, m.Tier = pos[0], model.Tier(*tier)
	return a.with(func(lib *library) error {
		row, err := lib.desk.AddMember(m)
		if err != nil {
			return err
		}
		fmt.Fprintf(a.out, "%s %s\n", row.ID, row.Name)
		return nil
	})
}

func (a *app) memberBlock(cmd *command, args []string) error {
	return a.changeMember(cmd, args, (*desk.Desk).Block, "is blocked")
}

func (a *app) memberUnblock(cmd *command, args []string) error {
	return a.changeMember(cmd, args, (*desk.Desk).Unblock, "may borrow")
}

func (a *app) memberForget(cmd *command, args []string) error {
	return a.changeMember(cmd, args, func(d *desk.Desk, id string) (store.MemberRow, error) {
		m, err := d.Forget(id)
		if err != nil {
			return m, err
		}
		return m, hooks.EraseForgotten(a.dataDir, map[string]bool{id: true})
	}, "is forgotten")
}

func (a *app) changeMember(cmd *command, args []string, change func(*desk.Desk, string) (store.MemberRow, error), result string) error {
	pos, err := a.parse(cmd, a.flags(cmd.name), args)
	if err != nil {
		return err
	}
	return a.with(func(lib *library) error {
		m, err := change(lib.desk, model.NormalizeID(pos[0]))
		if err != nil {
			return err
		}
		fmt.Fprintf(a.out, "%s %s %s\n", m.ID, m.Name, result)
		return nil
	})
}

func (a *app) memberList(cmd *command, args []string) error {
	fs := a.flags(cmd.name)
	var q store.MemberQuery
	fs.StringVar(&q.Search, "search", "", "only members with these `words` in ID, name, email or phone")
	fs.StringVar(&q.Sort, "sort", "id", "sort by id, name or tier; \"-\" in front turns the order around")
	tier := fs.String("tier", "", "only members of this tier")
	blocked := fs.Bool("blocked", false, "only blocked members")
	all := fs.Bool("all", false, "also list former members")
	asJSON := fs.Bool("json", false, "print JSON")
	if _, err := a.parse(cmd, fs, args); err != nil {
		return err
	}
	if !*all {
		q.Forgotten = new(bool)
	}
	q.Tier = model.Tier(*tier)
	if q.Tier != "" && !q.Tier.Valid() {
		return usagef("%s: unknown tier %q", cmd.name, *tier)
	}
	if *blocked {
		q.Blocked = blocked
	}
	return a.with(func(lib *library) error {
		q.Today = lib.desk.Today()
		page, err := lib.store.Members(q)
		if err != nil {
			return usagef("%s: %v", cmd.name, err)
		}
		if *asJSON {
			return a.printJSON(page.Rows)
		}
		table := textutil.NewTable("ID", "Name", "Tier", "Email", "Phone", ">Loans", "Status")
		for _, m := range page.Rows {
			table.Row(m.ID, textutil.Truncate(m.Name, 40), string(m.Tier), m.Email, m.Phone,
				strconv.Itoa(m.OpenLoans), memberStatus(m))
		}
		_, err = table.WriteTo(a.out)
		return err
	})
}

func memberStatus(m store.MemberRow) string {
	switch {
	case m.Forgotten:
		return "forgotten"
	case m.Blocked:
		return "blocked"
	case m.OverdueLoans > 0:
		return "overdue"
	}
	return "active"
}

func (a *app) memberShow(cmd *command, args []string) error {
	fs := a.flags(cmd.name)
	asJSON := fs.Bool("json", false, "print JSON")
	pos, err := a.parse(cmd, fs, args)
	if err != nil {
		return err
	}
	return a.with(func(lib *library) error {
		id := model.NormalizeID(pos[0])
		m, ok := lib.store.Member(id, lib.desk.Today())
		if !ok {
			return fmt.Errorf("no member %q", id)
		}
		if *asJSON {
			return a.printJSON(m)
		}
		err := textutil.Pairs(a.out,
			[2]string{"ID", m.ID},
			[2]string{"Name", m.Name},
			[2]string{"Email", m.Email},
			[2]string{"Phone", m.Phone},
			[2]string{"Tier", string(m.Tier)},
			[2]string{"Joined", model.DateOf(m.JoinedAt, lib.cfg.Location()).String()},
			[2]string{"Status", memberStatus(m)},
			[2]string{"Open loans", strconv.Itoa(m.OpenLoans)},
		)
		if err != nil || m.OpenLoans == 0 {
			return err
		}
		return a.printOpenLoans(lib, store.LoanQuery{Member: m.ID})
	})
}
