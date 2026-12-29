package edit

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/BeMuCa/jaira/core/ticket"
)

// failingWrite fails the n-th record, or the n-th freshness check.
type failingWrite struct{ recordAt, checkAt, records, checks int }

func (f *failingWrite) Record(string, []byte) error {
	if f.records++; f.records == f.recordAt {
		return errors.New("late")
	}
	return nil
}
func (f *failingWrite) Base(string, *ticket.Ticket) (*ticket.Ticket, error) {
	if f.checks++; f.checks == f.checkAt {
		return nil, errors.New("late")
	}
	return nil, nil
}
func (f *failingWrite) RecordRef(string, []byte) error         { return nil }
func (f *failingWrite) Replacing(*ticket.Ticket) (bool, error) { return false, nil }
func (f *failingWrite) RecordFiled(string, []byte) error       { return nil }
func (f *failingWrite) RecordDelete(string) error              { return nil }

// Create hands back a ticket exactly when its file is on the disk: beside the
// error when a later step failed.
func TestCreateReturnsTheTicketItWroteBesideTheError(t *testing.T) {
	for _, tc := range []struct {
		name    string
		fail    failingWrite
		badTags bool
		title   string
		written bool
	}{
		{name: "recording", fail: failingWrite{recordAt: 1}, title: "x", written: true},
		{name: "readiness not written", fail: failingWrite{checkAt: 1}, title: "x", written: true},
		{name: "readiness not recorded", fail: failingWrite{recordAt: 2}, title: "x", written: true},
		{name: "tag list", badTags: true, title: "x", written: true},
		{name: "refused", title: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s, err := ticket.At(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			s.Recorder = &tc.fail
			if tc.badTags {
				if err := os.MkdirAll(filepath.Join(s.Root, ticket.DirName, "tags"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			c, err := Create(s, nil, Spec{Title: tc.title, Tags: []string{"a"}}, time.Now())
			if err == nil {
				t.Fatal("Create succeeded")
			}
			if !tc.written {
				if files, _ := os.ReadDir(s.TicketsDir()); c != nil || len(files) != 0 {
					t.Errorf("Create = %v with %d files", c, len(files))
				}
				return
			}
			all, lerr := s.List()
			if lerr != nil {
				t.Fatal(lerr)
			}
			if c == nil || c.Ticket == nil || len(all) != 1 || all[0].ID != c.Ticket.ID {
				t.Errorf("Create = %v with %d files", c, len(all))
			}
		})
	}
}

// A ticket that could not be read back is not written at all.
func TestStoreCreateLeavesNoUnreadableFile(t *testing.T) {
	s, err := ticket.At(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.Create(map[string]string{
		ticket.FieldID:    ticket.NewID(time.Now()),
		ticket.FieldTitle: "x",
		ticket.FieldReady: "[",
	}, nil, "")
	if err == nil || got != nil {
		t.Fatalf("Create = %v, %v, want an error and no ticket", got, err)
	}
	if files, _ := os.ReadDir(s.TicketsDir()); len(files) != 0 {
		t.Errorf("%d files left behind", len(files))
	}
}
