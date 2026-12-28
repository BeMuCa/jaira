// Package jobs runs the work that is due at certain times of the library's
// clock.
package jobs

import (
	"log"
	"time"

	"toolshed/internal/clock"
	"toolshed/internal/model"
)

// Runner runs named jobs one after the other. Jobs are added before Run is
// called.
type Runner struct {
	clock clock.Clock
	log   *log.Logger
	jobs  []*job
}

type job struct {
	name string
	when schedule
	run  func() error
}

// schedule decides when a job runs. due is asked often; done is called after
// the job ran.
type schedule interface {
	due(now time.Time) bool
	done(now time.Time)
}

// NewRunner returns a runner without jobs.
func NewRunner(c clock.Clock, l *log.Logger) *Runner { return &Runner{clock: c, log: l} }

// Daily runs a job once a day from the given hour on. A program started later
// in the day runs the job right away, so run must not mind a second call.
func (r *Runner) Daily(name string, hour int, loc *time.Location, run func() error) {
	r.jobs = append(r.jobs, &job{name, &daily{hour: hour, loc: loc}, run})
}

// Every runs a job at the start and then whenever interval has passed.
func (r *Runner) Every(name string, interval time.Duration, run func() error) {
	r.jobs = append(r.jobs, &job{name, &periodic{interval: interval}, run})
}

// Run runs the jobs when they are due. It does not return.
func (r *Runner) Run() {
	for {
		r.Tick()
		time.Sleep(clock.PollInterval)
	}
}

// Tick runs all jobs that are due now. A job that fails is logged and has its
// next turn at the next regular time.
func (r *Runner) Tick() {
	now := r.clock.Now()
	for _, j := range r.jobs {
		if !j.when.due(now) {
			continue
		}
		if err := j.run(); err != nil {
			r.log.Printf("job %s: %v", j.name, err)
		}
		j.when.done(now)
	}
}

type daily struct {
	hour int
	loc  *time.Location
	last model.Date
}

func (d *daily) due(now time.Time) bool {
	return now.In(d.loc).Hour() >= d.hour && model.DateOf(now, d.loc) != d.last
}

func (d *daily) done(now time.Time) { d.last = model.DateOf(now, d.loc) }

type periodic struct {
	interval time.Duration
	last     time.Time
}

func (p *periodic) due(now time.Time) bool {
	return p.last.IsZero() || now.Sub(p.last) >= p.interval
}

func (p *periodic) done(now time.Time) { p.last = now }
