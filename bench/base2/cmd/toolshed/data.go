package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"toolshed/internal/config"
	"toolshed/internal/hooks"
	"toolshed/internal/importer"
	"toolshed/internal/report"
	"toolshed/internal/textutil"
)

func (a *app) initData(cmd *command, args []string) error {
	fs := a.flags(cmd.name)
	cfg := config.Default()
	fs.StringVar(&cfg.Name, "name", cfg.Name, "name of the library")
	fs.StringVar(&cfg.Timezone, "timezone", cfg.Timezone, "time zone of the library")
	if _, err := a.parse(cmd, fs, args); err != nil {
		return err
	}
	admin := config.Token{Name: "admin", Token: config.NewSecret(), Role: config.RoleAdmin}
	cfg.Tokens = append(cfg.Tokens, admin)
	if err := os.MkdirAll(a.dataDir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(a.dataDir, config.FileName)
	if err := config.Write(a.dataDir, cfg); errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s already exists", path)
	} else if err != nil {
		return err
	}
	fmt.Fprintf(a.out, "created %s\nadmin token: %s\n", path, admin.Token)
	return nil
}

func (a *app) importItems(cmd *command, args []string) error {
	return a.importFile(cmd, args, "item", func(lib *library, r io.Reader) (int, error) {
		return importer.Items(lib.desk, r)
	})
}

func (a *app) importMembers(cmd *command, args []string) error {
	return a.importFile(cmd, args, "member", func(lib *library, r io.Reader) (int, error) {
		return importer.Members(lib.desk, lib.cfg.Location(), r)
	})
}

// importFile reads the file named on the command line, or the standard input
// for "-".
func (a *app) importFile(cmd *command, args []string, noun string, read func(*library, io.Reader) (int, error)) error {
	pos, err := a.parse(cmd, a.flags(cmd.name), args)
	if err != nil {
		return err
	}
	name, in := pos[0], a.in
	if name != "-" {
		f, err := os.Open(name)
		if err != nil {
			return err
		}
		defer f.Close()
		in = f
	}
	return a.with(func(lib *library) error {
		n, err := read(lib, in)
		if err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		fmt.Fprintf(a.out, "imported %s\n", textutil.Plural(n, noun))
		return nil
	})
}

func (a *app) compact(cmd *command, args []string) error {
	if _, err := a.parse(cmd, a.flags(cmd.name), args); err != nil {
		return err
	}
	return a.with(func(lib *library) error {
		if err := lib.store.Compact(lib.clock.Now().UTC()); err != nil {
			return err
		}
		fmt.Fprintf(a.out, "compacted: %s\n", describe(lib))
		return nil
	})
}

func (a *app) verify(cmd *command, args []string) error {
	if _, err := a.parse(cmd, a.flags(cmd.name), args); err != nil {
		return err
	}
	return a.with(func(lib *library) error {
		problems := lib.store.Verify()
		outbox, err := hooks.Verify(a.dataDir, lib.store)
		if err != nil {
			return err
		}
		problems = append(problems, outbox...)
		for _, p := range problems {
			fmt.Fprintln(a.out, p)
		}
		if len(problems) > 0 {
			return fmt.Errorf("%s found", textutil.Plural(len(problems), "problem"))
		}
		fmt.Fprintf(a.out, "ok: %s\n", describe(lib))
		return nil
	})
}

func describe(lib *library) string {
	items, members, loans := lib.store.Counts()
	return fmt.Sprintf("%s, %s, %s, last event %d", textutil.Plural(items, "item"),
		textutil.Plural(members, "member"), textutil.Plural(loans, "loan"), lib.store.Seq())
}

func (a *app) reportOverdue(cmd *command, args []string) error {
	return a.report(cmd, args, false, func(r *report.Reporter, _ report.Period) (report.Report, error) {
		return r.Overdue(), nil
	})
}

func (a *app) reportRevenue(cmd *command, args []string) error {
	return a.report(cmd, args, true, func(r *report.Reporter, p report.Period) (report.Report, error) {
		return r.Revenue(p), nil
	})
}

func (a *app) reportUsage(cmd *command, args []string) error {
	return a.report(cmd, args, true, func(r *report.Reporter, p report.Period) (report.Report, error) {
		return r.Usage(p)
	})
}

func (a *app) report(cmd *command, args []string, hasPeriod bool, build func(*report.Reporter, report.Period) (report.Report, error)) error {
	fs := a.flags(cmd.name)
	formatName := fs.String("format", "table", "table, csv or json")
	asJSON := fs.Bool("json", false, "short for --format json")
	var from, to string
	if hasPeriod {
		fs.StringVar(&from, "from", "", "first `day` of the period")
		fs.StringVar(&to, "to", "", "last `day` of the period")
	}
	if _, err := a.parse(cmd, fs, args); err != nil {
		return err
	}
	format, err := report.ParseFormat(*formatName)
	if err != nil {
		return usagef("%s: %v", cmd.name, err)
	}
	if *asJSON {
		format = report.JSON
	}
	period, err := report.ParsePeriod(from, to)
	if err != nil {
		return usagef("%s: %v", cmd.name, err)
	}
	return a.with(func(lib *library) error {
		rep, err := build(report.New(lib.store, lib.cfg.Location(), lib.desk.Today()), period)
		if err != nil {
			return err
		}
		return report.Write(a.out, format, rep)
	})
}
