package main

import (
	"fmt"
	"strconv"

	"toolshed/internal/desk"
	"toolshed/internal/model"
	"toolshed/internal/store"
	"toolshed/internal/textutil"
)

func (a *app) lend(cmd *command, args []string) error {
	pos, err := a.parse(cmd, a.flags(cmd.name), args)
	if err != nil {
		return err
	}
	return a.with(func(lib *library) error {
		l, err := lib.desk.Lend(model.NormalizeID(pos[0]), model.NormalizeID(pos[1]))
		if err != nil {
			return err
		}
		fmt.Fprintf(a.out, "%s %s lent to %s, due on %s\n", l.ID, l.ItemName, l.MemberName, l.DueOn)
		return nil
	})
}

func (a *app) takeBack(cmd *command, args []string) error {
	pos, err := a.parse(cmd, a.flags(cmd.name), args)
	if err != nil {
		return err
	}
	return a.with(func(lib *library) error {
		l, err := lib.desk.Return(model.NormalizeID(pos[0]))
		if err != nil {
			return err
		}
		fmt.Fprintf(a.out, "%s %s returned by %s, fee %s\n", l.ID, l.ItemName, l.MemberName, model.FormatMoney(l.FeeCents))
		return nil
	})
}

func (a *app) renew(cmd *command, args []string) error {
	pos, err := a.parse(cmd, a.flags(cmd.name), args)
	if err != nil {
		return err
	}
	return a.with(func(lib *library) error {
		l, err := lib.desk.Renew(model.NormalizeID(pos[0]))
		if err != nil {
			return err
		}
		fmt.Fprintf(a.out, "%s %s renewed, due on %s\n", l.ID, l.ItemName, l.DueOn)
		return nil
	})
}

func (a *app) loanList(cmd *command, args []string) error {
	fs := a.flags(cmd.name)
	var q store.LoanQuery
	status := fs.String("status", "", "only loans that are open, overdue or returned; open includes overdue")
	fs.StringVar(&q.Item, "item", "", "only loans of this item")
	fs.StringVar(&q.Member, "member", "", "only loans of this member")
	fs.StringVar(&q.Sort, "sort", "id", "sort by id, due or lent; \"-\" in front turns the order around")
	asJSON := fs.Bool("json", false, "print JSON")
	if _, err := a.parse(cmd, fs, args); err != nil {
		return err
	}
	switch q.Status = model.LoanStatus(*status); q.Status {
	case "", model.LoanOpen, model.LoanOverdue, model.LoanReturned:
	default:
		return usagef("%s: unknown status %q", cmd.name, *status)
	}
	q.Item, q.Member = model.NormalizeID(q.Item), model.NormalizeID(q.Member)
	return a.with(func(lib *library) error {
		q.Today = lib.desk.Today()
		page, err := lib.store.Loans(q)
		if err != nil {
			return usagef("%s: %v", cmd.name, err)
		}
		if *asJSON {
			return a.printJSON(page.Rows)
		}
		return a.printLoans(page.Rows)
	})
}

func (a *app) printLoans(rows []store.LoanRow) error {
	table := textutil.NewTable("Loan", "Item", "Name", "Member", "Name", "Due", "Status", ">Fee")
	for _, l := range rows {
		fee := ""
		if !l.Open() {
			fee = model.FormatMoney(l.FeeCents)
		}
		table.Row(l.ID, l.ItemID, textutil.Truncate(l.ItemName, 30), l.MemberID,
			textutil.Truncate(l.MemberName, 30), l.DueOn.String(), string(l.Status), fee)
	}
	_, err := table.WriteTo(a.out)
	return err
}

func (a *app) loanShow(cmd *command, args []string) error {
	fs := a.flags(cmd.name)
	asJSON := fs.Bool("json", false, "print JSON")
	pos, err := a.parse(cmd, fs, args)
	if err != nil {
		return err
	}
	return a.with(func(lib *library) error {
		l, err := lib.desk.Loan(model.NormalizeID(pos[0]))
		if err != nil {
			return err
		}
		if *asJSON {
			return a.printJSON(l)
		}
		return a.printLoan(lib, l)
	})
}

func (a *app) printLoan(lib *library, l desk.LoanDetails) error {
	loc := lib.cfg.Location()
	pairs := [][2]string{
		{"Loan", l.ID},
		{"Item", l.ItemID + " " + l.ItemName},
		{"Member", l.MemberID + " " + l.MemberName},
		{"Lent", l.LentAt.In(loc).Format("2006-01-02 15:04")},
		{"Due", l.DueOn.String()},
		{"Renewals", strconv.Itoa(l.Renewals)},
		{"Status", string(l.Status)},
	}
	if l.Open() {
		pairs = append(pairs, [2]string{"Fee so far", model.FormatMoney(*l.FeeSoFarCents)})
	} else {
		pairs = append(pairs,
			[2]string{"Returned", l.ReturnedAt.In(loc).Format("2006-01-02 15:04")},
			[2]string{"Fee", model.FormatMoney(l.FeeCents)})
	}
	return textutil.Pairs(a.out, pairs...)
}
