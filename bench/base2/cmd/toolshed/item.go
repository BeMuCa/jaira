package main

import (
	"flag"
	"fmt"
	"strings"

	"toolshed/internal/desk"
	"toolshed/internal/model"
	"toolshed/internal/store"
	"toolshed/internal/textutil"
)

// itemFlags are the fields of an item that can be set on the command line.
type itemFlags struct {
	name     string
	category string
	tags     string
	copies   int
	fee      moneyFlag
	deposit  moneyFlag
	notes    string
}

func (f *itemFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&f.category, "category", "", "category, for example \"Power tools\"")
	fs.StringVar(&f.tags, "tags", "", "tags separated by commas")
	fs.IntVar(&f.copies, "copies", 1, "number of copies")
	fs.Var(&f.fee, "fee", "fee per day, like 4.50")
	fs.Var(&f.deposit, "deposit", "deposit, like 50.00")
	fs.StringVar(&f.notes, "notes", "", "notes for the people at the desk")
}

func (a *app) itemAdd(cmd *command, args []string) error {
	fs := a.flags(cmd.name)
	var f itemFlags
	f.register(fs)
	pos, err := a.parse(cmd, fs, args)
	if err != nil {
		return err
	}
	return a.with(func(lib *library) error {
		it, err := lib.desk.AddItem(model.Item{
			Name:          pos[0],
			Category:      f.category,
			Tags:          model.SplitTags(f.tags),
			Copies:        f.copies,
			DailyFeeCents: int64(f.fee),
			DepositCents:  int64(f.deposit),
			Notes:         f.notes,
		})
		if err != nil {
			return err
		}
		fmt.Fprintf(a.out, "%s %s\n", it.ID, it.Name)
		return nil
	})
}

func (a *app) itemEdit(cmd *command, args []string) error {
	fs := a.flags(cmd.name)
	var f itemFlags
	f.register(fs)
	fs.StringVar(&f.name, "name", "", "new name")
	pos, err := a.parse(cmd, fs, args)
	if err != nil {
		return err
	}
	change, given := f.change(fs)
	if !given {
		return usagef("%s: nothing to change, see \"toolshed help %s\"", cmd.name, cmd.name)
	}
	return a.with(func(lib *library) error {
		it, err := lib.desk.EditItem(model.NormalizeID(pos[0]), change)
		if err != nil {
			return err
		}
		fmt.Fprintf(a.out, "%s %s\n", it.ID, it.Name)
		return nil
	})
}

// change returns the fields whose flags were given.
func (f *itemFlags) change(fs *flag.FlagSet) (change desk.ItemChange, given bool) {
	fs.Visit(func(fl *flag.Flag) {
		switch fl.Name {
		case "name":
			change.Name = &f.name
		case "category":
			change.Category = &f.category
		case "tags":
			tags := model.SplitTags(f.tags)
			change.Tags = &tags
		case "copies":
			change.Copies = &f.copies
		case "fee":
			change.DailyFeeCents = (*int64)(&f.fee)
		case "deposit":
			change.DepositCents = (*int64)(&f.deposit)
		case "notes":
			change.Notes = &f.notes
		default:
			return
		}
		given = true
	})
	return change, given
}

func (a *app) itemRetire(cmd *command, args []string) error {
	pos, err := a.parse(cmd, a.flags(cmd.name), args)
	if err != nil {
		return err
	}
	return a.with(func(lib *library) error {
		it, err := lib.desk.RetireItem(model.NormalizeID(pos[0]))
		if err != nil {
			return err
		}
		fmt.Fprintf(a.out, "%s %s is retired\n", it.ID, it.Name)
		return nil
	})
}

func (a *app) itemList(cmd *command, args []string) error {
	fs := a.flags(cmd.name)
	var q store.ItemQuery
	fs.StringVar(&q.Search, "search", "", "only items with these `words` in ID, name, category, tags or notes")
	fs.StringVar(&q.Category, "category", "", "only items of this category")
	fs.StringVar(&q.Tag, "tag", "", "only items with this tag")
	fs.StringVar(&q.Sort, "sort", "id", "sort by id, name, category or fee; \"-\" in front turns the order around")
	available := fs.Bool("available", false, "only items that can be borrowed now")
	all := fs.Bool("all", false, "also list retired items")
	asJSON := fs.Bool("json", false, "print JSON")
	if _, err := a.parse(cmd, fs, args); err != nil {
		return err
	}
	if *available {
		q.Available = available
	}
	if !*all {
		q.Retired = new(bool)
	}
	return a.with(func(lib *library) error {
		page, err := lib.store.Items(q)
		if err != nil {
			return usagef("%s: %v", cmd.name, err)
		}
		if *asJSON {
			return a.printJSON(page.Rows)
		}
		table := textutil.NewTable("ID", "Name", "Category", "Tags", ">Fee", ">Deposit", ">Available", "")
		for _, it := range page.Rows {
			table.Row(it.ID, textutil.Truncate(it.Name, 40), it.Category, strings.Join(it.Tags, ","),
				model.FormatMoney(it.DailyFeeCents), model.FormatMoney(it.DepositCents),
				fmt.Sprintf("%d/%d", it.Available, it.Copies), retiredMark(it.Retired))
		}
		_, err = table.WriteTo(a.out)
		return err
	})
}

func retiredMark(retired bool) string {
	if retired {
		return "retired"
	}
	return ""
}

func (a *app) itemShow(cmd *command, args []string) error {
	fs := a.flags(cmd.name)
	asJSON := fs.Bool("json", false, "print JSON")
	pos, err := a.parse(cmd, fs, args)
	if err != nil {
		return err
	}
	return a.with(func(lib *library) error {
		id := model.NormalizeID(pos[0])
		it, ok := lib.store.Item(id)
		if !ok {
			return fmt.Errorf("no item %q", id)
		}
		if *asJSON {
			return a.printJSON(it)
		}
		err := textutil.Pairs(a.out,
			[2]string{"ID", it.ID},
			[2]string{"Name", it.Name},
			[2]string{"Category", it.Category},
			[2]string{"Tags", strings.Join(it.Tags, ", ")},
			[2]string{"Available", fmt.Sprintf("%d of %d", it.Available, it.Copies)},
			[2]string{"Fee per day", model.FormatMoney(it.DailyFeeCents)},
			[2]string{"Deposit", model.FormatMoney(it.DepositCents)},
			[2]string{"Added", model.DateOf(it.AddedAt, lib.cfg.Location()).String()},
			[2]string{"Status", retiredMark(it.Retired)},
			[2]string{"Notes", it.Notes},
		)
		if err != nil || it.Out == 0 {
			return err
		}
		return a.printOpenLoans(lib, store.LoanQuery{Item: it.ID})
	})
}

// printOpenLoans prints a table of the open loans that match q.
func (a *app) printOpenLoans(lib *library, q store.LoanQuery) error {
	q.Status, q.Sort, q.Today = model.LoanOpen, "due", lib.desk.Today()
	page, err := lib.store.Loans(q)
	if err != nil {
		return err
	}
	fmt.Fprintln(a.out)
	return a.printLoans(page.Rows)
}
