package main

import (
	"context"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"toolshed/internal/clock"
	"toolshed/internal/hooks"
	"toolshed/internal/httpapi"
	"toolshed/internal/jobs"
	"toolshed/internal/reqlog"
	"toolshed/internal/web"
)

func (a *app) serve(cmd *command, args []string) error {
	fs := a.flags(cmd.name)
	listen := fs.String("listen", "", "`address` to listen on instead of the one in config.json; port 0 picks a free one")
	if _, err := a.parse(cmd, fs, args); err != nil {
		return err
	}
	lib, err := a.open()
	if err != nil {
		return err
	}
	if *listen == "" {
		*listen = lib.cfg.Listen
	}
	ln, err := net.Listen("tcp", *listen)
	if err != nil {
		return err
	}
	logger := log.New(stamped{a.errOut, lib.clock}, "", 0)

	site := web.New(lib.desk, lib.store, lib.cfg, lib.clock, lib.bus, logger)
	dispatcher, err := hooks.New(a.dataDir, lib.cfg, lib.clock, logger)
	if err != nil {
		return err
	}
	lib.bus.Subscribe("*", dispatcher.Handle)
	go dispatcher.Run()

	runner := jobs.NewRunner(lib.clock, logger)
	runner.Daily("overdue-reminder", lib.cfg.ReminderHour, lib.cfg.Location(), func() error {
		n, err := lib.desk.RemindOverdue()
		if n > 0 {
			logger.Printf("job overdue-reminder: %d reminders", n)
		}
		return err
	})
	runner.Every("session-sweep", time.Hour, func() error {
		site.SweepSessions()
		return nil
	})
	go runner.Run()

	api := httpapi.New(lib.desk, lib.store, lib.cfg, logger)
	mux := http.NewServeMux()
	mux.Handle("/api/", api)
	mux.Handle("/healthz", api)
	mux.Handle("/", site)
	server := &http.Server{
		Handler:           reqlog.Wrap(mux, logger),
		ReadHeaderTimeout: 10 * time.Second,
		ErrorLog:          logger,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	fmt.Fprintf(a.out, "listening on http://%s\n", ln.Addr())
	failed := make(chan error, 1)
	go func() { failed <- server.Serve(ln) }()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	server.Close()
	return dispatcher.Save()
}

// stamped puts the time of the library's clock in front of every log line.
type stamped struct {
	w     io.Writer
	clock clock.Clock
}

func (s stamped) Write(p []byte) (int, error) {
	if _, err := fmt.Fprintf(s.w, "%s %s", s.clock.Now().UTC().Format(time.RFC3339), p); err != nil {
		return 0, err
	}
	return len(p), nil
}
